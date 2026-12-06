package services

import (
	"datax-admin/models"
	"datax-admin/types"
	"datax-admin/utils"
	"datax-admin/utils/logger"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct{}

// Register 用户注册
func (s *UserService) Register(req *types.RegisterRequest) error {
	var count int64
	// 使用参数化查询，防止SQL注入
	if err := models.DB.Model(&models.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("用户名已存在")
	}

	// 对用户输入进行净化处理，防止XSLT和其他注入攻击
	safeUsername := strings.TrimSpace(req.Username)
	safeNickname := strings.TrimSpace(req.Nickname)
	safeEmail := strings.TrimSpace(req.Email)

	// 开启事务
	return models.DB.Transaction(func(tx *gorm.DB) error {
		user := &models.User{
			Username:       safeUsername,
			Nickname:       safeNickname,
			Email:          safeEmail,
			SessionVersion: 1,
		}
		if err := user.SetPassword(req.Password); err != nil {
			return err
		}

		// 创建用户
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// 查找默认角色（普通用户角色）。
		// 找不到时直接拒绝注册，绝不回退到任意角色（否则可能把管理员角色授予自助注册用户）。
		var defaultRole models.Role
		if err := tx.Where("code = ? AND status = 1", "user").First(&defaultRole).Error; err != nil {
			return errors.New("系统未配置可用的普通用户角色，注册已关闭，请联系管理员")
		}

		// 为用户分配默认角色
		userRole := &models.UserRole{
			UserID: user.ID,
			RoleID: defaultRole.ID,
		}
		return tx.Create(userRole).Error
	})
}

// Login 用户登录
func (s *UserService) Login(req *types.LoginRequest) (*types.LoginResponse, error) {
	// 防止XSLT注入攻击
	safeUsername := strings.TrimSpace(req.Username)
	safePassword := req.Password // 不修改密码，因为它会被hash比较

	// 验证用户输入是否包含恶意XML标签
	if strings.Contains(safeUsername, "<") {
		return nil, errors.New("用户名包含非法字符")
	}

	var user models.User
	// 使用参数化查询，防止SQL注入
	if err := models.DB.Where("username = ?", safeUsername).First(&user).Error; err != nil {
		// 不区分「用户不存在」和「密码错误」，避免用户名枚举
		return nil, errors.New("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status == 0 {
		return nil, errors.New("用户已被禁用")
	}

	if !utils.ComparePasswords(user.Password, safePassword) {
		return nil, errors.New("用户名或密码错误")
	}

	// 不再生成JWT token，改用session
	// token, err := utils.GenerateToken(user.ID, user.Username)
	// if err != nil {
	//	return nil, err
	// }

	// 记录登录日志
	loginLog := models.LoginLog{
		UserID:    user.ID,
		Username:  user.Username,
		IP:        utils.NormalizeIP(req.IP),
		LoginTime: time.Now(),
	}
	if err := models.DB.Create(&loginLog).Error; err != nil {
		logger.Error("记录登录日志失败: %v", err)
	}

	// 更新用户在线状态
	UpdateUserOnlineStatus(user.ID)

	sessionVersion := user.SessionVersion
	if sessionVersion == 0 {
		sessionVersion = 1
	}

	return &types.LoginResponse{
		// Token: token, // 不再返回token
		User: types.UserInfo{
			ID:             user.ID,
			Username:       user.Username,
			Nickname:       user.Nickname,
			Avatar:         user.Avatar,
			Email:          user.Email,
			Status:         user.Status,
			SessionVersion: sessionVersion,
		},
	}, nil
}

// Logout 用户登出
func (s *UserService) Logout(userID uint) error {
	// 移除用户在线状态
	RemoveUserOnlineStatus(userID)
	// 递增会话版本，使已签发（包括可能被窃取）的 Cookie 立即失效。
	return bumpSessionVersion(userID)
}

// bumpSessionVersion 递增用户会话版本号，吊销此前签发的所有会话。
// 使用 CASE 将历史数据中可能为 0 的版本先归一化为 1，再递增到 2，
// 确保旧会话一定失效。
func bumpSessionVersion(userID uint) error {
	return models.DB.Model(&models.User{}).
		Where("id = ?", userID).
		UpdateColumn("session_version", gorm.Expr("CASE WHEN session_version < 1 THEN 2 ELSE session_version + 1 END")).
		Error
}

// GetUserInfo 获取用户信息
func (s *UserService) GetUserInfo(userID uint) (*types.UserResponse, error) {
	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}

	return &types.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
		Email:    user.Email,
		Avatar:   user.Avatar,
		Status:   user.Status,
	}, nil
}

