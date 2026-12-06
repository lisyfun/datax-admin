package services

import (
	"bytes"
	"context"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/utils/logger"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var (
	// 单次 Shell / DataX 执行捕获的日志上限（默认 10MB，测试中可覆盖）
	shellMaxLogBytes int64 = 10 << 20
	dataxMaxLogBytes int64 = 10 << 20

	// 仅向 Shell 子进程透传的基础安全环境变量，防止 DB_PASSWORD/AUTH_SECRET 等控制面密钥泄漏
	safeHostEnvKeys = map[string]bool{
		"PATH":    true,
		"HOME":    true,
		"LANG":    true,
		"LC_ALL":  true,
		"LC_CTYPE": true,
		"TZ":      true,
		"TMPDIR":  true,
		"USER":    true,
		"LOGNAME": true,
	}

	sensitiveEnvKeyRegex = regexp.MustCompile(`(?i)(PASS|SECRET|TOKEN|KEY|AUTH)`)
)

// buildSafeShellEnv 构建安全白名单环境变量，并合并用户配置的自定义环境变量。
func buildSafeShellEnv(custom map[string]string) []string {
	merged := make(map[string]string, len(safeHostEnvKeys)+len(custom))
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if safeHostEnvKeys[k] {
			merged[k] = v
		}
	}
	for k, v := range custom {
		merged[k] = v
	}

	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	env := make([]string, 0, len(keys))
	for _, k := range keys {
		env = append(env, k+"="+merged[k])
	}
	return env
}

// collectSensitiveValues 收集敏感环境变量值（按长度降序排列），用于日志脱敏。
func collectSensitiveValues(custom map[string]string) []string {
	var secrets []string
	seen := make(map[string]bool)
	for k, v := range custom {
		if !sensitiveEnvKeyRegex.MatchString(k) {
			continue
		}
		if len(v) < 4 || seen[v] {
			continue
		}
		seen[v] = true
		secrets = append(secrets, v)
	}
	sort.Slice(secrets, func(i, j int) bool {
		return len(secrets[i]) > len(secrets[j])
	})
	return secrets
}

func maskSecrets(s string, secrets []string) string {
	if s == "" || len(secrets) == 0 {
		return s
	}
	out := s
	for _, sec := range secrets {
		out = strings.ReplaceAll(out, sec, "***")
	}
	return out
}

// resolveShellInterpreter 解析解释器、脚本扩展名、执行参数以及脚本头部。
func resolveShellInterpreter(interpreter string, strictMode bool) (bin string, ext string, argsPrefix []string, header string) {
	interp := strings.ToLower(strings.TrimSpace(interpreter))
	if interp == "" {
		if _, err := exec.LookPath("bash"); err == nil {
			interp = "bash"
		} else {
			interp = "sh"
		}
	}

	switch interp {
	case "python3":
		return "python3", ".py", []string{"-u"}, ""
	case "sh":
		if strictMode {
			header = "set -eu\n"
		}
		return "sh", ".sh", nil, header
	default:
		// 使用非登录且不加载 rc/profile 的 bash，保留 {1..3} 等 bash 语法的同时
		// 避免加载 ~/.bashrc / ~/.bash_profile 中交互式脚本（如 compdef）污染 stderr。
		if strictMode {
			header = "set -euo pipefail\n"
		}
		return "bash", ".sh", []string{"--noprofile", "--norc"}, header
	}
}

