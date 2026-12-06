package shellpolicy

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

const (
	// DefaultMaxScriptLength 默认脚本最大字节数（16KB）
	DefaultMaxScriptLength = 16384
	// MaxAllowedScriptLength 允许配置的最大脚本字节数上限（1MB）
	MaxAllowedScriptLength = 1 << 20
	// maxNestedShellDepth 嵌套 shell -c 递归 AST 校验最大深度
	maxNestedShellDepth = 4
)

// Policy 描述 Shell 任务安全策略配置。
type Policy struct {
	Enabled             bool     `json:"enabled"`
	AllowedInterpreters []string `json:"allowed_interpreters"`
	AllowedCommands     []string `json:"allowed_commands"`
	BlockedCommands     []string `json:"blocked_commands"`
	AllowedWorkDirs     []string `json:"allowed_work_dirs"`
	BlockCommandSubst   bool     `json:"block_command_subst"`
	BlockPipe           bool     `json:"block_pipe"`
	BlockRedirect       bool     `json:"block_redirect"`
	MaxScriptLength     int      `json:"max_script_length"`
}

// ValidationResult 描述 Shell 脚本 AST 策略校验结果。
type ValidationResult struct {
	Allowed           bool     `json:"allowed"`
	Reason            string   `json:"reason"`
	ExtractedCommands []string `json:"extracted_commands"`
	Warnings          []string `json:"warnings"`
}

// ValidInterpreters 系统支持的所有脚本解释器。
var ValidInterpreters = map[string]bool{
	"bash":    true,
	"sh":      true,
	"python3": true,
}

// DefaultAllowedInterpreters 返回默认允许的解释器列表。
func DefaultAllowedInterpreters() []string {
	return []string{"bash", "sh"}
}

// DefaultBlockedCommands 返回默认高危命令黑名单。
func DefaultBlockedCommands() []string {
	return []string{
		"rm", "mkfs", "dd", "shutdown", "reboot", "halt", "poweroff",
		"chmod", "chown", "useradd", "userdel", "usermod", "passwd",
		"su", "sudo", "nc", "ncat", "eval", "exec", "source", ".",
	}
}

// DefaultPolicy 返回安全的默认策略（默认关闭 Shell 任务）。
func DefaultPolicy() Policy {
	return Policy{
		Enabled:             false,
		AllowedInterpreters: DefaultAllowedInterpreters(),
		AllowedCommands:     []string{},
		BlockedCommands:     DefaultBlockedCommands(),
		AllowedWorkDirs:     []string{},
		BlockCommandSubst:   true,
		BlockPipe:           false,
		BlockRedirect:       false,
		MaxScriptLength:     DefaultMaxScriptLength,
	}
}

