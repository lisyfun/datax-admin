package services

import (
	"context"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/utils/shellpolicy"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func enableShellPolicyForTest(t *testing.T, allowCmdSubst, allowPython3 bool) {
	t.Helper()
	p := shellpolicy.DefaultPolicy()
	p.Enabled = true
	p.BlockCommandSubst = !allowCmdSubst
	if allowPython3 {
		p.AllowedInterpreters = []string{"bash", "sh", "python3"}
	}
	GetShellPolicyService().setTestOverride(&p)
	t.Cleanup(func() {
		GetShellPolicyService().setTestOverride(nil)
	})
}

func TestExecuteShellJob_NoProfileOrRcPollution(t *testing.T) {
	enableShellPolicyForTest(t, false, false)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available on PATH")
	}

	workDir := t.TempDir()
	fakeHome := t.TempDir()

	// 模拟用户宿主目录中带有交互式/zsh 语法错误的 rc 文件
	noisyRC := "compdef _foo foo\n"
	for _, name := range []string{".bashrc", ".bash_profile", ".profile"} {
		if err := os.WriteFile(filepath.Join(fakeHome, name), []byte(noisyRC), 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	noisyEnvScript := filepath.Join(fakeHome, "noisy_bash_env.sh")
	if err := os.WriteFile(noisyEnvScript, []byte("compdef _bar bar\n"), 0600); err != nil {
		t.Fatalf("write noisy_bash_env.sh: %v", err)
	}

	t.Chdir(workDir)
	t.Setenv("HOME", fakeHome)
	t.Setenv("BASH_ENV", noisyEnvScript)

	svc := &JobService{}
	job := &models.Job{
		ID:      1,
		Name:    "shell-brace-test",
		Type:    models.JobTypeShell,
		Timeout: 10,
	}
	history := &models.JobHistory{
		JobID:     job.ID,
		StartTime: time.Now(),
	}
	params := map[string]any{
		"command": `for i in {1..3}; do echo "第 $i 步执行中..."; done; echo "任务完成！"`,
		"environment": map[string]string{
			"CUSTOM_FLAG": "ok",
		},
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 1 {
		t.Fatalf("expected history.Status == 1, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}

	for _, want := range []string{
		"第 1 步执行中...",
		"第 2 步执行中...",
		"第 3 步执行中...",
		"任务完成！",
		"命令执行成功 (退出码: 0)",
	} {
		if !strings.Contains(history.Output, want) {
			t.Errorf("expected stdout to contain %q, got:\n%s", want, history.Output)
		}
	}

	if strings.TrimSpace(history.Error) != "" {
		t.Errorf("expected empty stderr/error output, got:\n%s", history.Error)
	}
}

func TestExecuteShellJob_DefenseInDepthBlocksHighRisk(t *testing.T) {
	enableShellPolicyForTest(t, false, false)
	t.Chdir(t.TempDir())

	svc := &JobService{}
	job := &models.Job{ID: 2, Name: "blocked-job", Type: models.JobTypeShell, Timeout: 5}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command": "rm -rf /",
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 0 {
		t.Fatalf("expected blocked command to fail with status 0, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Error, "高危命令已被安全策略拦截") {
		t.Errorf("expected security rejection in error log, got:\n%s", history.Error)
	}
}

func TestExecuteShellJob_SafeEnvAllowlistAndSecretMasking(t *testing.T) {
	enableShellPolicyForTest(t, false, false)
	t.Chdir(t.TempDir())
	t.Setenv("DB_PASSWORD", "host_db_secret_999")
	t.Setenv("AUTH_SECRET", "host_auth_secret_888")

	svc := &JobService{}
	job := &models.Job{ID: 3, Name: "env-isolation", Type: models.JobTypeShell, Timeout: 10}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command":     `echo "DB=${DB_PASSWORD:-unset}"; echo "AUTH=${AUTH_SECRET:-unset}"; echo "TOK=$API_TOKEN"; echo "PLAIN=$PLAIN_VAR"`,
		"interpreter": "bash",
		"environment": map[string]string{
			"API_TOKEN": "tok_live_987654321",
			"PLAIN_VAR": "visible_value",
		},
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 1 {
		t.Fatalf("expected status 1, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Output, "DB=unset") || !strings.Contains(history.Output, "AUTH=unset") {
		t.Errorf("expected host secrets to be excluded by allowlist, got:\n%s", history.Output)
	}
	if strings.Contains(history.Output, "tok_live_987654321") {
		t.Errorf("expected sensitive env value to be masked in output, got:\n%s", history.Output)
	}
	if !strings.Contains(history.Output, "TOK=***") {
		t.Errorf("expected masked placeholder TOK=*** in output, got:\n%s", history.Output)
	}
	if !strings.Contains(history.Output, "PLAIN=visible_value") {
		t.Errorf("expected non-sensitive env var to remain visible, got:\n%s", history.Output)
	}
}

func TestExecuteShellJob_StrictModeAndExitCode(t *testing.T) {
	enableShellPolicyForTest(t, false, false)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available on PATH")
	}

	t.Chdir(t.TempDir())

	svc := &JobService{}
	job := &models.Job{ID: 4, Name: "strict-mode", Type: models.JobTypeShell, Timeout: 10}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command":     "echo before-fail\nfalse\nprintf '%s%s\\n' AFTER _FAIL_MARKER",
		"interpreter": "bash",
		"strict_mode": true,
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 0 {
		t.Fatalf("expected status 0 on strict mode failure, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if strings.Contains(history.Output, "AFTER_FAIL_MARKER") {
		t.Errorf("strict mode should stop execution before AFTER_FAIL_MARKER, got:\n%s", history.Output)
	}
	if !strings.Contains(history.Error, "退出码: 1") {
		t.Errorf("expected numeric exit code in error log, got:\n%s", history.Error)
	}
}

func TestExecuteShellJob_Python3Interpreter(t *testing.T) {
	enableShellPolicyForTest(t, false, true)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available on PATH")
	}

	t.Chdir(t.TempDir())

	svc := &JobService{}
	job := &models.Job{ID: 5, Name: "python-job", Type: models.JobTypeShell, Timeout: 10}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command":     "print('py-sum:', sum(range(1, 5)))",
		"interpreter": "python3",
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 1 {
		t.Fatalf("expected python3 job status 1, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Output, "py-sum: 10") {
		t.Errorf("expected python output 'py-sum: 10', got:\n%s", history.Output)
	}
}

func TestExecuteShellJob_CancelExecutionKillsProcessGroup(t *testing.T) {
	enableShellPolicyForTest(t, false, false)
	t.Chdir(t.TempDir())

	svc := &JobService{}
	job := &models.Job{ID: 6, Name: "cancel-job", Type: models.JobTypeShell, Timeout: 30}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command":     "echo started; sleep 20; printf '%s%s\\n' FINISHED _MARKER",
		"interpreter": "sh",
	}

	ctx, cancel := context.WithCancel(context.Background())
	const fakeHistoryID uint = 999
	svc.registerExecution(fakeHistoryID, cancel)
	defer svc.unregisterExecution(fakeHistoryID)

	start := time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		svc.executeShellJob(ctx, job, params, history)
	}()

	time.Sleep(250 * time.Millisecond)
	if err := svc.CancelExecution(fakeHistoryID); err != nil {
		t.Fatalf("CancelExecution failed: %v", err)
	}

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("executeShellJob did not terminate promptly after CancelExecution")
	}

	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("expected prompt cancellation, took %v", elapsed)
	}
	if history.Status != 0 {
		t.Fatalf("expected status 0 after cancellation, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if strings.Contains(history.Output, "FINISHED_MARKER") {
		t.Errorf("expected cancelled job not to print 'FINISHED_MARKER', got:\n%s", history.Output)
	}
	if !strings.Contains(history.Error, "任务已被手动停止") {
		t.Errorf("expected manual stop notice in error log, got:\n%s", history.Error)
	}
}

func TestExecuteShellJob_LogTruncationCap(t *testing.T) {
	enableShellPolicyForTest(t, true, false)
	t.Chdir(t.TempDir())

	origMax := shellMaxLogBytes
	shellMaxLogBytes = 256
	defer func() { shellMaxLogBytes = origMax }()

	svc := &JobService{}
	job := &models.Job{ID: 7, Name: "truncate-job", Type: models.JobTypeShell, Timeout: 10}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command":     "for i in $(seq 1 80); do echo '0123456789abcdef0123456789abcdef'; done",
		"interpreter": "sh",
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 1 {
		t.Fatalf("expected status 1 even when log is truncated, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Output, "[日志已截断：输出超过 10MB 上限]") {
		t.Errorf("expected truncation notice in output, got:\n%s", history.Output)
	}
}

func TestExecuteDataXJob_ConcurrentStreamsAndLongLine(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)

	// 构造一个模拟 DataX 的可执行脚本：同时高频写 stdout/stderr，包含 >64KB 的单行和尾部成功标志
	fakeBin := filepath.Join(workDir, "fake-datax.sh")
	script := `#!/bin/sh
# 并发输出 stdout 与 stderr，包含超过 64KB 的长行，验证无数据竞争且不会被 bufio.Scanner 截断
python3 - <<'PY'
import sys
sys.stdout.write("A" * 70000 + "\n")
sys.stdout.flush()
for i in range(20):
    sys.stdout.write(f"stdout-line-{i}\n")
    sys.stderr.write(f"stderr-info-{i}\n")
sys.stdout.write("数据同步完成\n")
sys.stdout.flush()
sys.stderr.flush()
PY
`
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available on PATH")
	}
	if err := os.WriteFile(fakeBin, []byte(script), 0700); err != nil {
		t.Fatalf("write fake datax bin: %v", err)
	}

	origBin := config.GlobalConfig.DataX.Bin
	origHome := config.GlobalConfig.DataX.Home
	config.GlobalConfig.DataX.Bin = fakeBin
	config.GlobalConfig.DataX.Home = workDir
	defer func() {
		config.GlobalConfig.DataX.Bin = origBin
		config.GlobalConfig.DataX.Home = origHome
	}()

	svc := &JobService{}
	job := &models.Job{ID: 101, Name: "datax-race-test", Type: models.JobTypeDataX, Timeout: 15}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"job_config": `{"job":{"content":[]}}`,
	}

	svc.executeDataXJob(context.Background(), job, params, history)

	if history.Status != 1 {
		t.Fatalf("expected status 1, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Output, "数据同步完成") {
		t.Errorf("expected trailing success marker to be captured")
	}
	if !strings.Contains(history.Output, "stdout-line-19") {
		t.Errorf("expected stdout lines after >64KB line to be captured")
	}
	if !strings.Contains(history.Error, "stderr-info-19") {
		t.Errorf("expected stderr lines to be captured, got:\n%s", history.Error)
	}
}

func TestExecuteDataXJob_CancelKillsProcessGroup(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)

	fakeBin := filepath.Join(workDir, "slow-datax.sh")
	script := "#!/bin/sh\necho started\nsleep 20 &\nwait\n"
	if err := os.WriteFile(fakeBin, []byte(script), 0700); err != nil {
		t.Fatalf("write slow datax bin: %v", err)
	}

	origBin := config.GlobalConfig.DataX.Bin
	origHome := config.GlobalConfig.DataX.Home
	config.GlobalConfig.DataX.Bin = fakeBin
	config.GlobalConfig.DataX.Home = workDir
	defer func() {
		config.GlobalConfig.DataX.Bin = origBin
		config.GlobalConfig.DataX.Home = origHome
	}()

	svc := &JobService{}
	job := &models.Job{ID: 102, Name: "datax-cancel-test", Type: models.JobTypeDataX, Timeout: 30}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"job_config": `{"job":{"content":[]}}`,
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		svc.executeDataXJob(ctx, job, params, history)
	}()

	time.Sleep(250 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("executeDataXJob did not terminate promptly after cancel")
	}

	if history.Status != 0 {
		t.Fatalf("expected status 0 after cancel, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Error, "DataX任务已被手动停止") {
		t.Errorf("expected cancel message in error log, got:\n%s", history.Error)
	}
}

func TestExecuteHTTPJob_PersistsParamParseError(t *testing.T) {
	t.Chdir(t.TempDir())

	svc := &JobService{}
	job := &models.Job{ID: 103, Name: "http-bad-params", Type: models.JobTypeHTTP, Timeout: 5}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}

	// url 字段类型不匹配触发 mapToStruct 解析失败
	svc.executeHTTPJob(context.Background(), job, map[string]any{"url": 12345}, history)

	if history.Status != 0 {
		t.Fatalf("expected status 0, got %d", history.Status)
	}
	if history.LogPath == "" {
		t.Fatalf("expected error log to be persisted to file")
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Error, "解析HTTP参数失败") {
		t.Errorf("expected persisted parse error, got: %q", history.Error)
	}
}

func TestExecuteShellJob_ASTPolicyBlocksBypassAtExecution(t *testing.T) {
	enableShellPolicyForTest(t, false, false)
	t.Chdir(t.TempDir())

	svc := &JobService{}
	job := &models.Job{ID: 104, Name: "ast-bypass", Type: models.JobTypeShell, Timeout: 5}
	history := &models.JobHistory{JobID: job.ID, StartTime: time.Now()}
	params := map[string]any{
		"command":     `CMD=echo; $CMD bypass`,
		"interpreter": "bash",
	}

	svc.executeShellJob(context.Background(), job, params, history)

	if history.Status != 0 {
		t.Fatalf("expected AST bypass command to fail with status 0, got %d", history.Status)
	}
	if err := history.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.Contains(history.Error, "动态变量") {
		t.Errorf("expected AST dynamic command rejection in error log, got:\n%s", history.Error)
	}
}
