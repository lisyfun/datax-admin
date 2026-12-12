package models

import (
	"crypto/rand"
	"database/sql"
	"datax-admin/config"
	"datax-admin/utils/logger"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"
)

// builtinMenuSync 内置菜单的规范结构，启动时按 code 校正已有数据库，
// 避免历史安装沿用旧的菜单名、父级或组件路径。
var builtinMenuSync = map[string]struct {
	name      string
	parentID  uint
	path      string
	component string
}{
	"tools.kafka": {name: "Kafka 管理", parentID: 1, path: "kafka", component: "views/kafka/index.vue"},
	"tools.redis": {name: "Redis 管理", parentID: 1, path: "redis", component: "views/redis/index.vue"},
}

// syncBuiltinMenus 幂等校正内置菜单结构（含软删除记录）。
func syncBuiltinMenus() {
	for code, want := range builtinMenuSync {
		result := DB.Unscoped().Model(&Permission{}).
			Where("code = ? AND (name <> ? OR parent_id <> ? OR path <> ? OR component <> ?)",
				code, want.name, want.parentID, want.path, want.component).
			Updates(map[string]any{
				"name":      want.name,
				"parent_id": want.parentID,
				"path":      want.path,
				"component": want.component,
			})
		if result.Error != nil {
			logger.Error("校正内置菜单失败 (code=%s): %v", code, result.Error)
			continue
		}
		if result.RowsAffected > 0 {
			logger.Info("已校正内置菜单结构: %s", code)
		}
	}
}

// syncSecurityPermissions 幂等补齐「系统管理 → 安全设置」菜单与按钮权限。
// 该页面仅管理员可访问，管理员在权限查询中会直接返回全部菜单，因此无需额外分配角色权限；
// 使用按 code 查询而不是固定 ID，避免与用户自定义权限的 ID 冲突。
func syncSecurityPermissions() {
	type securityPermissionRule struct {
		Name       string
		Code       string
		Type       string
		ParentCode string
		Path       string
		Component  string
		Icon       string
		Sort       int
	}

	rules := []securityPermissionRule{
		{
			Name:       "安全设置",
			Code:       "system.security",
			Type:       "menu",
			ParentCode: "system",
			Path:       "security",
			Component:  "views/system/security/index.vue",
			Icon:       "icon-safe",
			Sort:       3,
		},
		{Name: "安全设置查询", Code: "system.security.query", Type: "button", ParentCode: "system.security"},
		{Name: "安全设置修改", Code: "system.security.update", Type: "button", ParentCode: "system.security"},
	}

	for _, rule := range rules {
		var existing Permission
		err := DB.Unscoped().Where("code = ?", rule.Code).First(&existing).Error
		if err == nil {
			if existing.DeletedAt.Valid {
				if restoreErr := DB.Unscoped().Model(&existing).Update("deleted_at", nil).Error; restoreErr != nil {
					logger.Error("恢复安全设置权限失败 (code=%s): %v", rule.Code, restoreErr)
				}
			}
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Error("查询安全设置权限失败 (code=%s): %v", rule.Code, err)
			continue
		}

		var parentID *uint
		if rule.ParentCode != "" {
			var parent Permission
			if parentErr := DB.Where("code = ?", rule.ParentCode).First(&parent).Error; parentErr != nil {
				logger.Error("安全设置权限的父级菜单不存在 (code=%s parent=%s): %v", rule.Code, rule.ParentCode, parentErr)
				continue
			}
			pid := parent.ID
			parentID = &pid
		}

		cache := 1
		if rule.Type == "button" {
			cache = 0
		}
		permission := Permission{
			Name:      rule.Name,
			Code:      rule.Code,
			Type:      rule.Type,
			ParentID:  parentID,
			Path:      rule.Path,
			Component: rule.Component,
			Icon:      rule.Icon,
			Sort:      rule.Sort,
			Status:    1,
			Hidden:    0,
			Cache:     cache,
		}
		if createErr := DB.Create(&permission).Error; createErr != nil {
			logger.Error("创建安全设置权限失败 (code=%s): %v", rule.Code, createErr)
		}
	}
}