// NormalizeList 清理、去重并保持顺序。
func NormalizeList(items []string, lower bool) []string {
	if len(items) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if lower {
			v = strings.ToLower(v)
		}
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// NormalizeWorkDirs 清理并去重工作目录白名单。
func NormalizeWorkDirs(dirs []string) []string {
	if len(dirs) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(dirs))
	out := make([]string, 0, len(dirs))
	for _, raw := range dirs {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		cleaned := filepath.Clean(v)
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}

// NormalizePolicy 对策略字段做标准化处理。
func NormalizePolicy(p Policy) Policy {
	p.AllowedInterpreters = NormalizeList(p.AllowedInterpreters, true)
	p.AllowedCommands = NormalizeList(p.AllowedCommands, false)
	p.BlockedCommands = NormalizeList(p.BlockedCommands, false)
	p.AllowedWorkDirs = NormalizeWorkDirs(p.AllowedWorkDirs)
	if p.MaxScriptLength <= 0 {
		p.MaxScriptLength = DefaultMaxScriptLength
	}
	return p
}

// ValidatePolicyConfig 校验待保存策略配置本身的合法性。
func ValidatePolicyConfig(p Policy) error {
	for _, interp := range p.AllowedInterpreters {
		norm := strings.ToLower(strings.TrimSpace(interp))
		if norm == "" {
			continue
		}
		if !ValidInterpreters[norm] {
			return fmt.Errorf("不支持的脚本解释器: %q（仅支持 bash、sh、python3）", interp)
		}
	}
	if p.MaxScriptLength < 0 || p.MaxScriptLength > MaxAllowedScriptLength {
		return fmt.Errorf("脚本最大长度必须在 1 到 %d 字节之间", MaxAllowedScriptLength)
	}
	for _, dir := range p.AllowedWorkDirs {
		d := strings.TrimSpace(dir)
		if d == "" {
			continue
		}
		if strings.ContainsRune(d, '\x00') || hasDotDotSegment(d) {
			return fmt.Errorf("工作目录白名单包含非法路径: %q", dir)
		}
		if !filepath.IsAbs(d) {
			return fmt.Errorf("工作目录白名单必须为绝对路径: %q", dir)
		}
	}
	return nil
}

// sensitiveRedirectPatterns 无论 BlockRedirect 开关状态如何，始终禁止重定向涉及敏感文件/系统目录。
var sensitiveRedirectPatterns = []string{
	"config.yaml",
	"encryption.key",
	"/etc/",
	"/proc/self/environ",
	"/dev/tcp/",
	"/dev/udp/",
}

// wrapperCommands 可能用于间接执行子命令的常见包装命令。
var wrapperCommands = map[string]bool{
	"command": true,
	"builtin": true,
	"env":     true,
	"nohup":   true,
}

// nestedShellCommands 可能通过 -c 执行内嵌脚本的 Shell 解释器。
var nestedShellCommands = map[string]bool{
	"bash": true,
	"sh":   true,
	"dash": true,
	"zsh":  true,
	"ash":  true,
	"ksh":  true,
	"csh":  true,
	"tcsh": true,
}

// Validate 使用给定的安全策略对 Shell 脚本进行 AST 级校验。
func Validate(policy Policy, interpreter, script, workDir string) ValidationResult {
	res := ValidationResult{
		Allowed:           false,
		ExtractedCommands: []string{},
		Warnings:          []string{},
	}

	if !policy.Enabled {
		res.Reason = "Shell 任务未启用，请在「任务管理 - Shell 安全策略」中开启"
		return res
	}

	if strings.TrimSpace(script) == "" {
		res.Reason = "Shell 脚本内容不能为空"
		return res
	}
	if strings.ContainsRune(script, '\x00') {
		res.Reason = "Shell 脚本包含非法空字符"
		return res
	}

	maxLen := policy.MaxScriptLength
	if maxLen <= 0 {
		maxLen = DefaultMaxScriptLength
	}
	if len(script) > maxLen {
		res.Reason = fmt.Sprintf("Shell 脚本长度 (%d 字节) 超过策略上限 (%d 字节)", len(script), maxLen)
		return res
	}

	// 解释器检查（空值默认视为 bash）
	interp := strings.ToLower(strings.TrimSpace(interpreter))
	if interp == "" {
		interp = "bash"
	}
	if !ValidInterpreters[interp] {
		res.Reason = fmt.Sprintf("不支持的脚本解释器: %q，仅允许 bash、sh、python3", interpreter)
		return res
	}

	allowedInterps := NormalizeList(policy.AllowedInterpreters, true)
	if len(allowedInterps) == 0 {
		allowedInterps = DefaultAllowedInterpreters()
	}
	interpAllowed := false
	for _, a := range allowedInterps {
		if a == interp {
			interpAllowed = true
			break
		}
	}
	if !interpAllowed {
		res.Reason = fmt.Sprintf("脚本解释器 %q 不在安全策略允许列表中", interp)
		return res
	}

	// 工作目录检查
	if err := validateWorkDir(workDir, policy.AllowedWorkDirs); err != nil {
		res.Reason = err.Error()
		return res
	}

	// python3 不走 Bash AST 解析，需显式在 AllowedInterpreters 中放行并附带告警
	if interp == "python3" {
		res.Allowed = true
		res.Warnings = append(res.Warnings, "当前使用 python3 解释器：Bash AST 命令过滤无法解析 Python 代码，请确保仅对可信任务开放 python3")
		return res
	}

	// 解析 Bash/sh AST（含嵌套 shell -c 递归校验）
	blockedSet := make(map[string]struct{}, len(policy.BlockedCommands))
	for _, c := range NormalizeList(policy.BlockedCommands, false) {
		blockedSet[c] = struct{}{}
	}
	allowedSet := make(map[string]struct{}, len(policy.AllowedCommands))
	for _, c := range NormalizeList(policy.AllowedCommands, false) {
		allowedSet[c] = struct{}{}
	}

	extractedSeen := make(map[string]struct{})
	addExtracted := func(cmd string) {
		if cmd == "" {
			return
		}
		if _, ok := extractedSeen[cmd]; !ok {
			extractedSeen[cmd] = struct{}{}
			res.ExtractedCommands = append(res.ExtractedCommands, cmd)
		}
	}

	var firstViolation string
	recordViolation := func(msg string) {
		if firstViolation == "" {
			firstViolation = msg
		}
	}

	var walkScript func(src string, depth int)
	walkScript = func(src string, depth int) {
		parser := syntax.NewParser(syntax.Variant(syntax.LangBash))
		file, err := parser.Parse(strings.NewReader(src), "script.sh")
		if err != nil {
			recordViolation(fmt.Sprintf("Shell 脚本语法解析失败，已拒绝执行: %v", err))
			return
		}

		// 先收集当前脚本作用域内声明的本地函数名（函数体本身也会被完整遍历校验）
		localFuncs := make(map[string]struct{})
		syntax.Walk(file, func(node syntax.Node) bool {
			if fn, ok := node.(*syntax.FuncDecl); ok && fn.Name != nil && fn.Name.Value != "" {
				localFuncs[fn.Name.Value] = struct{}{}
			}
			return true
		})

		checkCommandName := func(cmd string, allowLocalFunc bool) {
			addExtracted(cmd)
			base := filepath.Base(cmd)

			// 1. 黑名单优先（精确匹配或 basename 匹配，Unix 区分大小写）
			if _, blocked := blockedSet[cmd]; blocked {
				recordViolation(fmt.Sprintf("命令 %q 在安全策略黑名单中，已被禁止", cmd))
				return
			}
			if _, blocked := blockedSet[base]; blocked {
				recordViolation(fmt.Sprintf("命令 %q（%s）在安全策略黑名单中，已被禁止", cmd, base))
				return
			}

			// 2. 白名单非空时必须命中（或为脚本内已校验的本地函数）
			if len(allowedSet) > 0 {
				if allowLocalFunc {
					if _, isLocal := localFuncs[cmd]; isLocal {
						return
					}
				}
				_, okExact := allowedSet[cmd]
				_, okBase := allowedSet[base]
				if !okExact && !okBase {
					recordViolation(fmt.Sprintf("命令 %q 不在安全策略允许的命令白名单中", cmd))
					return
				}
			}
		}

		inspectNestedShell := func(cmd string, cmdArgs []*syntax.Word) {
			base := filepath.Base(cmd)
			if !nestedShellCommands[base] {
				return
			}
			scriptWord, found := findShellDashCScript(cmdArgs)
			if !found {
				return
			}
			if scriptWord == nil {
				recordViolation(fmt.Sprintf("嵌套 Shell (%s -c) 缺少脚本文本", base))
				return
			}
			nestedScript, ok := extractStaticWord(scriptWord)
			if !ok {
				recordViolation(fmt.Sprintf("禁止通过嵌套 Shell (%s -c) 执行动态脚本（存在策略绕过风险）", base))
				return
			}
			if depth >= maxNestedShellDepth {
				recordViolation("嵌套 Shell (-c) 层级过深，已拒绝执行")
				return
			}
			walkScript(nestedScript, depth+1)
		}

		syntax.Walk(file, func(node syntax.Node) bool {
			if node == nil {
				return true
			}
			switch n := node.(type) {
			case *syntax.CmdSubst:
				if policy.BlockCommandSubst {
					recordViolation("安全策略已禁止命令替换 ($() / ``)")
				}
				return true

			case *syntax.ProcSubst:
				if policy.BlockCommandSubst {
					recordViolation("安全策略已禁止进程替换 (<() / >())")
				}
				return true

			case *syntax.BinaryCmd:
				if policy.BlockPipe && (n.Op == syntax.Pipe || n.Op == syntax.PipeAll) {
					recordViolation("安全策略已禁止管道操作 (| / |&)")
				}
				return true

			case *syntax.Redirect:
				if policy.BlockRedirect {
					recordViolation("安全策略已禁止文件重定向 (> / >> / <)")
				}
				if n.Word != nil {
					target := renderRedirectTarget(n.Word)
					if isSensitiveRedirectTarget(target) {
						recordViolation(fmt.Sprintf("高危重定向已被安全策略拦截：禁止访问敏感路径 %q", target))
					}
				}
				return true

			case *syntax.CallExpr:
				if len(n.Args) == 0 {
					return true
				}
				cmdName, ok := extractStaticCommandWord(n.Args[0])
				if !ok || cmdName == "" {
					recordViolation("禁止使用动态变量、通配符或命令替换作为可执行命令名（存在策略绕过风险）")
					return true
				}
				checkCommandName(cmdName, true)

				// 迭代展开链式包装命令（如 env command rm / nohup env bash -c ...）
				curCmd := cmdName
				curArgs := n.Args[1:]
				for step := 0; step < 8; step++ {
					base := filepath.Base(curCmd)
					if !wrapperCommands[base] {
						break
					}
					subWord, nextArgs, wrapErr := findWrappedCommandWord(base, curArgs)
					if wrapErr != "" {
						recordViolation(wrapErr)
						return true
					}
					if subWord == nil {
						return true
					}
					subCmd, subOK := extractStaticCommandWord(subWord)
					if !subOK || subCmd == "" {
						recordViolation(fmt.Sprintf("禁止通过 %s 执行动态或通配符命令名（存在策略绕过风险）", base))
						return true
					}
					checkCommandName(subCmd, false)
					curCmd = subCmd
					curArgs = nextArgs
				}

				// 检查最终命令是否为嵌套 Shell（如 bash -c / sh -ec）
				inspectNestedShell(curCmd, curArgs)
				return true
			}
			return true
		})
	}

	walkScript(script, 0)

	if firstViolation != "" {
		res.Allowed = false
		res.Reason = firstViolation
		return res
	}

	res.Allowed = true
	return res
}

// extractStaticCommandWord 专用于提取可执行命令名：
// 除拒绝变量/替换/ANSI-C 引号外，还拒绝未引号字面量中的未转义通配符 (*, ?, [)，
// 防止通过 /bin/[r]m 或 /bin/r? 绕过命令黑/白名单。
func extractStaticCommandWord(w *syntax.Word) (string, bool) {
	if w == nil || len(w.Parts) == 0 {
		return "", false
	}
	for _, part := range w.Parts {
		if lit, ok := part.(*syntax.Lit); ok {
			if hasUnescapedGlob(lit.Value) {
				return "", false
			}
		}
	}
	return extractStaticWord(w)
}

func hasUnescapedGlob(s string) bool {
	escaped := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '*' || ch == '?' || ch == '[' {
			return true
		}
	}
	return false
}

