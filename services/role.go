package services

import (
	"datax-admin/models"
	"datax-admin/types"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// 系统保留角色编码：admin 为内置管理员角色，user 为自助注册默认角色。
// 保留编码不允许通过角色管理创建，避免伪造出新的「管理员」角色。
var reservedRoleCodes = map[string]struct{}{
	"admin": {},
	"user":  {},
}

func isReservedRoleCode(code string) bool {
	_, ok := reservedRoleCodes[strings.ToLower(strings.TrimSpace(code))]
	return ok
}

// isAdminUser 判断用户是否拥有启用的管理员角色
func isAdminUser(userID uint) (bool, error) {
	return isAdminUserWithDB(models.DB, userID)
}

func isAdminUserWithDB(db *gorm.DB, userID uint) (bool, error) {
	var count int64
	err := db.Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.deleted_at IS NULL AND roles.deleted_at IS NULL AND roles.status = 1 AND roles.code = ?", userID, "admin").
		Count(&count).Error
	return count > 0, err
}

// isLastEnabledAdminWithDB 判断用户是否为最后一个启用状态的管理员
func isLastEnabledAdminWithDB(db *gorm.DB, userID uint) (bool, error) {
	isAdmin, err := isAdminUserWithDB(db, userID)
	if err != nil || !isAdmin {
		return false, err
	}

	var adminCount int64
	err = db.Table("users").
		Joins("JOIN user_roles ON user_roles.user_id = users.id AND user_roles.deleted_at IS NULL").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.deleted_at IS NULL AND roles.status = 1").
		Where("roles.code = ? AND users.status = 1 AND users.deleted_at IS NULL", "admin").
		Distinct("users.id").
		Count(&adminCount).Error
	if err != nil {
		return false, err
	}
	return adminCount <= 1, nil
}

// userPermissionIDSet 返回用户当前持有的全部权限 ID
func userPermissionIDSet(userID uint) (map[uint]struct{}, error) {
	return userPermissionIDSetWithDB(models.DB, userID)
}

func userPermissionIDSetWithDB(db *gorm.DB, userID uint) (map[uint]struct{}, error) {
	var ids []uint
	err := db.Table("permissions").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id AND role_permissions.deleted_at IS NULL").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id AND user_roles.deleted_at IS NULL").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.deleted_at IS NULL AND roles.status = 1").
		Where("user_roles.user_id = ? AND permissions.deleted_at IS NULL AND permissions.status = 1", userID).
		Distinct("permissions.id").
		Pluck("permissions.id", &ids).Error
	if err != nil {
		return nil, err
	}
	set := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set, nil
}

