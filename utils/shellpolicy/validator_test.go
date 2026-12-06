package shellpolicy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func enabledBasePolicy() Policy {
	p := DefaultPolicy()
	p.Enabled = true
	return p
}

func TestValidate_DisabledAndLengthLimits(t *testing.T) {
	p := DefaultPolicy()
	res := Validate(p, "bash", "echo hi", "")
	if res.Allowed || !strings.Contains(res.Reason, "未启用") {
		t.Fatalf("expected disabled policy to reject, got %+v", res)
	}

	p.Enabled = true
	p.MaxScriptLength = 10
	res = Validate(p, "bash", "echo 1234567890", "")
	if res.Allowed || !strings.Contains(res.Reason, "超过策略上限") {
		t.Fatalf("expected max length rejection, got %+v", res)
	}

	p.MaxScriptLength = 1024
	res = Validate(p, "bash", "   \n  ", "")
	if res.Allowed {
		t.Fatalf("expected empty script rejection, got %+v", res)
	}
}

func TestValidate_BypassVectorsBlocked(t *testing.T) {
	p := enabledBasePolicy()

	cases := []struct {
		name   string
		script string
	}{
		{name: "variable command name", script: `CMD=rm; $CMD -rf /tmp/foo`},
		{name: "braced variable command name", script: `a=r; b=m; ${a}${b} -rf /tmp/foo`},
		{name: "command subst as command name", script: `$(echo rm) -rf /tmp/foo`},
		{name: "command subst inside args", script: `echo $(id)`},
		{name: "backtick command subst", script: "echo `whoami`"},
		{name: "process substitution", script: `cat <(echo hi)`},
		{name: "absolute path blocked command", script: `/bin/rm -rf /tmp/x`},
		{name: "usr bin blocked command", script: `/usr/bin/sudo ls`},
		{name: "single-quoted obfuscated command", script: `'r''m' -rf /tmp/x`},
		{name: "backslash obfuscated command", script: `\rm -rf /tmp/x`},
		{name: "ansi-c hex obfuscated command", script: `$'\x72\x6d' -rf /tmp/x`},
		{name: "eval blocked", script: `eval "echo hi"`},
		{name: "exec blocked", script: `exec /bin/sh`},
		{name: "source blocked", script: `source /tmp/evil.sh`},
		{name: "dot source blocked", script: `. /tmp/evil.sh`},
		{name: "env wrapper blocked command", script: `env FOO=1 rm -rf /tmp/x`},
		{name: "command wrapper blocked command", script: `command -p rm -rf /tmp/x`},
		{name: "env wrapper dynamic command", script: `env $CMD`},
		{name: "glob bracket command bypass", script: `/bin/[r]m -rf /tmp/x`},
		{name: "glob question command bypass", script: `/bin/r? -rf /tmp/x`},
		{name: "glob star command bypass", script: `/bin/r* -rf /tmp/x`},
		{name: "env glob command bypass", script: `env /bin/[r]m -rf /tmp/x`},
		{name: "env -S split string bypass", script: `env -S "rm -rf /tmp/x"`},
		{name: "env --split-string bypass", script: `env --split-string="rm -rf /tmp/x"`},
		{name: "env combined -iS bypass", script: `env -iS "rm -rf /tmp/x"`},
		{name: "env attached -Srm bypass", script: `env -Srm`},
		{name: "chained wrappers env command rm", script: `env command rm -rf /tmp/x`},
		{name: "chained wrappers nohup env command rm", script: `nohup env FOO=1 command -p rm -rf /tmp/x`},
		{name: "nested bash -c blocked command", script: `bash -c 'rm -rf /tmp/x'`},
		{name: "nested sh -ec blocked command", script: `sh -ec 'rm -rf /tmp/x'`},
		{name: "chained env bash -c blocked command", script: `env FOO=1 bash -c 'rm -rf /tmp/x'`},
		{name: "nested bash -c dynamic script", script: `bash -c "$EVIL"`},
		{name: "nested bash -c excessive depth", script: `bash -c "bash -c \"bash -c 'bash -c \\\"bash -c echo\\\"'\""`},
		{name: "sensitive redirect config.yaml", script: `echo bad > ./config.yaml`},
		{name: "sensitive redirect encryption.key", script: `cat < data/encryption.key`},
		{name: "sensitive redirect /etc/passwd", script: `cat < /etc/passwd`},
		{name: "syntax error rejected", script: `if true; then echo broken`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := Validate(p, "bash", tc.script, "")
			if res.Allowed {
				t.Fatalf("expected bypass vector %q to be rejected, got allowed (%+v)", tc.script, res)
			}
		})
	}
}