// extractStaticWord 仅当 Word 完全由静态字面量（普通字面量、单引号、不含变量/替换的双引号）构成时返回展开后的命令名。
// 任何参数展开 ($CMD / ${a})、命令替换 ($(...))、ANSI-C 引号 ($'\x72\x6d')、花括号展开等均视为动态并拒绝。
func extractStaticWord(w *syntax.Word) (string, bool) {
	if w == nil || len(w.Parts) == 0 {
		return "", false
	}
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(unescapeUnquotedLit(p.Value))
		case *syntax.SglQuoted:
			if p.Dollar {
				// $'...' 可用于十六进制/八进制混淆命令名，视为不安全动态形式
				return "", false
			}
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			if p.Dollar {
				return "", false
			}
			for _, inner := range p.Parts {
				lit, ok := inner.(*syntax.Lit)
				if !ok {
					return "", false
				}
				b.WriteString(unescapeDblQuotedLit(lit.Value))
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}

// unescapeUnquotedLit 还原未引号字面量中的反斜杠转义（如 \rm -> rm、r\m -> rm）。
func unescapeUnquotedLit(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	escaped := false
	for i := 0; i < len(s); i++ {
		if escaped {
			b.WriteByte(s[i])
			escaped = false
			continue
		}
		if s[i] == '\\' {
			escaped = true
			continue
		}
		b.WriteByte(s[i])
	}
	if escaped {
		b.WriteByte('\\')
	}
	return b.String()
}

// unescapeDblQuotedLit 还原双引号内有效的反斜杠转义。
func unescapeDblQuotedLit(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			next := s[i+1]
			if next == '"' || next == '\\' || next == '$' || next == '`' {
				b.WriteByte(next)
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// findWrappedCommandWord 从 env / command / builtin / nohup 的参数中定位实际被执行的子命令词及其剩余参数。
// 禁止 env -S / --split-string（会将单参数拆分为任意命令与参数，绕过静态提取）。
func findWrappedCommandWord(wrapper string, args []*syntax.Word) (*syntax.Word, []*syntax.Word, string) {
	skipNext := false
	endOfFlags := false
	for i, arg := range args {
		if skipNext {
			skipNext = false
			continue
		}
		val, ok := extractStaticCommandWord(arg)
		if !ok {
			// 遇到动态或通配符参数（如 env $CMD / env /bin/[r]m）直接返回让调用方拒绝
			return arg, args[i+1:], ""
		}
		if !endOfFlags {
			if val == "--" {
				endOfFlags = true
				continue
			}
			if strings.HasPrefix(val, "-") && val != "-" {
				if wrapper == "env" {
					if val == "--split-string" || strings.HasPrefix(val, "--split-string=") ||
						(!strings.HasPrefix(val, "--") && strings.ContainsRune(val[1:], 'S')) {
						return nil, nil, "禁止使用 env -S / --split-string 拆分执行命令（存在策略绕过风险）"
					}
					if val == "-u" || val == "--unset" || val == "-C" || val == "--chdir" {
						skipNext = true
					}
				}
				continue
			}
		}
		if wrapper == "env" && strings.Contains(val, "=") && !strings.HasPrefix(val, "=") {
			continue
		}
		return arg, args[i+1:], ""
	}
	return nil, nil, ""
}

// findShellDashCScript 从嵌套 Shell 调用参数中查找 -c（含合并短参数如 -ec）后的脚本参数。
func findShellDashCScript(args []*syntax.Word) (*syntax.Word, bool) {
	for i := 0; i < len(args); i++ {
		val, ok := extractStaticWord(args[i])
		if !ok {
			continue
		}
		if val == "--" {
			return nil, false
		}
		if !strings.HasPrefix(val, "-") || val == "-" {
			return nil, false
		}
		if strings.HasPrefix(val, "--") {
			continue
		}
		if strings.ContainsRune(val[1:], 'c') {
			if i+1 < len(args) {
				return args[i+1], true
			}
			return nil, true
		}
	}
	return nil, false
}

func renderRedirectTarget(w *syntax.Word) string {
	if s, ok := extractStaticWord(w); ok {
		return s
	}
	var buf bytes.Buffer
	_ = syntax.NewPrinter().Print(&buf, w)
	return strings.TrimSpace(buf.String())
}

func isSensitiveRedirectTarget(target string) bool {
	lower := strings.ToLower(strings.TrimSpace(target))
	if lower == "" {
		return false
	}
	// 规范化路径（非 URL/协议场景）以防 /etc/../etc/passwd 或 ./config.yaml 绕过
	cleaned := strings.ToLower(filepath.Clean(target))
	for _, pat := range sensitiveRedirectPatterns {
		if strings.Contains(lower, pat) || strings.Contains(cleaned, pat) {
			return true
		}
	}
	// 处理重定向到精确 /etc 目录本身
	if cleaned == "/etc" || lower == "/etc" {
		return true
	}
	return false
}

func hasDotDotSegment(p string) bool {
	normalized := strings.ReplaceAll(p, "\\", "/")
	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func isPathWithinDir(baseDir, targetPath string) bool {
	if !filepath.IsAbs(baseDir) || !filepath.IsAbs(targetPath) {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(baseDir), filepath.Clean(targetPath))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}

func validateWorkDir(workDir string, allowedDirs []string) error {
	trimmed := strings.TrimSpace(workDir)
	if strings.ContainsRune(trimmed, '\x00') {
		return fmt.Errorf("工作目录包含非法空字符")
	}
	if trimmed != "" && hasDotDotSegment(trimmed) {
		return fmt.Errorf("工作目录不允许包含上级目录跳转 (..)")
	}

	normalizedAllowed := NormalizeWorkDirs(allowedDirs)
	if len(normalizedAllowed) == 0 {
		return nil
	}
	if trimmed == "" {
		return fmt.Errorf("安全策略已启用工作目录白名单，必须指定允许的工作目录")
	}
	if !filepath.IsAbs(trimmed) {
		return fmt.Errorf("工作目录必须为绝对路径: %q", workDir)
	}
	cleanTarget := filepath.Clean(trimmed)

	lexicalOK := false
	for _, allowed := range normalizedAllowed {
		if isPathWithinDir(allowed, cleanTarget) {
			lexicalOK = true
			break
		}
	}
	if !lexicalOK {
		return fmt.Errorf("工作目录 %q 不在允许的目录白名单中", workDir)
	}

	// 若目标路径在磁盘上存在，额外校验符号链接解析后的真实路径，防止通过目录内符号链接逃逸
	if _, statErr := os.Lstat(cleanTarget); statErr == nil {
		resolvedTarget, evalErr := filepath.EvalSymlinks(cleanTarget)
		if evalErr != nil {
			return fmt.Errorf("工作目录 %q 符号链接解析失败: %v", workDir, evalErr)
		}
		symlinkOK := false
		for _, allowed := range normalizedAllowed {
			resolvedAllowed := allowed
			if ra, err := filepath.EvalSymlinks(allowed); err == nil {
				resolvedAllowed = ra
			}
			if isPathWithinDir(resolvedAllowed, resolvedTarget) {
				symlinkOK = true
				break
			}
		}
		if !symlinkOK {
			return fmt.Errorf("工作目录 %q 经符号链接解析后超出允许的目录白名单", workDir)
		}
	}

	return nil
}
