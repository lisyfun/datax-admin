package services

import (
	"datax-admin/models"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type shellRiskRule struct {
	name    string
	pattern *regexp.Regexp
}

var (
	envKeyRegex = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

	allowedInterpreters = map[string]bool{
		"":        true,
		"bash":    true,
		"sh":      true,
		"python3": true,
	}

	blockedEnvKeys = map[string]bool{
		"LD_PRELOAD":            true,
		"LD_LIBRARY_PATH":       true,
		"DYLD_INSERT_LIBRARIES": true,
		"DYLD_LIBRARY_PATH":     true,
		"DYLD_FRAMEWORK_PATH":   true,
		"BASH_ENV":              true,
		"ENV":                   true,
		"IFS":                   true,
		"PROMPT_COMMAND":        true,
		"PYTHONPATH":            true,
		"PYTHONSTARTUP":         true,
	}

	// 按规则分类的高危命令正则
	shellHighRiskRules = []shellRiskRule{
		{
			name:    "禁止使用 --no-preserve-root 破坏根目录",
			pattern: regexp.MustCompile(`(?i)--no-preserve-root\b`),
		},
		{
			name:    "禁止使用 find -delete 删除系统目录",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)find\s+/(?:\s|(?:etc|usr|var|boot|sys|proc|dev|bin|sbin|lib|root)(?:/|\s))[^;&|\n]*-delete\b`),
		},
		{
			name:    "禁止磁盘格式化或分区破坏命令",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)(?:mkfs(?:\.[a-z0-9_+-]+)?|fdisk|parted|wipefs|sfdisk|gdisk)\b`),
		},
		{
			name:    "禁止向块设备直接写入数据 (dd of=/dev/...)",
			pattern: regexp.MustCompile(`(?i)\bdd\b[^;&|\n]*\bof=/dev/`),
		},
		{
			name:    "禁止覆写块设备 (shred /dev/...)",
			pattern: regexp.MustCompile(`(?i)\bshred\b[^;&|\n]*/dev/`),
		},
		{
			name:    "禁止重定向覆写块设备",
			pattern: regexp.MustCompile(`(?i)>\s*/dev/(?:sd|nvme|hd|vd|xvd|mmcblk|disk|loop|dm-)`),
		},
		{
			name:    "禁止系统关机或重启命令",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)(?:shutdown|reboot|poweroff|halt|telinit)\b`),
		},
		{
			name:    "禁止切换关机/重启运行级别 (init 0/6)",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)init\s+[06]\b`),
		},
		{
			name:    "禁止 Fork 炸弹",
			pattern: regexp.MustCompile(`:\s*\(\s*\)\s*\{[^}]*:\s*\|\s*:[^}]*&[^}]*\}`),
		},
		{
			name:    "禁止提权或系统账号修改命令",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)(?:sudo|su|passwd|chpasswd|visudo|usermod|useradd|userdel)(?:\s|$)`),
		},
		{
			name:    "禁止修改根目录或系统目录权限 (chmod 777)",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)chmod\b[^;&|\n]*(?:777|a\+rwx)[^;&|\n]*\s+/(?:\s|$|\*|(?:etc|usr|var|boot|bin|sbin|lib|root)\b)`),
		},
		{
			name:    "禁止修改根目录或系统目录属主 (chown)",
			pattern: regexp.MustCompile(`(?i)(?:^|[;&|\n]\s*)chown\b[^;&|\n]*\s+/(?:\s|$|\*|(?:etc|usr|var|boot|bin|sbin|lib|root)\b)`),
		},
		{
			name:    "禁止远程下载后直接管道执行脚本",
			pattern: regexp.MustCompile(`(?i)\b(?:curl|wget)\b[^;\n]*\|\s*(?:env\s+)?(?:(?:ba|z|da|a|k)?sh|python3?)\b`),
		},
		{
			name:    "禁止通过进程替换执行远程脚本",
			pattern: regexp.MustCompile(`(?i)\b(?:(?:ba|z)?sh|source|\.)\s+<\(\s*(?:curl|wget)\b`),
		},
		{
			name:    "禁止反弹 Shell (/dev/tcp 或 /dev/udp)",
			pattern: regexp.MustCompile(`(?i)/dev/(?:tcp|udp)/`),
		},
		{
			name:    "禁止反弹 Shell (nc/ncat -e)",
			pattern: regexp.MustCompile(`(?i)\b(?:nc|ncat|netcat)\b[^;&|\n]*\s-[a-zA-Z]*[ec]\b`),
		},
		{
			name:    "禁止命名管道反弹 Shell (mkfifo + nc)",
			pattern: regexp.MustCompile(`(?i)\bmkfifo\b[\s\S]*\b(?:nc|ncat|netcat|telnet)\b`),
		},
		{
			name:    "禁止访问平台敏感配置或系统密码文件",
			pattern: regexp.MustCompile(`(?i)(?:^|[^a-zA-Z0-9_-])(?:config\.yaml|data/encryption\.key|/etc/shadow|/etc/gshadow)(?:$|[^a-zA-Z0-9_-])`),
		},
	}

	// 受保护的 rm 目标路径集合
	protectedRmTargets = map[string]bool{
		"/":       true,
		"/*":      true,
		"~":       true,
		"~/":      true,
		"~/*":     true,
		"$HOME":   true,
		"${HOME}": true,
		"..":      true,
		"../":     true,
		"/etc":    true,
		"/usr":    true,
		"/var":    true,
		"/boot":   true,
		"/sys":    true,
		"/proc":   true,
		"/dev":    true,
		"/bin":    true,
		"/sbin":   true,
		"/lib":    true,
		"/root":   true,
	}

	cmdSegmentSplitter = regexp.MustCompile(`[;\n]+|\|\||&&|\|`)
)

