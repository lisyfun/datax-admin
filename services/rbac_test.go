package services

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"datax-admin/models"
	"datax-admin/types"
	"io"
	"strings"
	"sync"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type rbacStubHandler func(query string, args []driver.NamedValue) (driver.Rows, error)

var (
	rbacStubMu       sync.Mutex
	rbacStubHandlers = map[string]rbacStubHandler{}
	rbacStubOnce     sync.Once
)

type rbacStubDriver struct{}

func (d *rbacStubDriver) Open(dsn string) (driver.Conn, error) {
	return &rbacStubConn{dsn: dsn}, nil
}

type rbacStubConn struct{ dsn string }

func (c *rbacStubConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (c *rbacStubConn) Close() error                        { return nil }
func (c *rbacStubConn) Begin() (driver.Tx, error)           { return &rbacStubTx{}, nil }

func (c *rbacStubConn) ExecContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}

func (c *rbacStubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rbacStubMu.Lock()
	h := rbacStubHandlers[c.dsn]
	rbacStubMu.Unlock()
	if h == nil {
		return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
	}
	return h(query, args)
}

type rbacStubTx struct{}

func (t *rbacStubTx) Commit() error   { return nil }
func (t *rbacStubTx) Rollback() error { return nil }

type rbacStubRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *rbacStubRows) Columns() []string { return r.cols }
func (r *rbacStubRows) Close() error      { return nil }
func (r *rbacStubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func openRBACStubDB(t *testing.T, name string, h rbacStubHandler) *gorm.DB {
	t.Helper()
	rbacStubOnce.Do(func() {
		sql.Register("rbac_stub_driver", &rbacStubDriver{})
	})
	rbacStubMu.Lock()
	rbacStubHandlers[name] = h
	rbacStubMu.Unlock()
	t.Cleanup(func() {
		rbacStubMu.Lock()
		delete(rbacStubHandlers, name)
		rbacStubMu.Unlock()
	})
	sqlDB, err := sql.Open("rbac_stub_driver", name)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	gdb, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open failed: %v", err)
	}
	return gdb
}

func TestRBACCreateUserPreventsPrivilegeEscalation(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()

	t.Run("non-admin cannot mint admin user", func(t *testing.T) {
		models.DB = openRBACStubDB(t, "create_admin_deny", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.Contains(query, "count(*)") && strings.Contains(query, "`users`"):
				return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
			case strings.Contains(query, "FROM `roles`"):
				return &rbacStubRows{
					cols: []string{"id", "name", "code", "status"},
					data: [][]driver.Value{{int64(1), "管理员", "admin", int64(1)}},
				}, nil
			default:
				return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
			}
		})

		svc := &UserService{}
		err := svc.CreateUser(2, false, &types.CreateUserRequest{
			Username: "evil_admin",
			Password: "Password123!",
			RoleIDs:  []uint{1},
		})
		if err == nil || err.Error() != "仅管理员可以分配管理员角色" {
			t.Fatalf("expected admin role assignment denial, got: %v", err)
		}
	})

	t.Run("non-admin cannot assign role exceeding own permissions", func(t *testing.T) {
		models.DB = openRBACStubDB(t, "create_perm_ceiling", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.Contains(query, "count(*)") && strings.Contains(query, "`users`"):
				return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
			case strings.Contains(query, "FROM `roles`"):
				return &rbacStubRows{
					cols: []string{"id", "name", "code", "status"},
					data: [][]driver.Value{{int64(5), "高级运维", "senior_ops", int64(1)}},
				}, nil
			case strings.Contains(query, "FROM `permissions`"):
				// Operator owns permission 10 only
				return &rbacStubRows{cols: []string{"id"}, data: [][]driver.Value{{int64(10)}}}, nil
			case strings.Contains(query, "FROM `role_permissions`"):
				// Target role holds permissions 10 and 99
				return &rbacStubRows{cols: []string{"permission_id"}, data: [][]driver.Value{{int64(10)}, {int64(99)}}}, nil
			default:
				return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
			}
		})

		svc := &UserService{}
		err := svc.CreateUser(2, false, &types.CreateUserRequest{
			Username: "escalated_user",
			Password: "Password123!",
			RoleIDs:  []uint{5},
		})
		if err == nil || err.Error() != "无权分配超出自身权限范围的角色" {
			t.Fatalf("expected permission ceiling denial, got: %v", err)
		}
	})
}