// deduplicateUintIDs 去重并保持原顺序
func deduplicateUintIDs(ids []uint) []uint {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[uint]struct{}, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// validateRoleAssignment 校验角色分配合法性：
// 1. 所有角色必须存在且启用
// 2. 非管理员不能分配内置 admin 角色
// 3. 非管理员分配的角色权限不得超出自身权限集合
func validateRoleAssignment(db *gorm.DB, operatorID uint, operatorIsAdmin bool, rawRoleIDs []uint) ([]models.Role, []uint, error) {
	roleIDs := deduplicateUintIDs(rawRoleIDs)
	if len(roleIDs) == 0 {
		return nil, nil, nil
	}

	var roles []models.Role
	if err := db.Where("id IN ? AND status = 1", roleIDs).Find(&roles).Error; err != nil {
		return nil, nil, err
	}
	if len(roles) != len(roleIDs) {
		return nil, nil, errors.New("存在无效或已禁用的角色")
	}

	for _, role := range roles {
		if strings.EqualFold(role.Code, "admin") && !operatorIsAdmin {
			return nil, nil, errors.New("仅管理员可以分配管理员角色")
		}
	}

	if !operatorIsAdmin {
		ownedSet, err := userPermissionIDSetWithDB(db, operatorID)
		if err != nil {
			return nil, nil, err
		}
		var assignedPermIDs []uint
		if err := db.Table("role_permissions").
			Joins("JOIN permissions ON permissions.id = role_permissions.permission_id AND permissions.deleted_at IS NULL AND permissions.status = 1").
			Where("role_permissions.role_id IN ? AND role_permissions.deleted_at IS NULL", roleIDs).
			Distinct("role_permissions.permission_id").
			Pluck("role_permissions.permission_id", &assignedPermIDs).Error; err != nil {
			return nil, nil, err
		}
		for _, permID := range assignedPermIDs {
			if _, ok := ownedSet[permID]; !ok {
				return nil, nil, errors.New("无权分配超出自身权限范围的角色")
			}
		}
	}

	return roles, roleIDs, nil
}

// RoleService 角色服务
type RoleService struct{}

// CreateRole 创建角色
func (s *RoleService) CreateRole(req *types.CreateRoleRequest) error {
	code := strings.TrimSpace(req.Code)
	if isReservedRoleCode(code) {
		return errors.New("角色编码 admin/user 为系统保留，禁止创建")
	}

	var count int64
	if err := models.DB.Model(&models.Role{}).Where("code = ?", code).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("角色编码已存在")
	}

	role := &models.Role{
		Name:        strings.TrimSpace(req.Name),
		Code:        code,
		Description: req.Description,
		Status:      1,
	}

	return models.DB.Create(role).Error
}

// UpdateRole 更新角色
func (s *RoleService) UpdateRole(id uint, req *types.UpdateRoleRequest) error {
	var role models.Role
	if err := models.DB.First(&role, id).Error; err != nil {
		return err
	}
	// 内置管理员角色不可修改（改名或禁用都会影响管理员判定）
	if strings.EqualFold(role.Code, "admin") {
		return errors.New("内置管理员角色不允许修改")
	}

	return models.DB.Model(&role).Updates(map[string]any{
		"name":        req.Name,
		"description": req.Description,
		"status":      req.Status,
	}).Error
}

// DeleteRole 删除角色
func (s *RoleService) DeleteRole(id uint) error {
	var role models.Role
	if err := models.DB.First(&role, id).Error; err != nil {
		return err
	}
	if isReservedRoleCode(role.Code) {
		return errors.New("系统保留角色不允许删除")
	}

	return models.DB.Transaction(func(tx *gorm.DB) error {
		// 删除角色
		if err := tx.Delete(&models.Role{}, id).Error; err != nil {
			return err
		}

		// 删除角色关联的权限
		if err := tx.Where("role_id = ?", id).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}

		// 删除用户关联的角色
		if err := tx.Where("role_id = ?", id).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}

		return nil
	})
}

// GetRoleList 获取角色列表
func (s *RoleService) GetRoleList(req *types.RoleListRequest) (*types.RoleListResponse, error) {
	var total int64
	var roles []models.Role

	query := models.DB.Model(&models.Role{})
	if req.Keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ? OR description LIKE ?",
			"%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	if err := query.Limit(req.PageSize).Offset((req.Page - 1) * req.PageSize).Find(&roles).Error; err != nil {
		return nil, err
	}

	items := make([]types.RoleResponse, len(roles))
	for i, role := range roles {
		items[i] = types.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Code:        role.Code,
			Description: role.Description,
			Status:      role.Status,
		}
	}

	return &types.RoleListResponse{
		Total: total,
		Items: items,
	}, nil
}