// executeShellJob 执行Shell任务
func (s *JobService) executeShellJob(parent context.Context, job *models.Job, params any, history *models.JobHistory) {
	var shellParams models.JobShellParams
	if err := mapToStruct(params, &shellParams); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("解析Shell参数失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 执行期纵深防御：校验基础高危规则、环境变量与 DB 动态 AST 安全策略
	if err := ValidateShellParams(&shellParams); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("安全校验未通过: %v\n", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	if err := GetShellPolicyService().ValidateShellJobParams(&shellParams); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("安全校验未通过: %v\n", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 在任务上下文基础上叠加超时
	ctx := parent
	if job.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(parent, time.Duration(job.Timeout)*time.Second)
		defer cancel()
	}

	secrets := collectSensitiveValues(shellParams.Environment)

	// 初始化日志文件
	maskedCmd := maskSecrets(shellParams.Command, secrets)
	if logErr := history.WriteLogToFile(fmt.Sprintf("开始执行Shell命令: %s\n", maskedCmd), ""); logErr != nil {
		logger.Info("初始化日志文件失败: %v", logErr)
	}

	bin, ext, argsPrefix, header := resolveShellInterpreter(shellParams.Interpreter, shellParams.StrictMode)

	// 通过 0600 临时脚本文件执行，避免命令行参数长度限制与转义问题
	tmpScript, err := os.CreateTemp("", "datax-shell-*"+ext)
	if err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("创建临时脚本文件失败: %v\n", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	scriptPath := tmpScript.Name()
	defer func() {
		_ = os.Remove(scriptPath)
	}()

	if chmodErr := os.Chmod(scriptPath, 0600); chmodErr != nil {
		_ = tmpScript.Close()
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("设置脚本文件权限失败: %v\n", chmodErr)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	scriptBody := header + shellParams.Command
	if !strings.HasSuffix(scriptBody, "\n") {
		scriptBody += "\n"
	}
	if _, writeErr := tmpScript.WriteString(scriptBody); writeErr != nil {
		_ = tmpScript.Close()
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("写入临时脚本失败: %v\n", writeErr)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	if closeErr := tmpScript.Close(); closeErr != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("关闭临时脚本失败: %v\n", closeErr)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	cmdArgs := append(append([]string{}, argsPrefix...), scriptPath)
	// #nosec G204 -- 解释器严格来自白名单 (bash/sh/python3)，脚本文件为内部 0600 临时文件且已通过 ValidateShellParams 校验
	cmd := exec.Command(bin, cmdArgs...)
	configureProcessGroup(cmd)
	if shellParams.WorkDir != "" {
		cmd.Dir = shellParams.WorkDir
	}
	cmd.Env = buildSafeShellEnv(shellParams.Environment)

	// 创建管道来实时读取输出
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("创建输出管道失败: %v\n", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("创建错误管道失败: %v\n", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 启动前先检查上下文是否已被取消
	if ctx.Err() != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", "任务启动前已取消或超时\n"); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 启动命令
	if err = cmd.Start(); err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("启动Shell命令失败: %v\n", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 监听超时与手动停止信号，终止整个进程组（避免子进程孤儿化）
	cmdDone := make(chan struct{})
	pid := cmd.Process.Pid
	go func() {
		select {
		case <-ctx.Done():
			killProcessGroup(pid)
		case <-cmdDone:
		}
	}()

	var totalLogged atomic.Int64
	var truncated atomic.Bool
	maxBytes := shellMaxLogBytes

	appendChunk := func(isErr bool, raw string) {
		masked := maskSecrets(raw, secrets)
		if masked == "" {
			return
		}
		prev := totalLogged.Load()
		if prev >= maxBytes {
			if truncated.CompareAndSwap(false, true) {
				_ = history.AppendLogToFile("\n[日志已截断：输出超过 10MB 上限]\n", "")
			}
			return
		}
		chunk := masked
		if remain := maxBytes - prev; int64(len(chunk)) > remain {
			chunk = chunk[:remain]
			totalLogged.Add(int64(len(chunk)))
			if isErr {
				_ = history.AppendLogToFile("", chunk)
			} else {
				_ = history.AppendLogToFile(chunk, "")
			}
			if truncated.CompareAndSwap(false, true) {
				_ = history.AppendLogToFile("\n[日志已截断：输出超过 10MB 上限]\n", "")
			}
			return
		}
		totalLogged.Add(int64(len(chunk)))
		if isErr {
			if logErr := history.AppendLogToFile("", chunk); logErr != nil {
				logger.Info("追加错误日志失败: %v", logErr)
			}
		} else {
			if logErr := history.AppendLogToFile(chunk, ""); logErr != nil {
				logger.Info("追加输出日志失败: %v", logErr)
			}
		}
	}

	// 实时读取输出
	done := make(chan bool, 2)

	// 启动goroutine读取stdout
	go func() {
		defer func() { done <- true }()
		buffer := make([]byte, 4096)
		for {
			n, readErr := stdout.Read(buffer)
			if n > 0 {
				appendChunk(false, string(buffer[:n]))
			}
			if readErr != nil {
				break
			}
		}
	}()

	// 启动goroutine读取stderr
	go func() {
		defer func() { done <- true }()
		buffer := make([]byte, 4096)
		for {
			n, readErr := stderr.Read(buffer)
			if n > 0 {
				appendChunk(true, string(buffer[:n]))
			}
			if readErr != nil {
				break
			}
		}
	}()

	// 按 Go os/exec.StdoutPipe/StderrPipe 约定：必须先读完管道再调用 cmd.Wait()，
	// 避免管道提前关闭导致尾部输出被截断。
	<-done
	<-done

	// 等待命令完成（与读取错误隔离）
	waitErr := cmd.Wait()
	close(cmdDone)

	if waitErr != nil {
		history.Status = 0
		var msg string
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			msg = "\n命令执行超时，已终止进程组 (退出码: -1)\n"
		case errors.Is(ctx.Err(), context.Canceled):
			msg = "\n任务已被手动停止，已终止进程组\n"
		default:
			exitCode := -1
			var exitErr *exec.ExitError
			if errors.As(waitErr, &exitErr) {
				exitCode = exitErr.ExitCode()
			}
			msg = fmt.Sprintf("\n命令执行失败 (退出码: %d): %v\n", exitCode, waitErr)
		}
		if logErr := history.AppendLogToFile("", msg); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
	} else {
		history.Status = 1
		if logErr := history.AppendLogToFile("\n命令执行成功 (退出码: 0)\n", ""); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
	}
}

// executeHTTPJob 执行HTTP任务
func (s *JobService) executeHTTPJob(parent context.Context, job *models.Job, params any, history *models.JobHistory) {
	var httpParams models.JobHTTPParams
	if err := mapToStruct(params, &httpParams); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("解析HTTP参数失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	ctx := parent
	if job.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(parent, time.Duration(job.Timeout)*time.Second)
		defer cancel()
	}

	// 创建HTTP请求（先做 SSRF 目标校验）
	if err := validateOutboundURL(ctx, httpParams.URL); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("HTTP URL 校验失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	req, err := http.NewRequestWithContext(ctx, httpParams.Method, httpParams.URL, strings.NewReader(httpParams.Body))
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("创建HTTP请求失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 添加请求头
	for k, v := range httpParams.Headers {
		req.Header.Set(k, v)
	}

	// 强制超时 + 禁止重定向到内网 + 响应体大小上限
	client := newSafeHTTPClient(job.Timeout)

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("发送HTTP请求失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	defer resp.Body.Close()

	// 读取响应（限制最大字节数，避免超大响应耗尽内存）
	maxBytes := config.GlobalConfig.Job.HTTP.EffectiveMaxResponseBytes()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("读取HTTP响应失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	truncated := int64(len(body)) > maxBytes
	if truncated {
		body = body[:maxBytes]
	}

	// 检查状态码
	bodyText := string(body)
	if truncated {
		bodyText += fmt.Sprintf("\n[响应体超过 %d 字节，已截断]", maxBytes)
	}
	if len(httpParams.SuccessCode) > 0 {
		isSuccess := false
		for _, code := range httpParams.SuccessCode {
			if resp.StatusCode == code {
				isSuccess = true
				break
			}
		}
		if !isSuccess {
			history.Status = 0
			if logErr := history.WriteLogToFile(bodyText, fmt.Sprintf("HTTP响应状态码不符合预期: %d", resp.StatusCode)); logErr != nil {
				logger.Info("写入日志文件失败: %v", logErr)
			}
			return
		}
	}

	history.Status = 1
	if logErr := history.WriteLogToFile(bodyText, ""); logErr != nil {
		logger.Info("写入日志文件失败: %v", logErr)
	}
}

// executeDataXJob 执行DataX任务
func (s *JobService) executeDataXJob(parent context.Context, job *models.Job, params any, history *models.JobHistory) {
	var dataxParams models.JobDataXParams
	if err := mapToStruct(params, &dataxParams); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("解析DataX参数失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 替换配置中的参数占位符
	jobConfig := dataxParams.JobConfig
	var paramLog strings.Builder
	paramLog.WriteString("开始执行DataX任务\n")
	if len(dataxParams.Parameters) > 0 {
		paramLog.WriteString("参数替换:\n")
		for key, value := range dataxParams.Parameters {
			placeholder := fmt.Sprintf("${%s}", key)
			jobConfig = strings.ReplaceAll(jobConfig, placeholder, value)
			// 参数值可能是数据库口令等凭据，日志中只记录参数名
			paramLog.WriteString(fmt.Sprintf("  %s -> ***\n", placeholder))
		}
	} else {
		paramLog.WriteString("无参数需要替换\n")
	}

	// 初始化日志文件
	if logErr := history.WriteLogToFile(paramLog.String(), ""); logErr != nil {
		logger.Info("初始化日志文件失败: %v", logErr)
	}

	// 格式化配置内容
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, []byte(jobConfig), "", "    "); err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("格式化配置内容失败: %v", err)); logErr != nil {
			logger.Info("追加日志文件失败: %v", logErr)
		}
		return
	}

	// 获取当前工作目录，并在受保护的 data/tmp 目录下创建临时配置文件。
	// 临时文件包含数据库口令等敏感信息，权限 0600，执行完成后立即删除。
	currentDir, err := os.Getwd()
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("获取当前工作目录失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	tmpDir := filepath.Join(currentDir, "data", "tmp")
	if err := os.MkdirAll(tmpDir, 0700); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("创建临时目录失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 在安全目录下创建临时文件
	tmpFile, err := os.CreateTemp(tmpDir, "datax-*.json")
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("创建临时文件失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}
	tmpFileName := tmpFile.Name()

	// 延迟删除临时文件，但要等到命令执行完成后
	defer func() {
		if err = os.Remove(tmpFileName); err != nil {
			logger.Info("删除临时文件失败: %v", err)
		}
	}()

	// 写入JSON配置（使用替换后的配置）
	if _, err = tmpFile.WriteString(jobConfig); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("写入配置失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		_ = tmpFile.Close()
		return
	}

	// 确保数据写入磁盘并关闭文件
	if err = tmpFile.Sync(); err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("同步文件失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		_ = tmpFile.Close()
		return
	}
	_ = tmpFile.Close()

	// 在任务上下文基础上叠加超时
	ctx := parent
	if job.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(parent, time.Duration(job.Timeout)*time.Second)
		defer cancel()
	}

	// 准备命令（不使用 exec.CommandContext，改由独立进程组 + killProcessGroup 统一终止子进程树）
	// #nosec G204 -- 可执行文件来自服务端配置 datax.bin，参数为内部生成的临时 job 文件
	cmd := exec.Command(config.GlobalConfig.DataX.Bin, "-job", tmpFileName)
	configureProcessGroup(cmd)

	// 设置工作目录为 DataX home 目录
	cmd.Dir = config.GlobalConfig.DataX.Home

	// 记录命令信息
	cmdInfo := fmt.Sprintf("执行命令: %s -job %s\n工作目录: %s\n",
		config.GlobalConfig.DataX.Bin,
		tmpFileName,
		cmd.Dir)

	// 追加命令信息（确保LogPath已设置）
	if history.LogPath != "" {
		if logErr := history.AppendLogToFile(cmdInfo, ""); logErr != nil {
			logger.Info("追加命令信息失败: %v", logErr)
		}
	} else {
		// 如果LogPath还没设置，使用WriteLogToFile来追加
		if logErr := history.WriteLogToFile(cmdInfo, ""); logErr != nil {
			logger.Info("写入命令信息失败: %v", logErr)
		}
	}

	// 创建管道来实时捕获输出
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("创建stdout管道失败: %v", err)); logErr != nil {
			logger.Info("追加日志文件失败: %v", logErr)
		}
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("创建stderr管道失败: %v", err)); logErr != nil {
			logger.Info("追加日志文件失败: %v", logErr)
		}
		return
	}

	// 启动前先检查上下文是否已被取消
	if ctx.Err() != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", "任务启动前已取消或超时\n"); logErr != nil {
			logger.Info("追加日志文件失败: %v", logErr)
		}
		return
	}

	// 启动命令
	if err = cmd.Start(); err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("启动DataX命令失败: %v", err)); logErr != nil {
			logger.Info("追加日志文件失败: %v", logErr)
		}
		return
	}

	// 监听超时与手动停止信号，终止整个进程组（避免 DataX JVM 子进程孤儿化）
	cmdDone := make(chan struct{})
	pid := cmd.Process.Pid
	go func() {
		select {
		case <-ctx.Done():
			killProcessGroup(pid)
		case <-cmdDone:
		}
	}()

	var (
		hasSuccessMarker atomic.Bool
		hasErrorMarker   atomic.Bool
		totalLogged      atomic.Int64
		truncated        atomic.Bool
	)
	maxBytes := dataxMaxLogBytes

	appendDataXChunk := func(isErr bool, chunk string) {
		if chunk == "" {
			return
		}
		prev := totalLogged.Load()
		if prev >= maxBytes {
			if truncated.CompareAndSwap(false, true) {
				_ = history.AppendLogToFile("\n[日志已截断：输出超过 10MB 上限]\n", "")
			}
			return
		}
		out := chunk
		if remain := maxBytes - prev; int64(len(out)) > remain {
			out = out[:remain]
			totalLogged.Add(int64(len(out)))
			if isErr {
				_ = history.AppendLogToFile("", out)
			} else {
				_ = history.AppendLogToFile(out, "")
			}
			if truncated.CompareAndSwap(false, true) {
				_ = history.AppendLogToFile("\n[日志已截断：输出超过 10MB 上限]\n", "")
			}
			return
		}
		totalLogged.Add(int64(len(out)))
		if isErr {
			if logErr := history.AppendLogToFile("", out); logErr != nil {
				logger.Info("追加stderr日志失败: %v", logErr)
			}
		} else {
			if logErr := history.AppendLogToFile(out, ""); logErr != nil {
				logger.Info("追加stdout日志失败: %v", logErr)
			}
		}
	}

	// 按固定缓冲区流式读取，避免 bufio.Scanner 的 64KB 单行上限和全量内存缓冲；
	// 保留少量跨块重叠尾部，避免关键字恰好被 4KB 边界截断。
	const overlapBytes = 64
	readPipe := func(r io.Reader, isErr bool) {
		buf := make([]byte, 4096)
		var tail string
		for {
			n, readErr := r.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				window := tail + chunk
				if !hasSuccessMarker.Load() && strings.Contains(window, "数据同步完成") {
					hasSuccessMarker.Store(true)
				}
				if !hasErrorMarker.Load() {
					lower := strings.ToLower(window)
					if strings.Contains(lower, "error") ||
						strings.Contains(lower, "exception") ||
						strings.Contains(lower, "失败") {
						hasErrorMarker.Store(true)
					}
				}
				if len(window) > overlapBytes {
					tail = window[len(window)-overlapBytes:]
				} else {
					tail = window
				}
				appendDataXChunk(isErr, chunk)
			}
			if readErr != nil {
				break
			}
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		readPipe(stdout, false)
	}()
	go func() {
		defer wg.Done()
		readPipe(stderr, true)
	}()

	// 按 Go os/exec 约定：先等待两个管道读取完毕，再调用 cmd.Wait()，避免尾部输出被截断。
	wg.Wait()
	waitErr := cmd.Wait()
	close(cmdDone)

	// 写入任务完成信息
	completionMsg := "\n=== 任务执行完成 ===\n"
	if logErr := history.AppendLogToFile(completionMsg, ""); logErr != nil {
		logger.Info("追加完成信息失败: %v", logErr)
	}

	// 超时或手动停止优先判定为失败
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		history.Status = 0
		if logErr := history.AppendLogToFile("", "DataX任务执行超时，已终止进程组"); logErr != nil {
			logger.Info("追加超时状态失败: %v", logErr)
		}
	case errors.Is(ctx.Err(), context.Canceled):
		history.Status = 0
		if logErr := history.AppendLogToFile("", "DataX任务已被手动停止，已终止进程组"); logErr != nil {
			logger.Info("追加停止状态失败: %v", logErr)
		}
	case hasSuccessMarker.Load():
		history.Status = 1
		if logErr := history.AppendLogToFile("", "任务执行成功"); logErr != nil {
			logger.Info("追加成功状态失败: %v", logErr)
		}
	case waitErr != nil:
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("执行DataX任务失败: %v", waitErr)); logErr != nil {
			logger.Info("追加错误状态失败: %v", logErr)
		}
	case hasErrorMarker.Load():
		history.Status = 0
		if logErr := history.AppendLogToFile("", "执行DataX任务失败，输出中包含错误信息"); logErr != nil {
			logger.Info("追加错误状态失败: %v", logErr)
		}
	default:
		history.Status = 1
		if logErr := history.AppendLogToFile("", "任务执行完成"); logErr != nil {
			logger.Info("追加完成状态失败: %v", logErr)
		}
	}
}

// cgnatRange 运营商级 NAT / 共享地址段（100.64.0.0/10），
// net.IP.IsPrivate 不包含该网段，但云厂商内网（如 100.100.100.200）会使用。
var cgnatRange = mustParseCIDR("100.64.0.0/10")

func mustParseCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

// isBlockedIP 判断地址是否属于禁止访问的保留/内网范围。
func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	return cgnatRange.Contains(ip)
}

// 云元数据服务常用主机名，即使 DNS 解析结果异常也直接拒绝。
var blockedHostnames = map[string]bool{
	"metadata":                 true,
	"metadata.google.internal": true,
	"metadata.goog":            true,
	"instance-data":            true,
}

// hostAllowedByConfig 按 job.http.allowed_hosts 校验主机名。
// 支持精确主机名、CIDR（主机为 IP 时）与 *.example.com 通配（不匹配裸域）。
func hostAllowedByConfig(host string) bool {
	list := config.GlobalConfig.Job.HTTP.AllowedHosts
	if len(list) == 0 {
		return true
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if ip := net.ParseIP(host); ip != nil {
		for _, raw := range list {
			if _, cidr, err := net.ParseCIDR(strings.TrimSpace(raw)); err == nil && cidr.Contains(ip) {
				return true
			}
		}
	}
	for _, raw := range list {
		entry := strings.ToLower(strings.TrimSpace(raw))
		if entry == "" {
			continue
		}
		if strings.HasPrefix(entry, "*.") {
			suffix := entry[1:] // ".example.com"
			if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
				return true
			}
			continue
		}
		if host == entry {
			return true
		}
	}
	return false
}

// validateOutboundURL 校验 HTTP 任务目标，防止 SSRF：
// 仅允许 http/https，默认拒绝 loopback/私网/link-local/云元数据地址。
func validateOutboundURL(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("URL 格式错误: %v", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("仅允许 http/https 协议，当前为 %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return errors.New("URL 缺少主机名")
	}
	if !hostAllowedByConfig(host) {
		return fmt.Errorf("主机 %s 不在允许的白名单中", host)
	}
	lowerHost := strings.ToLower(strings.TrimSuffix(host, "."))
	if blockedHostnames[lowerHost] {
		return fmt.Errorf("禁止访问云元数据主机: %s", host)
	}
	if config.GlobalConfig.Job.HTTP.AllowPrivateNetworks {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil {
		if isBlockedIP(ip) {
			return fmt.Errorf("禁止访问内网/保留地址: %s", ip)
		}
		return nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(lookupCtx, host)
	if err != nil {
		return fmt.Errorf("解析主机失败: %v", err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("主机 %s 无可用地址", host)
	}
	for _, addr := range ips {
		if isBlockedIP(addr.IP) {
			return fmt.Errorf("禁止访问内网/保留地址: %s -> %s", host, addr.IP)
		}
	}
	return nil
}

// newSafeHTTPClient 构建带强制超时、内网地址拦截与重定向校验的 HTTP 客户端。
func newSafeHTTPClient(jobTimeoutSeconds int) *http.Client {
	httpCfg := config.GlobalConfig.Job.HTTP
	timeout := httpCfg.EffectiveTimeout()
	if jobTimeoutSeconds > 0 {
		if d := time.Duration(jobTimeoutSeconds) * time.Second; d < timeout {
			timeout = d
		}
	}

	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			if httpCfg.AllowPrivateNetworks {
				return nil
			}
			// 在真正拨号（DNS 解析之后）再次校验，防止 DNS Rebinding
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip := net.ParseIP(host)
			if ip == nil {
				return fmt.Errorf("无法解析目标地址: %s", address)
			}
			if isBlockedIP(ip) {
				return fmt.Errorf("禁止访问内网/保留地址: %s", ip)
			}
			return nil
		},
	}

	transport := &http.Transport{
		// 显式禁用代理，避免通过代理绕过目标地址校验
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: time.Second,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("重定向次数过多")
			}
			return validateOutboundURL(req.Context(), req.URL.String())
		},
	}
}