// InitDefaultData 初始化默认数据
func InitDefaultData() error {
	logger.Info("开始初始化默认数据...")

	// 无论是否跳过默认数据初始化，都要先校正内置菜单结构
	syncBuiltinMenus()

	// 检查是否强制重置
	forceReset := config.GlobalConfig.Init.ForceReset

	// 检查是否已有数据
	var userCount, roleCount, permissionCount int64

	if err := DB.Model(&User{}).Count(&userCount).Error; err != nil {
		return err
	}

	if err := DB.Model(&Role{}).Count(&roleCount).Error; err != nil {
		return err
	}

	if err := DB.Model(&Permission{}).Count(&permissionCount).Error; err != nil {
		return err
	}

	// 只要已经存在用户，就说明系统完成过初始化，不再写入任何默认数据。
	if userCount > 0 && !forceReset {
		logger.Info("检测到已有用户数据，跳过默认数据初始化")
		logger.Info("如需重新初始化，请在配置文件中设置 init.force_reset: true")
		// 即使跳过初始化，也校正一次序列，修复历史版本显式 ID 初始化导致的滞后。
		syncSequencesBestEffort()
		// 老部署升级后补齐新增的安全设置菜单，避免管理后台看不到入口。
		// 必须放在序列校正之后：该菜单使用自增 ID，PostgreSQL 下序列未推进会主键冲突。
		syncSecurityPermissions()
		return nil
	}

	if forceReset {
		logger.Info("强制重置模式：清空现有数据...")
		if err := clearExistingData(); err != nil {
			return err
		}
	}

	if !forceReset && (roleCount > 0 || permissionCount > 0) {
		// 例如导入了 sql/datax_admin.sql（只含角色/权限，不含内置管理员），
		// 此时只需补齐缺失数据并创建初始管理员，不覆盖已有配置。
		logger.Info("检测到已有角色/权限数据，仅补齐缺失的初始化数据")
	}

	// 使用幂等写入：已存在的角色/权限会被跳过，因此既支持全新数据库，
	// 也支持导入了角色/权限种子但缺少内置管理员的场景。
	err := DB.Transaction(func(tx *gorm.DB) error {
		// 1. 创建默认角色
		if err := createDefaultRoles(tx); err != nil {
			return err
		}

		// 2. 创建默认权限菜单
		if err := createDefaultPermissions(tx); err != nil {
			return err
		}

		// 3. 分配角色权限
		if err := assignRolePermissions(tx); err != nil {
			return err
		}

		// 4. 仅在没有任何用户时创建默认管理员，避免覆盖真实账号
		var currentUserCount int64
		if err := tx.Model(&User{}).Count(&currentUserCount).Error; err != nil {
			return err
		}
		if currentUserCount == 0 {
			if err := createDefaultAdmin(tx); err != nil {
				return err
			}
		} else {
			logger.Info("已存在用户数据，跳过初始管理员创建")
		}

		logger.Info("默认数据初始化完成")
		return nil
	})
	if err != nil {
		return err
	}

	// 初始化使用显式主键（管理员 ID=1、权限固定 ID），PostgreSQL 不会自动推进序列，
	// 这里统一校正，确保后续自增插入不会主键冲突。
	syncSequencesBestEffort()

	// 补齐安全设置菜单与按钮权限（全新安装与老部署升级都走这里）。
	// 必须放在序列校正之后：该菜单使用自增 ID，PostgreSQL 下序列未推进会主键冲突。
	syncSecurityPermissions()
	return nil
}

// syncSequencesBestEffort 初始化后同步显式 ID 表的序列。
// 失败只记录日志、不阻断启动（例如数据库账号缺少序列权限时仍可启动，
// 但需要运维按日志手工校正）。
func syncSequencesBestEffort() {
	if err := syncExplicitIDSequences(DB); err != nil {
		logger.Error("同步自增序列失败（服务仍将启动，请检查数据库序列状态）: %v", err)
	}
}