// UpdatePassword 修改密码
func (s *UserService) UpdatePassword(userID uint, req *types.UpdatePasswordRequest) error {
	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		return err
	}

	if !user.CheckPassword(req.OldPassword) {
		return errors.New("原密码错误")
	}

	if err := user.SetPassword(req.NewPassword); err != nil {
		return err
	}

	if err := models.DB.Save(&user).Error; err != nil {
		return err
	}

	// 修改密码后吊销所有旧会话（含被窃取的 Cookie）。
	return bumpSessionVersion(userID)
}

// UpdateProfile 更新个人信息
func (s *UserService) UpdateProfile(userID uint, req *types.UpdateProfileRequest) error {
	updates := map[string]any{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	return models.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
}

// UpdateUserStatus 更新用户状态
func (s *UserService) UpdateUserStatus(operatorID uint, operatorIsAdmin bool, userID uint, req *types.UpdateUserStatusRequest) error {
	// 检查状态值是否有效
	if req.Status != nil && (*req.Status != 0 && *req.Status != 1) {
		return errors.New("无效的状态值")
	}
	if userID == operatorID && req.Status != nil && *req.Status == 0 {
		return errors.New("不能禁用自己的账号")
	}

	// 先检查用户是否存在
	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return err
	}

	targetIsAdmin, err := isAdminUser(userID)
	if err != nil {
		return err
	}
	if targetIsAdmin && !operatorIsAdmin {
		return errors.New("仅管理员可以修改管理员账号")
	}
	if req.Status != nil && *req.Status == 0 {
		if last, err := isLastEnabledAdminWithDB(models.DB, userID); err != nil {
			return err
		} else if last {
			return errors.New("系统至少需要保留一个启用的管理员")
		}
	}

	// 更新状态
	return models.DB.Model(&user).Update("status", req.Status).Error
}

// GetUserList 获取用户列表
func (s *UserService) GetUserList(req *types.UserListRequest) (*types.UserListResponse, error) {
	var total int64
	var users []struct {
		models.User
		RoleNames string `gorm:"column:role_names"`
	}

	// 基础查询 - 使用数据库兼容的聚合函数
	var selectSQL string
	// GaussDB 与 PostgreSQL 语法一致（Dialector.Name() 返回 "gaussdb"）
	dbType := models.DB.Dialector.Name()
	if dbType == "postgres" || dbType == "gaussdb" {
		selectSQL = "users.*, STRING_AGG(DISTINCT roles.name, ',') as role_names"
	} else {
		selectSQL = "users.*, GROUP_CONCAT(DISTINCT roles.name SEPARATOR ',') as role_names"
	}

	query := models.DB.Model(&models.User{}).
		Select(selectSQL).
		Joins("LEFT JOIN user_roles ON users.id = user_roles.user_id AND user_roles.deleted_at IS NULL").
		Joins("LEFT JOIN roles ON user_roles.role_id = roles.id AND roles.deleted_at IS NULL AND roles.status = 1").
		Group("users.id, users.username, users.password, users.nickname, users.email, users.avatar, users.status, users.session_version, users.created_at, users.updated_at, users.deleted_at")

	if req.Username != "" {
		query = query.Where("users.username LIKE ?", "%"+req.Username+"%")
	}
	if req.Status != nil {
		query = query.Where("users.status = ?", *req.Status)
	}

	// 获取总数（需要去掉 GROUP BY 和 SELECT）
	countQuery := models.DB.Model(&models.User{})
	if req.Username != "" {
		countQuery = countQuery.Where("username LIKE ?", "%"+req.Username+"%")
	}
	if req.Status != nil {
		countQuery = countQuery.Where("status = ?", *req.Status)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// 获取分页数据
	if err := query.Limit(req.PageSize).
		Offset((req.Page - 1) * req.PageSize).
		Find(&users).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	list := make([]types.UserInfo, len(users))
	for i, user := range users {
		var roleList []types.RoleInfo
		if user.RoleNames != "" {
			roleNames := strings.Split(user.RoleNames, ",")
			roleList = make([]types.RoleInfo, len(roleNames))
			for j, name := range roleNames {
				roleList[j] = types.RoleInfo{
					Name: name,
				}
			}
		}

		list[i] = types.UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Email:    user.Email,
			Avatar:   user.Avatar,
			Status:   user.Status,
			Roles:    roleList,
		}
	}

	return &types.UserListResponse{
		Total: total,
		List:  list,
	}, nil
}

