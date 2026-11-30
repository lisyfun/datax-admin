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
	var count int64
	err := models.DB.Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.deleted_at IS NULL AND roles.deleted_at IS NULL AND roles.status = 1 AND roles.code = ?", userID, "admin").
		Count(&count).Error
	return count > 0, err
}

// userPermissionIDSet 返回用户当前持有的全部权限 ID
func userPermissionIDSet(userID uint) (map[uint]struct{}, error) {
	var ids []uint
	err := models.DB.Table("permissions").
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
// 禁止修改自己的角色（防止自我提权），且只有管理员可以分配内置 admin 角色；
// 非管理员分配角色时，目标角色的权限不得超出其自身权限范围。
func (s *RoleService) UpdateUserRoles(operatorID uint, operatorIsAdmin bool, userID uint, req *types.UpdateUserRolesRequest) error {
	if operatorID == userID {
		return errors.New("不能修改自己的角色")
	}

	var roles []models.Role
	if len(req.RoleIDs) > 0 {
		if err := models.DB.Where("id IN ? AND status = 1", req.RoleIDs).Find(&roles).Error; err != nil {
			return err
		}
		if len(roles) != len(req.RoleIDs) {
			return errors.New("存在无效或已禁用的角色")
		}
	}

	for _, role := range roles {
		if strings.EqualFold(role.Code, "admin") && !operatorIsAdmin {
			return errors.New("仅管理员可以分配管理员角色")
		}
	}

	if !operatorIsAdmin {
		ownedSet, err := userPermissionIDSet(operatorID)
		if err != nil {
			return err
		}
		var assignedPermIDs []uint
		if len(req.RoleIDs) > 0 {
			if err := models.DB.Model(&models.RolePermission{}).
				Where("role_id IN ? AND deleted_at IS NULL", req.RoleIDs).
				Distinct("permission_id").
				Pluck("permission_id", &assignedPermIDs).Error; err != nil {
				return err
			}
		}
		for _, permID := range assignedPermIDs {
			if _, ok := ownedSet[permID]; !ok {
				return errors.New("无权分配超出自身权限范围的角色")
			}
		}
	}

	return models.DB.Transaction(func(tx *gorm.DB) error {
		// 删除原有角色
		if err := tx.Where("user_id = ?", userID).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}

		// 添加新角色
		for _, roleID := range req.RoleIDs {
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
