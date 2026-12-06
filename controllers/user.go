package controllers

import (
	"datax-admin/config"
	"datax-admin/middleware"
	"datax-admin/services"
	"datax-admin/types"
	"datax-admin/utils"
	"datax-admin/utils/loginlimit"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// 登录失败锁定：按配置（auth.login_limit）惰性初始化。
// 默认关闭，避免攻击者通过错误密码锁定账号（DoS）。
// 限流状态在进程内，多实例部署时各实例独立计数，详见配置注释。
var (
	loginLimitersOnce sync.Once
	loginLimiters     *loginLimiterSet
)

type loginLimiterSet struct {
	ipUser *loginlimit.Limiter
	user   *loginlimit.Limiter
	ip     *loginlimit.Limiter
}

func getLoginLimiters() *loginLimiterSet {
	loginLimitersOnce.Do(func() {
		cfg := config.GlobalConfig.Auth.LoginLimit
		if !cfg.Enabled {
			loginLimiters = &loginLimiterSet{}
			return
		}
		window := cfg.EffectiveWindow()
		maxAttempts := cfg.MaxAttempts
		if maxAttempts <= 0 {
			maxAttempts = 5
		}
		maxPerUser := cfg.MaxAttemptsPerUser
		if maxPerUser <= 0 {
			maxPerUser = 20
		}
		maxPerIP := cfg.MaxAttemptsPerIP
		if maxPerIP <= 0 {
			maxPerIP = 50
		}
		loginLimiters = &loginLimiterSet{
			ipUser: loginlimit.New(maxAttempts, window),
			user:   loginlimit.New(maxPerUser, window),
			ip:     loginlimit.New(maxPerIP, window),
		}
	})
	return loginLimiters
}

func (l *loginLimiterSet) allowed(ipUserKey, userKey, ipKey string) bool {
	return l.ipUser.Allowed(ipUserKey) && l.user.Allowed(userKey) && l.ip.Allowed(ipKey)
}

func (l *loginLimiterSet) fail(ipUserKey, userKey, ipKey string) {
	l.ipUser.Fail(ipUserKey)
	l.user.Fail(userKey)
	l.ip.Fail(ipKey)
}

func (l *loginLimiterSet) reset(ipUserKey, userKey, ipKey string) {
	l.ipUser.Reset(ipUserKey)
	l.user.Reset(userKey)
	l.ip.Reset(ipKey)
}

func (l *loginLimiterSet) remaining(ipUserKey, userKey, ipKey string) time.Duration {
	r := l.ipUser.Remaining(ipUserKey)
	if v := l.user.Remaining(userKey); v > r {
		r = v
	}
	if v := l.ip.Remaining(ipKey); v > r {
		r = v
	}
	return r
}

// 登录/注册等场景允许返回给客户端的业务提示（服务层显式构造的固定文案）。
var loginSafeMessages = []string{
	"用户名或密码错误",
	"用户已被禁用",
	"用户名包含非法字符",
}

var registerSafeMessages = []string{
	"用户名已存在",
	"系统未配置可用的普通用户角色，注册已关闭，请联系管理员",
}

var userManageSafeMessages = []string{
	"用户名已存在",
	"用户不存在",
	"无效的状态值",
	"存在无效或已禁用的角色",
	"仅管理员可以分配管理员角色",
	"无权分配超出自身权限范围的角色",
	"仅管理员可以修改管理员账号",
	"仅管理员可以重置管理员密码",
	"仅管理员可以删除管理员账号",
	"不能禁用自己的账号",
	"不能删除自己的账号",
	"系统至少需要保留一个启用的管理员",
}

// UserController 用户控制器
type UserController struct {
	userService *services.UserService
}

// NewUserController 创建用户控制器
func NewUserController() *UserController {
	return &UserController{
		userService: &services.UserService{},
	}
}

// Register 用户注册
func (c *UserController) Register(ctx *gin.Context) {
	// 默认关闭公开注册：数据集成平台涉及服务器与数据库凭据，
	// 用户应由管理员通过「用户管理」创建。
	if !config.GlobalConfig.Auth.AllowRegister {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "系统未开放注册，请联系管理员创建账号"})
		return
	}

	var req types.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	if err := c.userService.Register(&req); err != nil {
		respondClientError(ctx, http.StatusBadRequest, err, "注册失败，请稍后重试", registerSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "注册成功"})
}