// createDefaultRoles 创建默认角色
func createDefaultRoles(tx *gorm.DB) error {
	roles := []Role{
		{
			Name:        "超级管理员",
			Code:        "admin",
			Description: "系统超级管理员，拥有所有权限",
			Status:      1,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Name:        "普通用户",
			Code:        "user",
			Description: "普通用户角色，拥有基本权限",
			Status:      1,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, role := range roles {
		if err := ensureRole(tx, &role); err != nil {
			return err
		}
	}

	logger.Info("默认角色创建完成")
	return nil
}

// ensureRole 幂等创建角色：已存在则跳过，被软删除则恢复。
func ensureRole(tx *gorm.DB, role *Role) error {
	var existing Role
	err := tx.Unscoped().Where("code = ?", role.Code).First(&existing).Error
	if err == nil {
		if existing.DeletedAt.Valid {
			return tx.Unscoped().Model(&existing).Update("deleted_at", nil).Error
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return tx.Create(role).Error
}

// createDefaultPermissions 创建默认权限菜单（与SQL文件保持一致）
func createDefaultPermissions(tx *gorm.DB) error {
	permissions := []Permission{
		// 根菜单
		{ID: 1, Name: "首页", Code: "root", Type: "menu", ParentID: nil, Path: "/", Component: "layouts/default.vue", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 1},

		// 一级菜单
		{ID: 2, Name: "数据面板", Code: "dashboard", Type: "menu", ParentID: uintPtr(1), Path: "dashboard", Component: "views/dashboard/index.vue", Icon: "icon-dashboard", Sort: 0, Status: 1, Hidden: 0, Cache: 1},
		{ID: 3, Name: "任务管理", Code: "job", Type: "menu", ParentID: uintPtr(1), Path: "job", Component: "views/job/index.vue", Icon: "icon-calendar", Sort: 1, Status: 1, Hidden: 0, Cache: 1},
		{ID: 4, Name: "任务列表", Code: "job.list", Type: "menu", ParentID: uintPtr(3), Path: "list", Component: "views/job/list/index.vue", Icon: "icon-unordered-list", Sort: 0, Status: 1, Hidden: 0, Cache: 1},
		{ID: 5, Name: "执行历史", Code: "job.history", Type: "menu", ParentID: uintPtr(3), Path: "history", Component: "views/job/history/index.vue", Icon: "icon-clock-circle", Sort: 1, Status: 1, Hidden: 0, Cache: 1},
		{ID: 6, Name: "终端管理", Code: "terminal", Type: "menu", ParentID: uintPtr(1), Path: "terminal", Component: "views/terminal/index.vue", Icon: "icon-command", Sort: 2, Status: 1, Hidden: 0, Cache: 1},
		{ID: 7, Name: "终端列表", Code: "terminal.list", Type: "menu", ParentID: uintPtr(6), Path: "list", Component: "views/terminal/list/index.vue", Icon: "icon-desktop", Sort: 0, Status: 1, Hidden: 0, Cache: 1},
		{ID: 8, Name: "终端连接", Code: "terminal.connect", Type: "menu", ParentID: uintPtr(6), Path: "connect/:id", Component: "views/terminal/connect/index.vue", Icon: "", Sort: 1, Status: 1, Hidden: 1, Cache: 1},
		{ID: 9, Name: "工具管理", Code: "tools", Type: "menu", ParentID: uintPtr(1), Path: "tools", Component: "views/tools/index.vue", Icon: "icon-common", Sort: 4, Status: 1, Hidden: 0, Cache: 1},
		{ID: 10, Name: "格式化工具", Code: "tools.json-formatter", Type: "menu", ParentID: uintPtr(9), Path: "json-formatter", Component: "views/tools/JsonFormatter.vue", Icon: "icon-code", Sort: 0, Status: 1, Hidden: 0, Cache: 1},
		{ID: 11, Name: "加解密工具", Code: "tools.crypto", Type: "menu", ParentID: uintPtr(9), Path: "crypto", Component: "views/tools/Crypto.vue", Icon: "icon-lock", Sort: 1, Status: 1, Hidden: 0, Cache: 1},
		{ID: 12, Name: "Kafka 管理", Code: "tools.kafka", Type: "menu", ParentID: uintPtr(1), Path: "kafka", Component: "views/kafka/index.vue", Icon: "icon-apps", Sort: 3, Status: 1, Hidden: 0, Cache: 1},
		{ID: 13, Name: "集群管理", Code: "tools.kafka.cluster", Type: "menu", ParentID: uintPtr(12), Path: "cluster", Component: "views/kafka/cluster/index.vue", Icon: "icon-apps", Sort: 0, Status: 1, Hidden: 0, Cache: 1},
		{ID: 14, Name: "主题管理", Code: "tools.kafka.topic", Type: "menu", ParentID: uintPtr(12), Path: "kafka/cluster/:clusterId/topic", Component: "views/kafka/topic/index.vue", Icon: "", Sort: 1, Status: 1, Hidden: 1, Cache: 1},
		{ID: 15, Name: "消息列表", Code: "tools.kafka.message", Type: "menu", ParentID: uintPtr(12), Path: "kafka/clusters/:clusterId/topics/:topicName/messages", Component: "views/kafka/topic/components/MessageList.vue", Icon: "", Sort: 2, Status: 1, Hidden: 1, Cache: 1},
		{ID: 16, Name: "系统管理", Code: "system", Type: "menu", ParentID: uintPtr(1), Path: "system", Component: "views/system/index.vue", Icon: "icon-settings", Sort: 999, Status: 1, Hidden: 0, Cache: 1},
		{ID: 17, Name: "用户管理", Code: "system.users", Type: "menu", ParentID: uintPtr(16), Path: "users", Component: "views/system/users/index.vue", Icon: "icon-user", Sort: 0, Status: 1, Hidden: 0, Cache: 1},
		{ID: 18, Name: "角色管理", Code: "system.roles", Type: "menu", ParentID: uintPtr(16), Path: "roles", Component: "views/system/roles/index.vue", Icon: "icon-user-group", Sort: 1, Status: 1, Hidden: 0, Cache: 1},
		{ID: 19, Name: "权限管理", Code: "system.permissions", Type: "menu", ParentID: uintPtr(16), Path: "permissions", Component: "views/system/permissions/index.vue", Icon: "icon-safe", Sort: 2, Status: 1, Hidden: 0, Cache: 1},
		// {ID: 20, Name: "登录", Code: "login", Type: "menu", ParentID: nil, Path: "/login", Component: "views/login/index.vue", Icon: "", Sort: 0, Status: 1, Hidden: 1, Cache: 0},
		// {ID: 21, Name: "注册", Code: "register", Type: "menu", ParentID: nil, Path: "/register", Component: "views/register/index.vue", Icon: "", Sort: 0, Status: 0, Hidden: 1, Cache: 0},

		// 按钮权限 - 用户管理
		{ID: 22, Name: "用户查询", Code: "system.users.query", Type: "button", ParentID: uintPtr(17), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 23, Name: "用户创建", Code: "system.users.create", Type: "button", ParentID: uintPtr(17), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 24, Name: "用户编辑", Code: "system.users.update", Type: "button", ParentID: uintPtr(17), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 25, Name: "用户删除", Code: "system.users.delete", Type: "button", ParentID: uintPtr(17), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 按钮权限 - 角色管理
		{ID: 26, Name: "角色查询", Code: "system.roles.query", Type: "button", ParentID: uintPtr(18), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 27, Name: "角色创建", Code: "system.roles.create", Type: "button", ParentID: uintPtr(18), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 28, Name: "角色编辑", Code: "system.roles.update", Type: "button", ParentID: uintPtr(18), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 29, Name: "角色删除", Code: "system.roles.delete", Type: "button", ParentID: uintPtr(18), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 30, Name: "角色权限设置", Code: "system.roles.permission", Type: "button", ParentID: uintPtr(18), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 按钮权限 - 权限管理
		{ID: 31, Name: "权限查询", Code: "system.permissions.query", Type: "button", ParentID: uintPtr(19), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 32, Name: "权限创建", Code: "system.permissions.create", Type: "button", ParentID: uintPtr(19), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 33, Name: "权限编辑", Code: "system.permissions.update", Type: "button", ParentID: uintPtr(19), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 34, Name: "权限删除", Code: "system.permissions.delete", Type: "button", ParentID: uintPtr(19), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 按钮权限 - 任务管理
		{ID: 35, Name: "任务查询", Code: "job.list.query", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 36, Name: "任务创建", Code: "job.list.create", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 37, Name: "任务编辑", Code: "job.list.update", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 38, Name: "任务删除", Code: "job.list.delete", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 39, Name: "任务执行", Code: "job.list.execute", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 按钮权限 - 执行历史
		{ID: 40, Name: "历史查询", Code: "job.history.query", Type: "button", ParentID: uintPtr(5), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 41, Name: "历史详情", Code: "job.history.detail", Type: "button", ParentID: uintPtr(5), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 按钮权限 - 终端管理
		{ID: 42, Name: "终端查询", Code: "terminal.list.query", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 43, Name: "终端创建", Code: "terminal.list.create", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 44, Name: "终端编辑", Code: "terminal.list.update", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 45, Name: "终端删除", Code: "terminal.list.delete", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 46, Name: "终端连接", Code: "terminal.list.connect", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 按钮权限 - Kafka集群管理
		{ID: 47, Name: "集群查询", Code: "tools.kafka.cluster.query", Type: "button", ParentID: uintPtr(13), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 48, Name: "集群创建", Code: "tools.kafka.cluster.create", Type: "button", ParentID: uintPtr(13), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 49, Name: "集群编辑", Code: "tools.kafka.cluster.update", Type: "button", ParentID: uintPtr(13), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 50, Name: "集群删除", Code: "tools.kafka.cluster.delete", Type: "button", ParentID: uintPtr(13), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 操作日志管理
		{ID: 51, Name: "操作管理", Code: "system.logs", Type: "menu", ParentID: uintPtr(16), Path: "logs", Component: "views/system/logs/index.vue", Icon: "icon-file", Sort: 2, Status: 1, Hidden: 0, Cache: 1},

		// 终端上传下载权限
		{ID: 56, Name: "终端上传", Code: "terminal.list.upload", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 57, Name: "终端下载", Code: "terminal.list.download", Type: "button", ParentID: uintPtr(7), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// 安全加固新增权限
		{ID: 58, Name: "Shell 任务执行", Code: "job.shell.execute", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 59, Name: "查看任务参数", Code: "job.list.params", Type: "button", ParentID: uintPtr(4), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 60, Name: "历史清理", Code: "job.history.delete", Type: "button", ParentID: uintPtr(5), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 61, Name: "操作日志删除", Code: "system.logs.delete", Type: "button", ParentID: uintPtr(51), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 62, Name: "Kafka 消息查询", Code: "tools.kafka.message.query", Type: "button", ParentID: uintPtr(15), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},

		// Redis 管理
		{ID: 1008, Name: "Redis 管理", Code: "tools.redis", Type: "menu", ParentID: uintPtr(1), Path: "redis", Component: "views/redis/index.vue", Icon: "icon-database", Sort: 4, Status: 1, Hidden: 0, Cache: 0},
		{ID: 1009, Name: "Redis 查询", Code: "tools.redis.query", Type: "button", ParentID: uintPtr(1008), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 1010, Name: "Redis 设置", Code: "tools.redis.set", Type: "button", ParentID: uintPtr(1008), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 1011, Name: "Redis 删除", Code: "tools.redis.del", Type: "button", ParentID: uintPtr(1008), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 1012, Name: "TTL 设置", Code: "tools.redis.ttl", Type: "button", ParentID: uintPtr(1008), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
		{ID: 1013, Name: "连接管理", Code: "tools.redis.conn.manage", Type: "button", ParentID: uintPtr(1008), Path: "", Component: "", Icon: "", Sort: 0, Status: 1, Hidden: 0, Cache: 0},
	}

	for _, permission := range permissions {
		if err := ensurePermission(tx, &permission); err != nil {
			return err
		}
	}

	logger.Info("默认权限菜单创建完成")
	return nil
}

// ensurePermission 幂等创建权限：按主键判断，已存在则跳过，被软删除则恢复。
func ensurePermission(tx *gorm.DB, permission *Permission) error {
	var existing Permission
	err := tx.Unscoped().First(&existing, permission.ID).Error
	if err == nil {
		if existing.DeletedAt.Valid {
			return tx.Unscoped().Model(&existing).Update("deleted_at", nil).Error
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	permission.CreatedAt = time.Now()
	permission.UpdatedAt = time.Now()
	return tx.Create(permission).Error
}

// assignRolePermissions 分配角色权限（与SQL文件保持一致）
func assignRolePermissions(tx *gorm.DB) error {
	// 获取管理员角色
	var adminRole Role
	if err := tx.Where("code = ?", "admin").First(&adminRole).Error; err != nil {
		return err
	}

	// 获取普通用户角色
	var userRole Role
	if err := tx.Where("code = ?", "user").First(&userRole).Error; err != nil {
		return err
	}

	// 为管理员分配所有权限（ID 1-62 及 Redis 相关权限）
	adminPermissionIDs := []uint{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21,
		22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
		41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 56, 57, 58, 59, 60, 61, 62,
		1008, 1009, 1010, 1011, 1012, 1013,
	}

	for _, permissionID := range adminPermissionIDs {
		if err := ensureRolePermission(tx, adminRole.ID, permissionID); err != nil {
			return err
		}
	}

	// 为普通用户分配最小基本权限（根据SQL文件中的最新配置）
	// 注意：不再授予终端上传/下载、Redis/Kafka 读取等敏感权限，
	// 任务参数（可能含凭据）需要独立的 job.list.params 权限。
	userPermissionIDs := []uint{
		2,  // 数据面板
		3,  // 任务管理
		4,  // 任务列表
		9,  // 工具管理
		10, // Json格式化
		11, // 加解密工具
	}

	for _, permissionID := range userPermissionIDs {
		if err := ensureRolePermission(tx, userRole.ID, permissionID); err != nil {
			return err
		}
	}

	logger.Info("角色权限分配完成")
	return nil
}

// ensureRolePermission 幂等创建角色-权限关联：已存在则跳过，被软删除则恢复。
func ensureRolePermission(tx *gorm.DB, roleID, permissionID uint) error {
	var existing RolePermission
	err := tx.Unscoped().Where("role_id = ? AND permission_id = ?", roleID, permissionID).First(&existing).Error
	if err == nil {
		if existing.DeletedAt.Valid {
			return tx.Unscoped().Model(&existing).Update("deleted_at", nil).Error
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return tx.Create(&RolePermission{RoleID: roleID, PermissionID: permissionID}).Error
}

// createDefaultAdmin 创建默认管理员用户（与SQL文件保持一致）
func createDefaultAdmin(tx *gorm.DB) error {
	// 已存在同名账号时不再创建，避免覆盖真实密码
	var existing int64
	if err := tx.Model(&User{}).Where("username = ?", "admin").Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		logger.Info("已存在 admin 账号，跳过初始管理员创建")
		return nil
	}

	// 创建管理员用户（与SQL文件中的数据一致）
	admin := User{
		ID:        1, // 指定ID为1，与SQL文件一致
		Username:  "admin",
		Nickname:  "超级管理员",
		Email:     "admin@example.com", // 与SQL文件一致
		Status:    1,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 从配置中获取默认密码；未配置时生成随机密码并打印一次，
	// 避免仓库/配置中出现固定弱口令。
	defaultPassword := config.GlobalConfig.Init.DefaultPassword
	generated := false
	if defaultPassword == "" {
		buf := make([]byte, 18)
		if _, err := rand.Read(buf); err != nil {
			return fmt.Errorf("生成管理员初始密码失败: %w", err)
		}
		defaultPassword = base64.RawURLEncoding.EncodeToString(buf)
		generated = true
	}
	if err := admin.SetPassword(defaultPassword); err != nil {
		return err
	}

	if err := tx.Create(&admin).Error; err != nil {
		return err
	}

	// 获取管理员角色
	var adminRole Role
	if err := tx.Where("code = ?", "admin").First(&adminRole).Error; err != nil {
		return err
	}

	// 分配管理员角色
	userRole := UserRole{
		UserID:    admin.ID,
		RoleID:    adminRole.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := tx.Create(&userRole).Error; err != nil {
		return err
	}

	if generated {
		// 随机初始口令绝不能进入 stdout / logs/app.log：
		// 写入仅当前用户可读（0600）的文件，由运维在首次登录后删除。
		passwordFile := config.GlobalConfig.Init.EffectivePasswordFile()
		if err := writeInitialPasswordFile(passwordFile, defaultPassword); err != nil {
			return fmt.Errorf("写入初始管理员口令文件失败: %w", err)
		}
		logger.Info("默认管理员已创建 - 用户名: admin，初始密码已写入 %s（权限 0600，请登录后立即修改并删除该文件）", passwordFile)
	} else {
		logger.Info("默认管理员用户创建完成 - 用户名: admin, 密码来自 init.default_password 配置")
	}
	return nil
}

// writeInitialPasswordFile 将初始管理员口令写入仅属主可读的文件（0600）。
func writeInitialPasswordFile(path, password string) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	content := fmt.Sprintf(`# datax-admin 初始管理员口令
# 用户名: admin
# 密码: %s
# 请在首次登录后立即修改密码，并删除本文件。
`, password)
	// O_TRUNC 覆盖旧文件；显式 chmod，避免受 umask 或旧文件权限影响。
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(path, 0600)
}

// clearExistingData 清空现有数据
func clearExistingData() error {
	logger.Info("清空现有数据...")

	// 使用事务确保数据一致性
	return DB.Transaction(func(tx *gorm.DB) error {
		// 按照外键依赖顺序删除数据
		if err := tx.Exec("DELETE FROM user_roles").Error; err != nil {
			return err
		}

		if err := tx.Exec("DELETE FROM role_permissions").Error; err != nil {
			return err
		}

		if err := tx.Exec("DELETE FROM users").Error; err != nil {
			return err
		}

		if err := tx.Exec("DELETE FROM roles").Error; err != nil {
			return err
		}

		if err := tx.Exec("DELETE FROM permissions").Error; err != nil {
			return err
		}

		// 重置自增ID/序列
		dbType := config.GlobalConfig.Database.Type
		if dbType == "" {
			dbType = "mysql"
		}

		if isPostgresDialect(dbType) {
			// PostgreSQL / GaussDB 使用 TRUNCATE 重置序列（更可靠的方法）
			tables := []string{"permissions", "roles", "users", "role_permissions", "user_roles"}
			for _, table := range tables {
				// 使用 TRUNCATE RESTART IDENTITY 重置序列
				truncateSQL := "TRUNCATE TABLE " + table + " RESTART IDENTITY CASCADE"
				if err := tx.Exec(truncateSQL).Error; err != nil {
					logger.Error("重置表 %s 失败: %v", table, err)
					// 如果 TRUNCATE 失败，尝试通过 pg_get_serial_sequence 手动重置序列（兼容自定义 schema）
					var seqName sql.NullString
					if errSeq := tx.Raw("SELECT pg_get_serial_sequence(?, 'id')", table).Scan(&seqName).Error; errSeq != nil || !seqName.Valid || seqName.String == "" {
						logger.Error("查询表 %s 的序列名失败: %v", table, errSeq)
						continue
					}
					if err2 := tx.Exec("SELECT setval(?, 1, false)", seqName.String).Error; err2 != nil {
						logger.Error("手动重置序列 %s 也失败: %v", seqName.String, err2)
					} else {
						logger.Info("手动重置序列成功: %s", seqName.String)
					}
				} else {
					logger.Info("成功重置表和序列: %s", table)
				}
			}
		} else {
			// MySQL 重置自增ID
			tables := []string{"users", "roles", "permissions", "role_permissions", "user_roles"}
			for _, table := range tables {
				alterSQL := "ALTER TABLE " + table + " AUTO_INCREMENT = 1"
				if err := tx.Exec(alterSQL).Error; err != nil {
					logger.Error("重置 %s 自增ID失败: %v", table, err)
				} else {
					logger.Info("成功重置 %s 自增ID", table)
				}
			}
		}

		logger.Info("现有数据清空完成")
		return nil
	})
}

// uintPtr 辅助函数，返回uint指针
func uintPtr(u uint) *uint {
	return &u
}
