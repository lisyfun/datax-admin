package services

import (
	"database/sql/driver"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/types"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestShellPolicyService_NilDBFallbackInheritsConfig(t *testing.T) {
	origDB := models.DB
	origCfg := config.GlobalConfig.Job.Shell
	defer func() {
		models.DB = origDB
		config.GlobalConfig.Job.Shell = origCfg
	}()

	models.DB = nil
	config.GlobalConfig.Job.Shell.Enabled = true
	config.GlobalConfig.Job.Shell.AllowedCommands = []string{"echo", "date"}

	svc := NewShellPolicyService()
	dto, err := svc.GetPolicy()
	if err != nil {
		t.Fatalf("GetPolicy with nil DB failed: %v", err)
	}
	if !dto.Enabled {
		t.Fatalf("expected nil-DB fallback to inherit Enabled=true from config")
	}
	if len(dto.AllowedCommands) != 2 || dto.AllowedCommands[0] != "echo" {
		t.Fatalf("expected inherited AllowedCommands, got %v", dto.AllowedCommands)
	}

	// ValidateScript against active fallback policy
	res, err := svc.ValidateScript(&types.ValidateShellScriptRequest{
		Interpreter: "bash",
		Command:     "echo ok",
	})
	if err != nil || !res.Allowed {
		t.Fatalf("expected whitelisted command allowed, got res=%+v err=%v", res, err)
	}

	res, err = svc.ValidateScript(&types.ValidateShellScriptRequest{
		Interpreter: "bash",
		Command:     "ls -la",
	})
	if err != nil || res.Allowed {
		t.Fatalf("expected non-whitelisted command blocked, got res=%+v err=%v", res, err)
	}
}

func TestShellPolicyService_DBCacheAndUpdate(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()

	var selectCount atomic.Int32
	now := time.Now()

	models.DB = openRBACStubDB(t, "shell_policy_cache", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		if strings.Contains(query, "shell_security_policies") {
			selectCount.Add(1)
			return &rbacStubRows{
				cols: []string{
					"id", "enabled", "allowed_interpreters", "allowed_commands",
					"blocked_commands", "allowed_work_dirs", "block_command_subst",
					"block_pipe", "block_redirect", "max_script_length",
					"updated_by", "updated_by_name", "created_at", "updated_at",
				},
				data: [][]driver.Value{{
					int64(1), true, `["bash","sh"]`, `["echo","date"]`,
					`["rm"]`, `[]`, true,
					false, false, int64(8192),
					int64(1), "admin", now, now,
				}},
			}, nil
		}
		return &rbacStubRows{cols: []string{"id"}}, nil
	})

	svc := NewShellPolicyService()

	// Concurrent reads should share cached DB row without races
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dto, err := svc.GetPolicy()
			if err != nil {
				t.Errorf("GetPolicy failed: %v", err)
				return
			}
			if !dto.Enabled || dto.MaxScriptLength != 8192 {
				t.Errorf("unexpected dto: %+v", dto)
			}
		}()
	}
	wg.Wait()

	if got := selectCount.Load(); got != 1 {
		t.Fatalf("expected exactly 1 DB SELECT with caching, got %d", got)
	}

	// UpdatePolicy validates invalid interpreter and invalid workdir
	if _, err := svc.UpdatePolicy(1, "admin", &types.UpdateShellPolicyRequest{
		Enabled:             true,
		AllowedInterpreters: []string{"perl"},
	}); err == nil {
		t.Fatalf("expected invalid interpreter error")
	}
	if _, err := svc.UpdatePolicy(1, "admin", &types.UpdateShellPolicyRequest{
		Enabled:             true,
		AllowedInterpreters: []string{"bash"},
		AllowedWorkDirs:     []string{"relative/path"},
	}); err == nil {
		t.Fatalf("expected non-absolute workdir error")
	}
	if _, err := svc.UpdatePolicy(1, "admin", &types.UpdateShellPolicyRequest{
		Enabled:             true,
		AllowedInterpreters: []string{},
	}); err == nil {
		t.Fatalf("expected error when enabled with zero allowed interpreters")
	}

	// Valid UpdatePolicy refreshes cache cleanly
	updated, err := svc.UpdatePolicy(1, "admin", &types.UpdateShellPolicyRequest{
		Enabled:             true,
		AllowedInterpreters: []string{"bash"},
		AllowedCommands:     []string{"echo"},
		BlockedCommands:     []string{"rm"},
		BlockCommandSubst:   true,
		MaxScriptLength:     4096,
	})
	if err != nil {
		t.Fatalf("UpdatePolicy failed: %v", err)
	}
	if !updated.Enabled {
		t.Fatalf("expected updated policy enabled=true")
	}
}

func TestShellPolicyService_ValidateScriptDryRunOverride(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()
	models.DB = nil

	svc := NewShellPolicyService()

	// Even when active policy is disabled, dry-run preview with override policy evaluates the submitted draft
	res, err := svc.ValidateScript(&types.ValidateShellScriptRequest{
		Interpreter: "bash",
		Command:     "echo hello | grep hello",
		Policy: &types.UpdateShellPolicyRequest{
			Enabled:             true,
			AllowedInterpreters: []string{"bash"},
			AllowedCommands:     []string{"echo", "grep"},
			BlockedCommands:     []string{"rm"},
			BlockCommandSubst:   true,
			BlockPipe:           true,
			MaxScriptLength:     4096,
		},
	})
	if err != nil {
		t.Fatalf("ValidateScript dry-run failed: %v", err)
	}
	if res.Allowed || !strings.Contains(res.Reason, "管道") {
		t.Fatalf("expected dry-run pipe rejection, got %+v", res)
	}
	if len(res.ExtractedCommands) != 2 {
		t.Fatalf("expected 2 extracted commands, got %v", res.ExtractedCommands)
	}
}