// Login 用户登录
func (c *UserController) Login(ctx *gin.Context) {
	var req types.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	// 获取客户端 IP：统一使用 gin 的 ClientIP，它只会按 server.trusted_proxies
	// 配置解析 X-Forwarded-For，避免直接信任可被伪造的请求头，并规范化为 IPv4（如可表示）。
	req.IP = utils.NormalizeIP(ctx.ClientIP())

	usernameKey := strings.ToLower(strings.TrimSpace(req.Username))
	limiterKey := req.IP + "|" + usernameKey
	limiters := getLoginLimiters()
	if !limiters.allowed(limiterKey, usernameKey, req.IP) {
		remaining := limiters.remaining(limiterKey, usernameKey, req.IP)
		minutes := int(remaining.Minutes()) + 1
		ctx.JSON(http.StatusTooManyRequests, gin.H{
			"error": fmt.Sprintf("登录失败次数过多，请 %d 分钟后再试", minutes),
		})
		return
	}

	resp, err := c.userService.Login(&req)
	if err != nil {
		limiters.fail(limiterKey, usernameKey, req.IP)
		// 使用 400 而非 401：401 会被前端全局拦截为「登录已过期」并跳转
		respondClientError(ctx, http.StatusBadRequest, err, "登录失败，请检查用户名和密码", loginSafeMessages...)
		return
	}
	limiters.reset(limiterKey, usernameKey, req.IP)

	// 设置Session
	session := sessions.Default(ctx)
	if session == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Session初始化失败"})
		return
	}

	// 检查session是否有效
	defer func() {
		if r := recover(); r != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Session操作失败"})
			return
		}
	}()

	session.Set("userID", resp.User.ID)
	session.Set("username", resp.User.Username)
	// 会话版本号：修改密码/登出后服务端递增版本，旧 Cookie 随即失效。
	session.Set("sessionVersion", resp.User.SessionVersion)
	// 为当前会话设置更安全的 Cookie 选项。
	// Secure 由配置 auth.cookie_secure 或实际 HTTPS 请求决定：
	// 生产环境应配置为 true；本地 http://localhost 开发可置为 false。
	session.Options(sessions.Options{
		Path:     "/",
		MaxAge:   config.GlobalConfig.Auth.Expiration,
		HttpOnly: true,
		Secure:   cookieSecure(ctx),
		SameSite: http.SameSiteLaxMode,
	})
	if err := session.Save(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Session保存失败"})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// GetUserInfo 获取用户信息
func (c *UserController) GetUserInfo(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	resp, err := c.userService.GetUserInfo(userID.(uint))
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取用户信息失败", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// UpdatePassword 修改密码
func (c *UserController) UpdatePassword(ctx *gin.Context) {
	var req types.UpdatePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.userService.UpdatePassword(userID, &req); err != nil {
		respondClientError(ctx, http.StatusBadRequest, err, "密码修改失败", "原密码错误")
		return
	}

	// 密码修改后服务端已递增会话版本，当前 Cookie 立即失效；同时主动清除，避免浏览器继续携带。
	if session := sessions.Default(ctx); session != nil {
		session.Clear()
		session.Options(sessions.Options{
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   cookieSecure(ctx),
			SameSite: http.SameSiteLaxMode,
		})
		_ = session.Save()
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "密码修改成功，请重新登录"})
}

// UpdateProfile 更新个人信息
func (c *UserController) UpdateProfile(ctx *gin.Context) {
	var req types.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.userService.UpdateProfile(userID, &req); err != nil {
		respondError(ctx, http.StatusBadRequest, "个人信息更新失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "个人信息更新成功"})
}

// UpdateUserStatus 更新用户状态
func (c *UserController) UpdateUserStatus(ctx *gin.Context) {
	var req types.UpdateUserStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	userID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	// 记录操作日志
	operatorID := ctx.GetUint("userID")
	operatorName := ctx.GetString("username")

	operatorIsAdmin, err := middleware.IsAdminContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	if uint(userID) == operatorID && req.Status != nil && *req.Status == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "不能禁用自己的账号"})
		return
	}
	if req.Status != nil && *req.Status == 0 {
		if last, checkErr := c.userService.IsLastEnabledAdmin(uint(userID)); checkErr == nil && last {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "系统至少需要保留一个启用的管理员"})
			return
		}
	}

	if err := c.userService.UpdateUserStatus(operatorID, operatorIsAdmin, uint(userID), &req); err != nil {
		// 记录失败日志
		services.LogOperation(
			operatorID,
			operatorName,
			"user",
			"update",
			fmt.Sprintf("更新用户状态失败，用户ID: %d", userID),
			ctx.ClientIP(),
			ctx.GetHeader("User-Agent"),
			req,
			0,
			err.Error(),
		)
		statusCode := http.StatusBadRequest
		if err.Error() == "仅管理员可以修改管理员账号" {
			statusCode = http.StatusForbidden
		}
		respondClientError(ctx, statusCode, err, "更新用户状态失败", userManageSafeMessages...)
		return
	}

	statusVal := 0
	if req.Status != nil {
		statusVal = *req.Status
	}

	// 记录成功日志
	services.LogOperation(
		operatorID,
		operatorName,
		"user",
		"update",
		fmt.Sprintf("更新用户状态成功，用户ID: %d，新状态: %d", userID, statusVal),
		ctx.ClientIP(),
		ctx.GetHeader("User-Agent"),
		req,
		1,
		"",
	)

	ctx.JSON(http.StatusOK, gin.H{"message": "用户状态更新成功"})
}

