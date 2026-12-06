package logger

import (
	"bytes"
	"datax-admin/config"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogger_NilSafeAndRootDirCachedAndCallerLine(t *testing.T) {
	// 未 Init 状态下调用不应 panic
	origInfo := InfoLogger
	InfoLogger = nil
	defer func() { InfoLogger = origInfo }()

	var buf bytes.Buffer
	origStd := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(origStd)

	Info("hello password=supersecret")
	out := buf.String()
	if !strings.Contains(out, "logger_test.go:") {
		t.Errorf("expected caller filename logger_test.go in log output, got: %s", out)
	}
	if strings.Contains(out, "supersecret") {
		t.Errorf("expected password to be redacted, got: %s", out)
	}

	// getRootDir 应多次返回一致结果且命中缓存
	d1 := getRootDir()
	d2 := getRootDir()
	if d1 != d2 {
		t.Fatalf("expected consistent cached rootDir, got %q vs %q", d1, d2)
	}
}

func TestLogger_InitAndClose(t *testing.T) {
	dir := t.TempDir()
	origPath := config.GlobalConfig.Logger.LogPath
	config.GlobalConfig.Logger.LogPath = dir
	defer func() { config.GlobalConfig.Logger.LogPath = origPath }()

	if err := Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	Info("test file log entry")
	if err := Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	// 幂等关闭
	if err := Close(); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "app.log"))
	if err != nil {
		t.Fatalf("read app.log: %v", err)
	}
	if !strings.Contains(string(data), "test file log entry") {
		t.Fatalf("expected log entry in app.log, got: %s", string(data))
	}
}