func TestValidate_CommandSubstAllowedStillWalksInnerAST(t *testing.T) {
	p := enabledBasePolicy()
	p.BlockCommandSubst = false

	// Safe command inside $() passes
	res := Validate(p, "bash", `echo "now=$(date +%s)"`, "")
	if !res.Allowed {
		t.Fatalf("expected safe $() allowed when BlockCommandSubst=false, got %+v", res)
	}
	if len(res.ExtractedCommands) < 2 {
		t.Fatalf("expected both echo and date extracted, got %v", res.ExtractedCommands)
	}

	// Blocked command inside $() is still caught!
	res = Validate(p, "bash", `echo "$(rm -rf /tmp/foo)"`, "")
	if res.Allowed || !strings.Contains(res.Reason, "黑名单") {
		t.Fatalf("expected blocked command inside $() to be rejected, got %+v", res)
	}
}

func TestValidate_PipeAndRedirectToggles(t *testing.T) {
	p := enabledBasePolicy()
	p.BlockPipe = false
	p.BlockRedirect = false

	if res := Validate(p, "bash", `echo hello | grep hello > /tmp/out.txt`, ""); !res.Allowed {
		t.Fatalf("expected pipe & safe redirect allowed when toggles off, got %+v", res)
	}

	p.BlockPipe = true
	if res := Validate(p, "bash", `echo hello | grep hello`, ""); res.Allowed || !strings.Contains(res.Reason, "管道") {
		t.Fatalf("expected pipe rejected when BlockPipe=true, got %+v", res)
	}

	p.BlockPipe = false
	p.BlockRedirect = true
	if res := Validate(p, "bash", `echo hello > /tmp/out.txt`, ""); res.Allowed || !strings.Contains(res.Reason, "重定向") {
		t.Fatalf("expected redirect rejected when BlockRedirect=true, got %+v", res)
	}
}

func TestValidate_WhitelistBlacklistPrecedence(t *testing.T) {
	p := enabledBasePolicy()
	p.AllowedCommands = []string{"echo", "date", "rm"} // rm in both allow and block
	p.BlockedCommands = []string{"rm"}

	// Blocked takes precedence over Allowed
	res := Validate(p, "bash", `rm /tmp/a`, "")
	if res.Allowed || !strings.Contains(res.Reason, "黑名单") {
		t.Fatalf("expected blacklist to take precedence over whitelist, got %+v", res)
	}

	// Command not in whitelist is rejected
	res = Validate(p, "bash", `ls -la`, "")
	if res.Allowed || !strings.Contains(res.Reason, "白名单") {
		t.Fatalf("expected non-whitelisted command to be rejected, got %+v", res)
	}

	// Whitelisted commands & bash brace expansion & multiline & local func succeed
	script := `
step() {
  echo "step $1"
}
for i in {1..3}; do
  step "$i"
done
/bin/date +%Y-%m-%d
`
	res = Validate(p, "bash", script, "")
	if !res.Allowed {
		t.Fatalf("expected valid multiline bash script allowed, got %+v", res)
	}
}