// ValidateShellParams 对 Shell 任务参数进行安全校验，拦截高危命令、非法解释器与危险环境变量。
func ValidateShellParams(params *models.JobShellParams) error {
	if params == nil {
		return errors.New("shell参数不能为空")
	}
	if strings.TrimSpace(params.Command) == "" {
		return errors.New("shell命令不能为空")
	}
	if strings.ContainsRune(params.Command, '\x00') {
		return errors.New("shell命令包含非法空字符")
	}

	interp := strings.ToLower(strings.TrimSpace(params.Interpreter))
	if !allowedInterpreters[interp] {
		return fmt.Errorf("不支持的脚本解释器: %q，仅允许 bash、sh、python3", params.Interpreter)
	}

	if strings.ContainsRune(params.WorkDir, '\x00') {
		return errors.New("工作目录包含非法空字符")
	}

	for k, v := range params.Environment {
		if !envKeyRegex.MatchString(k) {
			return fmt.Errorf("非法的环境变量名: %q（仅允许字母、数字与下划线且不能以数字开头）", k)
		}
		if strings.ContainsRune(v, '\x00') {
			return fmt.Errorf("环境变量 %q 的值包含非法空字符", k)
		}
		if blockedEnvKeys[strings.ToUpper(k)] {
			return fmt.Errorf("高危环境变量已被安全策略拦截: %s", k)
		}
	}

	if hasDangerousRm(params.Command) {
		return errors.New("高危命令已被安全策略拦截（禁止对根目录、系统目录、家目录或上级目录执行强制递归删除 rm）")
	}

	for _, rule := range shellHighRiskRules {
		if rule.pattern.MatchString(params.Command) {
			return fmt.Errorf("高危命令已被安全策略拦截（%s）", rule.name)
		}
	}

	return nil
}

// hasDangerousRm 解析各命令段中的 rm 调用，精准识别拆分参数（如 rm -r -f /、rm -fr /etc）
// 同时放行安全的相对路径清理（如 rm -rf ./tmp/build）。
func hasDangerousRm(cmd string) bool {
	segments := cmdSegmentSplitter.Split(cmd, -1)
	for _, seg := range segments {
		fields := strings.Fields(seg)
		if len(fields) < 2 {
			continue
		}

		// 跳过前置环境变量赋值（如 FOO=1 rm -rf /）
		idx := 0
		for idx < len(fields) && strings.Contains(fields[idx], "=") && !strings.HasPrefix(fields[idx], "-") {
			idx++
		}
		if idx >= len(fields) {
			continue
		}
		if fields[idx] != "rm" && !strings.HasSuffix(fields[idx], "/rm") {
			continue
		}

		hasRecursive := false
		hasForce := false
		var targets []string
		endOfFlags := false

		for _, tok := range fields[idx+1:] {
			if !endOfFlags && tok == "--" {
				endOfFlags = true
				continue
			}
			if !endOfFlags && strings.HasPrefix(tok, "--") {
				switch tok {
				case "--recursive":
					hasRecursive = true
				case "--force":
					hasForce = true
				}
				continue
			}
			if !endOfFlags && strings.HasPrefix(tok, "-") && len(tok) > 1 {
				for _, ch := range tok[1:] {
					if ch == 'r' || ch == 'R' {
						hasRecursive = true
					}
					if ch == 'f' {
						hasForce = true
					}
				}
				continue
			}
			targets = append(targets, tok)
		}

		if !hasRecursive || !hasForce {
			continue
		}

		for _, rawTarget := range targets {
			target := strings.Trim(rawTarget, `"'`)
			if isProtectedRmTarget(target) {
				return true
			}
		}
	}
	return false
}

func isProtectedRmTarget(target string) bool {
	if target == "" {
		return false
	}
	if protectedRmTargets[target] {
		return true
	}
	// 处理多斜杠如 // 或 /etc/ 或 /etc/*
	trimmed := strings.TrimRight(target, "/")
	if trimmed == "" {
		return true
	}
	if protectedRmTargets[trimmed] {
		return true
	}
	// 处理 $HOME/* 或 ${HOME}/*
	if strings.HasPrefix(target, "$HOME") || strings.HasPrefix(target, "${HOME}") {
		return true
	}
	// 处理系统目录通配符如 /etc/*, /usr/*
	for _, sysDir := range []string{"/etc/", "/usr/", "/var/", "/boot/", "/sys/", "/proc/", "/dev/", "/bin/", "/sbin/", "/lib/", "/root/"} {
		if target == sysDir+"*" {
			return true
		}
	}
	return false
}