func TestRBACNonAdminCannotMutateAdminUser(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()

	models.DB = openRBACStubDB(t, "protect_admin", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		switch {
		case strings.Contains(query, "FROM `users`") && !strings.Contains(query, "count"):
			return &rbacStubRows{
				cols: []string{"id", "username", "status"},
				data: [][]driver.Value{{int64(1), "admin", int64(1)}},
			}, nil
		case strings.Contains(query, "FROM `user_roles`") && strings.Contains(query, "roles.code = ?"):
			// Target user 1 IS admin
			return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		default:
			return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
		}
	})

	userSvc := &UserService{}
	roleSvc := &RoleService{}

	nick := "hacked"
	if err := userSvc.UpdateUser(2, false, 1, &types.UpdateUserRequest{Nickname: &nick}); err == nil || err.Error() != "仅管理员可以修改管理员账号" {
		t.Fatalf("UpdateUser should block non-admin mutating admin, got: %v", err)
	}
	zero := 0
	if err := userSvc.UpdateUserStatus(2, false, 1, &types.UpdateUserStatusRequest{Status: &zero}); err == nil || err.Error() != "仅管理员可以修改管理员账号" {
		t.Fatalf("UpdateUserStatus should block non-admin mutating admin, got: %v", err)
	}
	if err := userSvc.ResetPassword(2, false, 1, &types.ResetPasswordRequest{Password: "NewPass123!"}); err == nil || err.Error() != "仅管理员可以重置管理员密码" {
		t.Fatalf("ResetPassword should block non-admin resetting admin password, got: %v", err)
	}
	if err := userSvc.DeleteUser(2, false, 1); err == nil || err.Error() != "仅管理员可以删除管理员账号" {
		t.Fatalf("DeleteUser should block non-admin deleting admin, got: %v", err)
	}
	if err := roleSvc.UpdateUserRoles(2, false, 1, &types.UpdateUserRolesRequest{RoleIDs: []uint{}}); err == nil || err.Error() != "仅管理员可以修改管理员账号的角色" {
		t.Fatalf("UpdateUserRoles should block non-admin modifying admin roles, got: %v", err)
	}
}

func TestRBACUpdateUserRolesBlocksStrippingLastEnabledAdmin(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()

	models.DB = openRBACStubDB(t, "last_admin_role", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		switch {
		case strings.Contains(query, "FROM `users`") && !strings.Contains(strings.ToLower(query), "count"):
			return &rbacStubRows{
				cols: []string{"id", "username", "status"},
				data: [][]driver.Value{{int64(1), "admin", int64(1)}},
			}, nil
		case strings.Contains(query, "FROM `user_roles`") && strings.Contains(query, "roles.code = ?"):
			// Target user 1 IS admin
			return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		case strings.Contains(query, "FROM `roles`"):
			// Replacing with non-admin role 2
			return &rbacStubRows{
				cols: []string{"id", "name", "code", "status"},
				data: [][]driver.Value{{int64(2), "普通用户", "user", int64(1)}},
			}, nil
		case strings.Contains(query, "FROM `users`") && strings.Contains(strings.ToLower(query), "count"):
			// Only 1 enabled admin in system
			return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		default:
			return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		}
	})

	roleSvc := &RoleService{}
	err := roleSvc.UpdateUserRoles(99, true, 1, &types.UpdateUserRolesRequest{RoleIDs: []uint{2}})
	if err == nil || err.Error() != "系统至少需要保留一个启用的管理员" {
		t.Fatalf("expected last enabled admin protection error, got: %v", err)
	}
}

func TestPermissionServiceQueriesFilterSoftDeletedAndDisabledRoles(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()

	var captured []string
	models.DB = openRBACStubDB(t, "perm_sql_filters", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		captured = append(captured, query)
		if strings.Contains(query, "FROM `user_roles`") {
			// non-admin
			return &rbacStubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
		}
		return &rbacStubRows{cols: []string{"id", "name", "code", "type"}}, nil
	})

	permSvc := &PermissionService{}
	if _, err := permSvc.GetUserPermissions(2); err != nil {
		t.Fatalf("GetUserPermissions failed: %v", err)
	}
	if _, err := permSvc.GetUserMenus(2); err != nil {
		t.Fatalf("GetUserMenus failed: %v", err)
	}

	requiredClauses := []string{
		"role_permissions.deleted_at IS NULL",
		"user_roles.deleted_at IS NULL",
		"roles.deleted_at IS NULL",
		"roles.status = 1",
	}
	permQueries := 0
	for _, q := range captured {
		if strings.Contains(q, "FROM `permissions`") {
			permQueries++
			for _, clause := range requiredClauses {
				if !strings.Contains(q, clause) {
					t.Fatalf("permission query missing %q:\n%s", clause, q)
				}
			}
		}
	}
	if permQueries != 2 {
		t.Fatalf("expected 2 permission queries (GetUserPermissions + GetUserMenus), saw %d", permQueries)
	}
}