// GetUserList 获取用户列表
func (c *UserController) GetUserList(ctx *gin.Context) {
	var req types.UserListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	resp, err := c.userService.GetUserList(&req)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取用户列表失败", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// CreateUser 管理员创建用户
func (c *UserController) CreateUser(ctx *gin.Context) {
	var req types.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	operatorID := ctx.GetUint("userID")
	operatorIsAdmin, err := middleware.IsAdminContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	if err := c.userService.CreateUser(operatorID, operatorIsAdmin, &req); err != nil {
		services.LogOperation(
			operatorID, ctx.GetString("username"),
			"user", "create", fmt.Sprintf("创建用户失败: %s", req.Username),
			ctx.ClientIP(), ctx.GetHeader("User-Agent"),
			map[string]interface{}{"username": req.Username}, 0, err.Error(),
		)
		statusCode := http.StatusBadRequest
		if err.Error() == "仅管理员可以分配管理员角色" || err.Error() == "无权分配超出自身权限范围的角色" {
			statusCode = http.StatusForbidden
		}
		respondClientError(ctx, statusCode, err, "创建用户失败", userManageSafeMessages...)
		return
	}

	services.LogOperation(
		operatorID, ctx.GetString("username"),
		"user", "create", fmt.Sprintf("创建用户: %s", req.Username),
		ctx.ClientIP(), ctx.GetHeader("User-Agent"),
		map[string]interface{}{"username": req.Username}, 1, "",
	)
	ctx.JSON(http.StatusOK, gin.H{"message": "创建成功"})
}

// UpdateUser 管理员更新用户资料
func (c *UserController) UpdateUser(ctx *gin.Context) {
	userID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	var req types.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	operatorID := ctx.GetUint("userID")
	operatorIsAdmin, err := middleware.IsAdminContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	if uint(userID) == operatorID && req.Status != nil && *req.Status == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "不能禁用自己的账号"})
		return
	}
	if req.Status != nil && *req.Status == 0 {
		if last, checkErr := c.userService.IsLastEnabledAdmin(uint(userID)); checkErr == nil && last {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "系统至少需要保留一个启用的管理员"})
			return
		}
	}

	if err := c.userService.UpdateUser(operatorID, operatorIsAdmin, uint(userID), &req); err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "仅管理员可以修改管理员账号" {
			statusCode = http.StatusForbidden
		}
		respondClientError(ctx, statusCode, err, "更新用户失败", userManageSafeMessages...)
		return
	}

	services.LogOperation(
		operatorID, ctx.GetString("username"),
		"user", "update", fmt.Sprintf("更新用户资料，用户ID: %d", userID),
		ctx.ClientIP(), ctx.GetHeader("User-Agent"),
		map[string]interface{}{"user_id": userID}, 1, "",
	)
	ctx.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// ResetPassword 重置用户密码