func TestValidate_WorkDirContainmentAndTraversal(t *testing.T) {
	p := enabledBasePolicy()
	p.AllowedWorkDirs = []string{"/opt/jobs", "/tmp/datax"}

	if res := Validate(p, "bash", "echo ok", "/opt/jobs/etl"); !res.Allowed {
		t.Fatalf("expected subdir of allowed workdir to pass, got %+v", res)
	}
	if res := Validate(p, "bash", "echo ok", "/opt/jobs"); !res.Allowed {
		t.Fatalf("expected exact allowed workdir to pass, got %+v", res)
	}

	badDirs := []string{
		"",
		"relative/dir",
		"/opt/jobs_evil",
		"/opt/jobs/../etc",
		"/var/tmp",
	}
	for _, d := range badDirs {
		res := Validate(p, "bash", "echo ok", d)
		if res.Allowed {
			t.Fatalf("expected workdir %q to be rejected, got allowed", d)
		}
	}
}

func TestValidate_Python3Interpreter(t *testing.T) {
	p := enabledBasePolicy()
	// Default AllowedInterpreters is ["bash", "sh"] -> python3 rejected
	res := Validate(p, "python3", "print('hi')", "")
	if res.Allowed || !strings.Contains(res.Reason, "解释器") {
		t.Fatalf("expected python3 rejected by default, got %+v", res)
	}

	// Enable python3 explicitly
	p.AllowedInterpreters = []string{"bash", "sh", "python3"}
	res = Validate(p, "python3", "print('hi')", "")
	if !res.Allowed {
		t.Fatalf("expected python3 allowed when in AllowedInterpreters, got %+v", res)
	}
	if len(res.Warnings) == 0 {
		t.Fatalf("expected warning note when using python3")
	}

	// Still enforces AllowedWorkDirs for python3
	p.AllowedWorkDirs = []string{"/opt/py"}
	res = Validate(p, "python3", "print('hi')", "/etc")
	if res.Allowed {
		t.Fatalf("expected python3 to enforce AllowedWorkDirs")
	}
}

func TestValidate_NestedShellSafeScriptAndExtractedCommands(t *testing.T) {
	p := enabledBasePolicy()
	res := Validate(p, "bash", `bash -c 'echo hello; date'`, "")
	if !res.Allowed {
		t.Fatalf("expected safe nested bash -c script to pass, got %+v", res)
	}
	foundEcho, foundDate := false, false
	for _, c := range res.ExtractedCommands {
		if c == "echo" {
			foundEcho = true
		}
		if c == "date" {
			foundDate = true
		}
	}
	if !foundEcho || !foundDate {
		t.Fatalf("expected nested commands echo & date extracted, got %v", res.ExtractedCommands)
	}
}

func TestValidate_WorkDirSymlinkEscapeBlocked(t *testing.T) {
	base := t.TempDir()
	allowedDir := filepath.Join(base, "allowed")
	outsideDir := filepath.Join(base, "outside")
	if err := os.MkdirAll(allowedDir, 0750); err != nil {
		t.Fatalf("mkdir allowed: %v", err)
	}
	if err := os.MkdirAll(outsideDir, 0750); err != nil {
		t.Fatalf("mkdir outside: %v", err)
	}

	escapeLink := filepath.Join(allowedDir, "escape")
	if err := os.Symlink(outsideDir, escapeLink); err != nil {
		t.Skipf("symlink creation not supported: %v", err)
	}

	safeSubdir := filepath.Join(allowedDir, "sub")
	if err := os.MkdirAll(safeSubdir, 0750); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}

	p := enabledBasePolicy()
	p.AllowedWorkDirs = []string{allowedDir}

	if res := Validate(p, "bash", "echo ok", safeSubdir); !res.Allowed {
		t.Fatalf("expected real subdir inside allowed dir to pass, got %+v", res)
	}
	res := Validate(p, "bash", "echo ok", escapeLink)
	if res.Allowed || !strings.Contains(res.Reason, "符号链接") {
		t.Fatalf("expected symlink escape workdir to be rejected, got %+v", res)
	}
}
