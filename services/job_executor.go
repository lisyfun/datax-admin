package services

import (
	"bufio"
	"bytes"
	"context"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/utils/logger"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

var (
	// 单次 Shell 执行捕获的日志上限（默认 10MB，测试中可覆盖）
	shellMaxLogBytes int64 = 10 << 20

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

	// 执行期纵深防御：再次校验高危命令、解释器与危险环境变量
	if err := ValidateShellParams(&shellParams); err != nil {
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
		history.Error = fmt.Sprintf("解析HTTP参数失败: %v", err)
		return
	}

	ctx := parent
	if job.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(parent, time.Duration(job.Timeout)*time.Second)
		defer cancel()
	}

	// 创建HTTP请求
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

	// 超时由 context 控制，避免 0 值导致立即超时
	client := &http.Client{}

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

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("读取HTTP响应失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 检查状态码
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
			if logErr := history.WriteLogToFile(string(body), fmt.Sprintf("HTTP响应状态码不符合预期: %d", resp.StatusCode)); logErr != nil {
				logger.Info("写入日志文件失败: %v", logErr)
			}
			return
		}
	}

	history.Status = 1
	if logErr := history.WriteLogToFile(string(body), ""); logErr != nil {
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
			paramLog.WriteString(fmt.Sprintf("  %s -> %s\n", placeholder, value))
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

	// 获取当前工作目录
	currentDir, err := os.Getwd()
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("获取当前工作目录失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 在当前目录下创建临时文件
	tmpFile, err := os.CreateTemp(currentDir, "datax-*.json")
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

	// 准备命令
	// #nosec G204 -- 可执行文件来自服务端配置 datax.bin，参数为内部生成的临时 job 文件
	cmd := exec.CommandContext(ctx, config.GlobalConfig.DataX.Bin, "-job", tmpFileName)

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

	// 启动命令
	if err = cmd.Start(); err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("启动DataX命令失败: %v", err)); logErr != nil {
			logger.Info("追加日志文件失败: %v", logErr)
		}
		return
	}

	// 用于收集所有输出的缓冲区
	var fullOutput strings.Builder

	// 创建goroutine来实时读取stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			fullOutput.WriteString(line + "\n")
			// 实时追加日志
			if logErr := history.AppendLogToFile(line+"\n", ""); logErr != nil {
				logger.Info("追加stdout日志失败: %v", logErr)
			}
		}
	}()

	// 创建goroutine来实时读取stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			fullOutput.WriteString(line + "\n")
			// 实时追加日志
			if logErr := history.AppendLogToFile("", line+"\n"); logErr != nil {
				logger.Info("追加stderr日志失败: %v", logErr)
			}
		}
	}()

	// 等待命令完成
	err = cmd.Wait()

	// 获取完整输出用于状态判断
	fullOutputStr := fullOutput.String()

	// 写入任务完成信息
	completionMsg := "\n=== 任务执行完成 ===\n"
	if logErr := history.AppendLogToFile(completionMsg, ""); logErr != nil {
		logger.Info("追加完成信息失败: %v", logErr)
	}

	// 检查所有输出中是否包含成功完成的标志（同时检查stdout和stderr）
	if strings.Contains(fullOutputStr, "数据同步完成") {
		history.Status = 1
		if logErr := history.AppendLogToFile("", "任务执行成功"); logErr != nil {
			logger.Info("追加成功状态失败: %v", logErr)
		}
	} else if err != nil {
		history.Status = 0
		if logErr := history.AppendLogToFile("", fmt.Sprintf("执行DataX任务失败: %v", err)); logErr != nil {
			logger.Info("追加错误状态失败: %v", logErr)
		}
	} else {
		// 如果没有明确的成功标志，也没有执行错误，则检查是否有错误关键字
		fullOutputLower := strings.ToLower(fullOutputStr)
		isError := strings.Contains(fullOutputLower, "error") ||
			strings.Contains(fullOutputLower, "exception") ||
			strings.Contains(fullOutputLower, "失败")

		if isError {
			history.Status = 0
			if logErr := history.AppendLogToFile("", "执行DataX任务失败，输出中包含错误信息"); logErr != nil {
				logger.Info("追加错误状态失败: %v", logErr)
			}
		} else {
			history.Status = 1
			if logErr := history.AppendLogToFile("", "任务执行完成"); logErr != nil {
				logger.Info("追加完成状态失败: %v", logErr)
			}
		}
	}
}