func (c *UserController) ResetPassword(ctx *gin.Context) {
	// 获取用户ID
	userID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	// 绑定请求参数
	var req types.ResetPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	// 记录操作日志
	operatorID := ctx.GetUint("userID")
	operatorName := ctx.GetString("username")

	operatorIsAdmin, err := middleware.IsAdminContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	// 调用服务
	if err := c.userService.ResetPassword(operatorID, operatorIsAdmin, uint(userID), &req); err != nil {
		// 记录失败日志
		services.LogOperation(
			operatorID,
			operatorName,
			"user",
			"update",
			fmt.Sprintf("重置用户密码失败，用户ID: %d", userID),
			ctx.ClientIP(),
			ctx.GetHeader("User-Agent"),
			map[string]interface{}{"user_id": userID},
			0,
			err.Error(),
		)
		statusCode := http.StatusInternalServerError
		if err.Error() == "仅管理员可以重置管理员密码" {
			statusCode = http.StatusForbidden
		} else if err.Error() == "用户不存在" {
			statusCode = http.StatusBadRequest
		}
		respondClientError(ctx, statusCode, err, "密码重置失败", userManageSafeMessages...)
		return
	}

	// 记录成功日志
	services.LogOperation(
		operatorID,
		operatorName,
		"user",
		"update",
		fmt.Sprintf("重置用户密码成功，用户ID: %d", userID),
		ctx.ClientIP(),
		ctx.GetHeader("User-Agent"),
		map[string]interface{}{"user_id": userID},
		1,
		"",
	)

	ctx.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

// DeleteUser 删除用户
func (c *UserController) DeleteUser(ctx *gin.Context) {
	// 获取用户ID
	userID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	// 记录操作日志
	operatorID := ctx.GetUint("userID")
	operatorName := ctx.GetString("username")

	operatorIsAdmin, err := middleware.IsAdminContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	if uint(userID) == operatorID {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "不能删除自己的账号"})
		return
	}
	if last, checkErr := c.userService.IsLastEnabledAdmin(uint(userID)); checkErr == nil && last {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "系统至少需要保留一个启用的管理员"})
		return
	}

	// 调用服务删除用户
	if err := c.userService.DeleteUser(operatorID, operatorIsAdmin, uint(userID)); err != nil {
		// 记录失败日志
		services.LogOperation(
			operatorID,
			operatorName,
			"user",
			"delete",
			fmt.Sprintf("删除用户失败，用户ID: %d", userID),
			ctx.ClientIP(),
			ctx.GetHeader("User-Agent"),
			map[string]interface{}{"user_id": userID},
			0,
			err.Error(),
		)
		statusCode := http.StatusInternalServerError
		if err.Error() == "仅管理员可以删除管理员账号" {
			statusCode = http.StatusForbidden
		} else if err.Error() == "用户不存在" || err.Error() == "不能删除自己的账号" || err.Error() == "系统至少需要保留一个启用的管理员" {
			statusCode = http.StatusBadRequest
		}
		respondClientError(ctx, statusCode, err, "删除用户失败", userManageSafeMessages...)
		return
	}

	// 记录成功日志
	services.LogOperation(
		operatorID,
		operatorName,
		"user",
		"delete",
		fmt.Sprintf("删除用户成功，用户ID: %d", userID),
		ctx.ClientIP(),
		ctx.GetHeader("User-Agent"),
		map[string]interface{}{"user_id": userID},
		1,
		"",
	)

	ctx.JSON(http.StatusOK, gin.H{"message": "用户删除成功"})
}

// Logout 用户登出
func (c *UserController) Logout(ctx *gin.Context) {
	userID := ctx.GetUint("userID")
	username := ctx.GetString("username")

	if err := c.userService.Logout(userID); err != nil {
		respondError(ctx, http.StatusInternalServerError, "登出失败", err)
		return
	}

	// 记录登出日志
	services.LogOperation(
		userID,
		username,
		"user",
		"logout",
		"用户登出",
		ctx.ClientIP(),
		ctx.GetHeader("User-Agent"),
		nil,
		1,
		"",
	)

	// 清除 Session
	session := sessions.Default(ctx)
	if session != nil {
		session.Clear()
		session.Options(sessions.Options{
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   cookieSecure(ctx),
			SameSite: http.SameSiteLaxMode,
		})
		_ = session.Save()
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "登出成功"})
}

// isHTTPS 判断当前请求是否 HTTPS 或经由代理为 HTTPS
func isHTTPS(c *gin.Context) bool {
	if c.Request.TLS != nil {
		return true
	}
	proto := c.GetHeader("X-Forwarded-Proto")
	return strings.EqualFold(proto, "https")
}

// cookieSecure 会话 Cookie 是否带 Secure 标记。
// 配置项优先（生产环境强制开启），同时兼容直接以 HTTPS 访问的场景。
func cookieSecure(c *gin.Context) bool {
	return config.GlobalConfig.Auth.CookieSecure || isHTTPS(c)
}
