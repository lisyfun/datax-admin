package models

import (
	"datax-admin/config"
	"datax-admin/utils/logger"
	"io"
	"log"
	"strings"
	"testing"
)

func TestIsPostgresDialect(t *testing.T) {
	cases := map[string]bool{
		"postgres":   true,
		"postgresql": true,
		"gaussdb":    true,
		"mysql":      false,
		"":           false,
	}
	for dbType, want := range cases {
		if got := isPostgresDialect(dbType); got != want {
			t.Fatalf("isPostgresDialect(%q) = %v, want %v", dbType, got, want)
		}
	}
}

func TestExplicitIDTables(t *testing.T) {
	// 这些表在默认初始化中使用了显式主键，必须纳入序列同步。
	required := []string{"users", "permissions"}
	for _, table := range required {
		found := false
		for _, candidate := range explicitIDTables {
			if candidate == table {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("explicitIDTables 缺少 %q: %v", table, explicitIDTables)
		}
	}
}

func TestBuildSequenceSyncSQL(t *testing.T) {
	got := buildSequenceSyncSQL("users")
	wantParts := []string{
		"setval(",
		"pg_get_serial_sequence('users', 'id')",
		"COALESCE(MAX(id), 1)",
		"FROM users",
	}
	for _, part := range wantParts {
		if !strings.Contains(got, part) {
			t.Fatalf("buildSequenceSyncSQL(users) = %q, 缺少 %q", got, part)
		}
	}
}

// TestSyncExplicitIDSequencesSkipsNonPostgres 验证 MySQL 分支直接跳过：
// 传入 nil DB 也不会访问数据库（否则会 panic）。
func TestSyncExplicitIDSequencesSkipsNonPostgres(t *testing.T) {
	oldType := config.GlobalConfig.Database.Type
	config.GlobalConfig.Database.Type = "mysql"
	defer func() { config.GlobalConfig.Database.Type = oldType }()

	restore := useDiscardLoggers()
	defer restore()

	if err := syncExplicitIDSequences(nil); err != nil {
		t.Fatalf("MySQL 分支应直接跳过，返回 err = %v", err)
	}
}

// useDiscardLoggers 在单测中把日志输出到 io.Discard，避免未初始化日志器导致 panic，
// 同时不污染测试输出。
func useDiscardLoggers() func() {
	oldInfo, oldWarn, oldError, oldDebug := logger.InfoLogger, logger.WarnLogger, logger.ErrorLogger, logger.DebugLogger
	discard := log.New(io.Discard, "", 0)
	logger.InfoLogger, logger.WarnLogger, logger.ErrorLogger, logger.DebugLogger = discard, discard, discard, discard
	return func() {
		logger.InfoLogger, logger.WarnLogger, logger.ErrorLogger, logger.DebugLogger = oldInfo, oldWarn, oldError, oldDebug
	}
}