// CreateUser 管理员创建用户
func (s *UserService) CreateUser(operatorID uint, operatorIsAdmin bool, req *types.CreateUserRequest) error {
	safeUsername := strings.TrimSpace(req.Username)
	if req.Status != nil && (*req.Status != 0 && *req.Status != 1) {
		return errors.New("无效的状态值")
	}

	var count int64
	if err := models.DB.Model(&models.User{}).Where("username = ?", safeUsername).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("用户名已存在")
	}

	return models.DB.Transaction(func(tx *gorm.DB) error {
		var roleIDs []uint
		if len(req.RoleIDs) > 0 {
			var err error
			_, roleIDs, err = validateRoleAssignment(tx, operatorID, operatorIsAdmin, req.RoleIDs)
			if err != nil {
				return err
			}
		} else {
			var defaultRole models.Role
			if err := tx.Where("code = ? AND status = 1", "user").First(&defaultRole).Error; err == nil {
				roleIDs = []uint{defaultRole.ID}
			}
		}

		user := &models.User{
			Username:       safeUsername,
			Nickname:       strings.TrimSpace(req.Nickname),
			Email:          strings.TrimSpace(req.Email),
			Status:         1,
			SessionVersion: 1,
		}
		if req.Status != nil {
			user.Status = *req.Status
		}
		if err := user.SetPassword(req.Password); err != nil {
			return err
		}
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		for _, roleID := range roleIDs {
			if err := tx.Create(&models.UserRole{UserID: user.ID, RoleID: roleID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// UpdateUser 管理员更新用户资料/状态
func (s *UserService) UpdateUser(operatorID uint, operatorIsAdmin bool, userID uint, req *types.UpdateUserRequest) error {
	if req.Status != nil && (*req.Status != 0 && *req.Status != 1) {
		return errors.New("无效的状态值")
	}
	if userID == operatorID && req.Status != nil && *req.Status == 0 {
		return errors.New("不能禁用自己的账号")
	}

	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return err
	}

	targetIsAdmin, err := isAdminUser(userID)
	if err != nil {
		return err
	}
	if targetIsAdmin && !operatorIsAdmin {
		return errors.New("仅管理员可以修改管理员账号")
	}
	if req.Status != nil && *req.Status == 0 {
		if last, err := isLastEnabledAdminWithDB(models.DB, userID); err != nil {
			return err
		} else if last {
			return errors.New("系统至少需要保留一个启用的管理员")
		}
	}

	updates := map[string]any{}
	if req.Nickname != nil {
		updates["nickname"] = strings.TrimSpace(*req.Nickname)
	}
	if req.Email != nil {
		updates["email"] = strings.TrimSpace(*req.Email)
	}
	if req.Avatar != nil {
		updates["avatar"] = *req.Avatar
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) == 0 {
		return nil
	}
	return models.DB.Model(&user).Updates(updates).Error
}

// IsLastEnabledAdmin 判断用户是否为最后一个启用状态的管理员
func (s *UserService) IsLastEnabledAdmin(userID uint) (bool, error) {
	return isLastEnabledAdminWithDB(models.DB, userID)
}

// ResetPassword 重置用户密码
func (s *UserService) ResetPassword(operatorID uint, operatorIsAdmin bool, userID uint, req *types.ResetPasswordRequest) error {
	// 先检查用户是否存在
	var user models.User
	if err := models.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return err
	}

	targetIsAdmin, err := isAdminUser(userID)
	if err != nil {
		return err
	}
	if targetIsAdmin && !operatorIsAdmin {
		return errors.New("仅管理员可以重置管理员密码")
	}

	// 设置新密码
	if err := user.SetPassword(req.Password); err != nil {
		return err
	}

	// 保存前检查密码是否已加密
	if len(user.Password) < 60 {
		return errors.New("密码加密失败")
	}

	if err := models.DB.Save(&user).Error; err != nil {
		return err
	}

	// 重置密码后吊销该用户所有旧会话。
	if err := bumpSessionVersion(userID); err != nil {
		return err
	}

	// 验证新密码是否可以正确验证
	if !user.CheckPassword(req.Password) {
		return errors.New("密码设置失败，无法验证")
	}

	return nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(operatorID uint, operatorIsAdmin bool, userID uint) error {
	if userID == operatorID {
		return errors.New("不能删除自己的账号")
	}

	// 开启事务
	tx := models.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 检查用户是否存在
	user := &models.User{}
	if err := tx.First(user, userID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return err
	}

	targetIsAdmin, err := isAdminUserWithDB(tx, userID)
	if err != nil {
		tx.Rollback()
		return err
	}
	if targetIsAdmin && !operatorIsAdmin {
		tx.Rollback()
		return errors.New("仅管理员可以删除管理员账号")
	}
	if last, err := isLastEnabledAdminWithDB(tx, userID); err != nil {
		tx.Rollback()
		return err
	} else if last {
		tx.Rollback()
		return errors.New("系统至少需要保留一个启用的管理员")
	}

	// 删除用户角色关联
	if err := tx.Where("user_id = ?", userID).Delete(&models.UserRole{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 软删除用户
	if err := tx.Delete(user).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