// UpdateRolePermissions 更新角色权限。
// operatorID 为当前操作者；禁止修改自己所属角色的权限（自我提权），
// 非管理员还不得授予自己未持有的权限，内置 admin 角色权限不可变更。
func (s *RoleService) UpdateRolePermissions(operatorID, roleID uint, req *types.UpdateRolePermissionsRequest) error {
	var role models.Role
	if err := models.DB.First(&role, roleID).Error; err != nil {
		return err
	}
	if strings.EqualFold(role.Code, "admin") {
		return errors.New("内置管理员角色权限不允许修改")
	}

	// 操作者是否属于该角色
	var selfCount int64
	if err := models.DB.Model(&models.UserRole{}).
		Where("user_id = ? AND role_id = ? AND deleted_at IS NULL", operatorID, roleID).
		Count(&selfCount).Error; err != nil {
		return err
	}
	if selfCount > 0 {
		return errors.New("不能修改自己所属角色的权限")
	}

	// 非管理员只能授予自己已持有的权限，避免借助角色管理越权
	operatorIsAdmin, err := isAdminUser(operatorID)
	if err != nil {
		return err
	}
	if !operatorIsAdmin {
		ownedSet, err := userPermissionIDSet(operatorID)
		if err != nil {
			return err
		}
		for _, permID := range req.PermissionIDs {
			if _, ok := ownedSet[permID]; !ok {
				return fmt.Errorf("无权授予自己未持有的权限: %d", permID)
			}
		}
	}

	return models.DB.Transaction(func(tx *gorm.DB) error {
		// 删除原有权限
		if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}

		// 添加新权限
		for _, permID := range req.PermissionIDs {
			rp := &models.RolePermission{
				RoleID:       roleID,
				PermissionID: permID,
			}
			if err := tx.Create(rp).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetRolePermissions 获取角色的权限ID列表
func (s *RoleService) GetRolePermissions(roleID uint) ([]uint, error) {
	var permissions []uint
	err := models.DB.Model(&models.RolePermission{}).
		Where("role_id = ?", roleID).
		Pluck("permission_id", &permissions).Error
	return permissions, err
}

// UpdateUserRoles 更新用户角色。
// 禁止修改自己的角色（防止自我提权），非管理员不得修改管理员账号的角色，
// 禁止移除最后一个启用管理员的 admin 角色；
// 非管理员分配角色时，目标角色的权限不得超出其自身权限范围。
func (s *RoleService) UpdateUserRoles(operatorID uint, operatorIsAdmin bool, userID uint, req *types.UpdateUserRolesRequest) error {
	if operatorID == userID {
		return errors.New("不能修改自己的角色")
	}

	return models.DB.Transaction(func(tx *gorm.DB) error {
		var targetUser models.User
		if err := tx.First(&targetUser, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在")
			}
			return err
		}

		targetIsAdmin, err := isAdminUserWithDB(tx, userID)
		if err != nil {
			return err
		}
		if targetIsAdmin && !operatorIsAdmin {
			return errors.New("仅管理员可以修改管理员账号的角色")
		}

		roles, roleIDs, err := validateRoleAssignment(tx, operatorID, operatorIsAdmin, req.RoleIDs)
		if err != nil {
			return err
		}

		// 若目标用户当前是管理员，且新角色列表中不再包含 admin，则不得移除最后一个启用管理员
		if targetIsAdmin {
			keepsAdmin := false
			for _, role := range roles {
				if strings.EqualFold(role.Code, "admin") {
					keepsAdmin = true
					break
				}
			}
			if !keepsAdmin {
				last, err := isLastEnabledAdminWithDB(tx, userID)
				if err != nil {
					return err
				}
				if last {
					return errors.New("系统至少需要保留一个启用的管理员")
				}
			}
		}

		// 删除原有角色
		if err := tx.Where("user_id = ?", userID).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}

		// 添加新角色
		for _, roleID := range roleIDs {
			ur := &models.UserRole{
				UserID: userID,
				RoleID: roleID,
			}
			if err := tx.Create(ur).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetUserRoles 获取用户的角色ID列表
func (s *RoleService) GetUserRoles(userID uint) ([]uint, error) {
	var roles []uint
	err := models.DB.Model(&models.UserRole{}).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Pluck("role_id", &roles).Error
	return roles, err
}
