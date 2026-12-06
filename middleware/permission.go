package middleware

import (
	"datax-admin/models"
	"datax-admin/utils/logger"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const authCacheContextKey = "_datax_req_auth_cache"

// requestAuthCache 单次 HTTP 请求内的权限查询缓存，
// 避免同一请求在中间件与控制器间重复执行 IsAdmin / HasAnyPermission 数据库查询。
type requestAuthCache struct {
	userID         uint
	isAdminChecked bool
	isAdmin        bool
	perms          map[string]bool
}

func getRequestAuthCache(c *gin.Context, userID uint) *requestAuthCache {
	if c == nil || userID == 0 {
		return nil
	}
	if raw, ok := c.Get(authCacheContextKey); ok {
		if cache, ok := raw.(*requestAuthCache); ok && cache.userID == userID {
			return cache
		}
	}
	cache := &requestAuthCache{
		userID: userID,
		perms:  make(map[string]bool),
	}
	c.Set(authCacheContextKey, cache)
	return cache
}

// RequirePermission 要求当前用户拥有任意一个指定权限码。
//
// 管理员角色（code=admin）直接放行，避免新增权限码后需要同步修正内置角色。
// 必须在 SessionAuth 之后使用。
//
// 注意（安全模型）：本系统当前为单租户共享工作区，权限仅做功能级校验，
// 不校验对象归属。拥有某类功能权限的用户可以操作该类的全部对象。
// 详见 docs/security-model.md（L13）。
func RequirePermission(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetUint("userID")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}

		allowed, err := HasAnyPermissionContext(c, codes...)
		if err != nil {
			logger.Error("权限校验失败: user=%d path=%s err=%v", userID, c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
			c.Abort()
			return
		}
		if !allowed {
			logger.Info("拒绝越权访问: user=%d method=%s path=%s required=%v",
				userID, c.Request.Method, c.Request.URL.Path, codes)
			c.JSON(http.StatusForbidden, gin.H{"error": "没有权限执行此操作"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// IsAdmin 判断用户是否拥有启用的管理员角色（code=admin）。
// 管理员角色本身禁止创建/删除/改权限（见 services.RoleService），因此该判定不可通过角色管理自我提权。
func IsAdmin(userID uint) (bool, error) {
	var dummy int
	err := models.DB.Table("user_roles").
		Select("1").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.deleted_at IS NULL AND roles.deleted_at IS NULL AND roles.status = 1 AND roles.code = ?", userID, "admin").
		Limit(1).
		Take(&dummy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// IsAdminContext 基于单次请求上下文缓存判断当前登录用户是否为管理员。
func IsAdminContext(c *gin.Context) (bool, error) {
	if c == nil {
		return false, nil
	}
	userID := c.GetUint("userID")
	if userID == 0 {
		return false, nil
	}
	cache := getRequestAuthCache(c, userID)
	if cache.isAdminChecked {
		return cache.isAdmin, nil
	}
	ok, err := IsAdmin(userID)
	if err != nil {
		return false, err
	}
	cache.isAdminChecked = true
	cache.isAdmin = ok
	return ok, nil
}

// HasAnyPermission 判断用户是否拥有任意一个指定权限码（单次合并查询管理员与权限）。
// 管理员角色（code=admin）直接放行，与 RequirePermission 的语义保持一致。
func HasAnyPermission(userID uint, codes ...string) (bool, error) {
	if len(codes) == 0 {
		return IsAdmin(userID)
	}

	var dummy int
	err := models.DB.Table("user_roles").
		Select("1").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.deleted_at IS NULL AND roles.status = 1").
		Joins("LEFT JOIN role_permissions ON role_permissions.role_id = roles.id AND role_permissions.deleted_at IS NULL").
		Joins("LEFT JOIN permissions ON permissions.id = role_permissions.permission_id AND permissions.deleted_at IS NULL AND permissions.status = 1 AND permissions.code IN ?", codes).
		Where("user_roles.user_id = ? AND user_roles.deleted_at IS NULL AND (roles.code = ? OR permissions.id IS NOT NULL)", userID, "admin").
		Limit(1).
		Take(&dummy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// HasAnyPermissionContext 基于单次请求上下文缓存判断当前用户是否拥有任意指定权限码。
// 首次校验时以单条 SQL 同时解析管理员身份与目标权限并缓存，后续同请求校验直接命中内存缓存。
func HasAnyPermissionContext(c *gin.Context, codes ...string) (bool, error) {
	if c == nil {
		return false, nil
	}
	userID := c.GetUint("userID")
	if userID == 0 {
		return false, nil
	}
	cache := getRequestAuthCache(c, userID)
	if cache.isAdminChecked && cache.isAdmin {
		return true, nil
	}
	if len(codes) == 0 {
		return IsAdminContext(c)
	}

	if cache.isAdminChecked {
		var missing []string
		for _, code := range codes {
			if granted, known := cache.perms[code]; known {
				if granted {
					return true, nil
				}
				continue
			}
			missing = append(missing, code)
		}
		if len(missing) == 0 {
			return false, nil
		}
		var matched []string
		err := models.DB.Table("permissions").
			Distinct("permissions.code").
			Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id AND role_permissions.deleted_at IS NULL").
			Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id AND user_roles.deleted_at IS NULL").
			Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.deleted_at IS NULL AND roles.status = 1").
			Where("user_roles.user_id = ? AND permissions.deleted_at IS NULL AND permissions.status = 1 AND permissions.code IN ?", userID, missing).
			Pluck("permissions.code", &matched).Error
		if err != nil {
			return false, err
		}
		matchedSet := make(map[string]struct{}, len(matched))
		for _, code := range matched {
			matchedSet[code] = struct{}{}
		}
		for _, code := range missing {
			_, ok := matchedSet[code]
			cache.perms[code] = ok
		}
		return len(matched) > 0, nil
	}

	// 尚未校验管理员身份：单条 SQL 同时查出是否为 admin 以及命中的目标权限码
	type authRow struct {
		RoleCode string `gorm:"column:role_code"`
		PermCode string `gorm:"column:perm_code"`
	}
	var rows []authRow
	err := models.DB.Table("user_roles").
		Select("DISTINCT roles.code AS role_code, COALESCE(permissions.code, '') AS perm_code").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.deleted_at IS NULL AND roles.status = 1").
		Joins("LEFT JOIN role_permissions ON role_permissions.role_id = roles.id AND role_permissions.deleted_at IS NULL").
		Joins("LEFT JOIN permissions ON permissions.id = role_permissions.permission_id AND permissions.deleted_at IS NULL AND permissions.status = 1 AND permissions.code IN ?", codes).
		Where("user_roles.user_id = ? AND user_roles.deleted_at IS NULL AND (roles.code = ? OR permissions.id IS NOT NULL)", userID, "admin").
		Scan(&rows).Error
	if err != nil {
		return false, err
	}

	isAdmin := false
	matchedSet := make(map[string]struct{}, len(rows))
	for _, r := range rows {
		if r.RoleCode == "admin" {
			isAdmin = true
		}
		if r.PermCode != "" {
			matchedSet[r.PermCode] = struct{}{}
		}
	}

	cache.isAdminChecked = true
	cache.isAdmin = isAdmin
	if isAdmin {
		return true, nil
	}
	for _, code := range codes {
		_, ok := matchedSet[code]
		cache.perms[code] = ok
	}
	return len(matchedSet) > 0, nil
}

// RequireAdmin 要求当前用户拥有管理员角色。
// 用于「仅管理员」的高风险操作（如操作日志删除/清空）。
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetUint("userID")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}
		ok, err := IsAdminContext(c)
		if err != nil {
			logger.Error("管理员校验失败: user=%d path=%s err=%v", userID, c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
			c.Abort()
			return
		}
		if !ok {
			logger.Info("拒绝非管理员访问: user=%d method=%s path=%s", userID, c.Request.Method, c.Request.URL.Path)
			c.JSON(http.StatusForbidden, gin.H{"error": "仅管理员可执行此操作"})
			c.Abort()
			return
		}
		c.Next()
	}
}
