package controllers

import (
	"context"
	"datax-admin/config"
	"datax-admin/services"
	"datax-admin/types"
	"datax-admin/utils/logger"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const maxTerminalWSReadLimit = 64 * 1024 // 64KB，防止恶意外发超大 WebSocket 帧触发 OOM

type activeTerminalSession struct {
	closeFn func()
}

// TerminalController 终端控制器
type TerminalController struct {
	terminalService *services.TerminalService
	chunkUploads    *services.ChunkUploadManager
	getTerminalByID func(uint) (*types.TerminalInfo, error)
	newSFTPClient   func(*types.TerminalInfo) (*services.SSHClient, error)
	sessionsMu      sync.Mutex
	sessions        map[uint]map[*activeTerminalSession]struct{}
}

// NewTerminalController 创建终端控制器
func NewTerminalController() *TerminalController {
	terminalService := services.NewTerminalService()
	return &TerminalController{
		terminalService: terminalService,
		chunkUploads:    services.NewChunkUploadManager(services.DefaultChunkUploadIdleTTL, services.DefaultChunkUploadCleanupInterval),
		getTerminalByID: terminalService.GetTerminalByID,
		newSFTPClient: func(terminal *types.TerminalInfo) (*services.SSHClient, error) {
			return services.NewSFTPClientWithAuth(
				terminal.Host,
				terminal.Port,
				terminal.Username,
				terminal.AuthType,
				terminal.Password,
				terminal.KeyFile,
				terminal.KeyPassphrase,
			)
		},
		sessions: make(map[uint]map[*activeTerminalSession]struct{}),
	}
}

func (c *TerminalController) registerSession(terminalID uint, sess *activeTerminalSession) {
	c.sessionsMu.Lock()
	defer c.sessionsMu.Unlock()
	if c.sessions == nil {
		c.sessions = make(map[uint]map[*activeTerminalSession]struct{})
	}
	if c.sessions[terminalID] == nil {
		c.sessions[terminalID] = make(map[*activeTerminalSession]struct{})
	}
	c.sessions[terminalID][sess] = struct{}{}
}

// unregisterSession 移除会话并返回该终端是否已无其它活跃会话。
func (c *TerminalController) unregisterSession(terminalID uint, sess *activeTerminalSession) bool {
	c.sessionsMu.Lock()
	defer c.sessionsMu.Unlock()
	set := c.sessions[terminalID]
	if set == nil {
		return true
	}
	delete(set, sess)
	if len(set) == 0 {
		delete(c.sessions, terminalID)
		return true
	}
	return false
}

// closeTerminalSessions 主动关闭指定终端的全部活跃 WebSocket/SSH 会话。
func (c *TerminalController) closeTerminalSessions(terminalID uint) {
	c.sessionsMu.Lock()
	set := c.sessions[terminalID]
	delete(c.sessions, terminalID)
	var list []*activeTerminalSession
	for sess := range set {
		list = append(list, sess)
	}
	c.sessionsMu.Unlock()

	for _, sess := range list {
		if sess.closeFn != nil {
			sess.closeFn()
		}
	}
}

// CreateTerminal 创建终端
func (c *TerminalController) CreateTerminal(ctx *gin.Context) {
	var req types.CreateTerminalRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	if err := c.terminalService.CreateTerminal(&req); err != nil {
		respondError(ctx, http.StatusBadRequest, "创建终端失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "创建成功"})
}

// UpdateTerminal 更新终端
func (c *TerminalController) UpdateTerminal(ctx *gin.Context) {
	var req types.UpdateTerminalRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	if err := c.terminalService.UpdateTerminal(uint(id), &req); err != nil {
		respondError(ctx, http.StatusBadRequest, "更新终端失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteTerminal 删除终端
func (c *TerminalController) DeleteTerminal(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	if err := c.terminalService.DeleteTerminal(uint(id)); err != nil {
		respondError(ctx, http.StatusBadRequest, "删除终端失败", err)
		return
	}
	c.closeTerminalSessions(uint(id))
	if c.chunkUploads != nil {
		c.chunkUploads.AbortByTerminal(uint(id))
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// GetTerminalList 获取终端列表
func (c *TerminalController) GetTerminalList(ctx *gin.Context) {
	var req types.TerminalListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	resp, err := c.terminalService.GetTerminalList(&req)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取终端列表失败", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// UpdateTerminalStatus 更新终端状态
func (c *TerminalController) UpdateTerminalStatus(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=online offline"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	if err := c.terminalService.UpdateTerminalStatus(uint(id), req.Status); err != nil {
		respondError(ctx, http.StatusBadRequest, "状态更新失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "状态更新成功"})
}

// GetTerminalByID 获取终端详情
func (c *TerminalController) GetTerminalByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	terminal, err := c.terminalService.GetTerminalByID(uint(id))
	if err != nil {
		respondError(ctx, http.StatusBadRequest, "终端不存在", err)
		return
	}

	ctx.JSON(http.StatusOK, terminal)
}

// ConnectTerminal WebSocket终端连接处理
func (c *TerminalController) ConnectTerminal(ctx *gin.Context) {
	logger.Info("收到终端连接请求")

	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		logger.Error("无效的终端ID: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	terminal, err := c.terminalService.GetTerminalByID(uint(id))
	if err != nil {
		logger.Error("获取终端信息失败: %v", err)
		respondError(ctx, http.StatusBadRequest, "终端不存在", err)
		return
	}

	// 按认证类型校验凭据，密钥认证不再要求密码
	if msg := validateTerminalCredentials(terminal); msg != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return isAllowedWebSocketOrigin(r)
		},
		HandshakeTimeout: 10 * time.Second,
		ReadBufferSize:   1024,
		WriteBufferSize:  1024,
	}

	ws, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		logger.Error("WebSocket升级失败: %v", err)
		return
	}
	defer ws.Close()
	ws.SetReadLimit(maxTerminalWSReadLimit)

	// gorilla/websocket 不允许并发写，所有写操作必须串行化
	var writeMu sync.Mutex
	const writeWait = 10 * time.Second
	writeJSON := func(v any) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = ws.SetWriteDeadline(time.Now().Add(writeWait))
		return ws.WriteJSON(v)
	}

	logger.Info("正在创建SSH连接, Host: %s, Port: %d", terminal.Host, terminal.Port)
	sshClient, err := services.NewSSHClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		// SSH 连接错误可能包含主机、端口等内部信息，只记录到服务端日志
		logger.Error("SSH连接失败: %v", err)
		_ = writeJSON(map[string]any{"type": "error", "data": "SSH 连接失败，请检查主机、端口与凭据"})
		return
	}
	defer sshClient.Close()

	done := make(chan struct{})
	var closeOnce sync.Once
	closeDone := func() { closeOnce.Do(func() { close(done) }) }

	activeSess := &activeTerminalSession{
		closeFn: func() {
			closeDone()
			_ = sshClient.Close()
			_ = ws.Close()
		},
	}
	c.registerSession(uint(id), activeSess)

	if err := c.terminalService.UpdateTerminalStatus(uint(id), "online"); err != nil {
		c.unregisterSession(uint(id), activeSess)
		logger.Error("更新终端状态失败: %v", err)
		_ = writeJSON(map[string]any{"type": "error", "data": "更新终端状态失败"})
		return
	}
	defer func() {
		if c.unregisterSession(uint(id), activeSess) {
			if err := c.terminalService.UpdateTerminalStatus(uint(id), "offline"); err != nil {
				logger.Error("更新终端状态失败: %v", err)
			}
		}
	}()

	logger.Info("终端连接成功, 开始数据传输, ID: %d", id)

	const (
		pongWait   = 60 * time.Second
		pingPeriod = 30 * time.Second
	)

	ws.SetPongHandler(func(string) error {
		_ = ws.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	// SSH keep-alive
	sshKeepAlive, sshKAChan := sshClient.KeepAlive()
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				sshKeepAlive()
			case <-sshKAChan:
				closeDone()
				return
			case <-done:
				return
			}
		}
	}()

	// SSH -> WebSocket
	go func() {
		defer closeDone()
		buf := make([]byte, 4096)
		for {
			n, readErr := sshClient.Read(buf)
			if n > 0 {
				if writeErr := writeJSON(map[string]any{"type": "output", "data": string(buf[:n])}); writeErr != nil {
					logger.Error("发送WebSocket数据失败: %v", writeErr)
					return
				}
			}
			if readErr != nil {
				if readErr != io.EOF {
					logger.Error("读取SSH数据失败: %v", readErr)
					_ = writeJSON(map[string]any{"type": "error", "data": readErr.Error()})
				}
				return
			}
		}
	}()

	// WebSocket -> SSH
	go func() {
		defer closeDone()
		for {
			var msg struct {
				Type string `json:"type"`
				Data string `json:"data"`
			}
			_ = ws.SetReadDeadline(time.Now().Add(pongWait))
			if readErr := ws.ReadJSON(&msg); readErr != nil {
				if websocket.IsUnexpectedCloseError(readErr, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseAbnormalClosure) {
					logger.Error("读取WebSocket数据失败: %v", readErr)
				} else {
					logger.Info("WebSocket连接已关闭: %v", readErr)
				}
				return
			}

			switch msg.Type {
			case "input":
				if _, writeErr := sshClient.Write([]byte(msg.Data)); writeErr != nil {
					logger.Error("写入SSH数据失败: %v", writeErr)
					_ = writeJSON(map[string]any{"type": "error", "data": writeErr.Error()})
					return
				}
			case "resize":
				var resize struct {
					Cols int `json:"cols"`
					Rows int `json:"rows"`
				}
				if err := json.Unmarshal([]byte(msg.Data), &resize); err == nil {
					if err := sshClient.ResizeTerminal(resize.Cols, resize.Rows); err != nil {
						logger.Error("调整终端大小失败: %v", err)
					}
				}
			}
		}
	}()

	// WebSocket ping
	go func() {
		ticker := time.NewTicker(pingPeriod)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				writeMu.Lock()
				_ = ws.SetWriteDeadline(time.Now().Add(writeWait))
				err := ws.WriteMessage(websocket.PingMessage, nil)
				writeMu.Unlock()
				if err != nil {
					closeDone()
					return
				}
			case <-done:
				return
			}
		}
	}()

	<-done
}

// isAllowedWebSocketOrigin 校验 WebSocket 握手来源，防止跨站 WebSocket 劫持。
// 非浏览器客户端通常不发送 Origin，此时依赖 Session 认证。
func isAllowedWebSocketOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	for _, allowed := range config.GlobalConfig.Server.AllowedOrigins {
		if strings.EqualFold(allowed, origin) {
			return true
		}
		if a, err := url.Parse(allowed); err == nil &&
			strings.EqualFold(a.Scheme, u.Scheme) && strings.EqualFold(a.Host, u.Host) {
			return true
		}
	}
	return false
}

// validateTerminalCredentials 按认证类型校验终端凭据是否已配置。
func validateTerminalCredentials(terminal *types.TerminalInfo) string {
	if terminal == nil {
		return "终端不存在"
	}
	if terminal.AuthType == "key" {
		if terminal.KeyFile == "" {
			return "终端密钥未设置"
		}
		return ""
	}
	if terminal.Password == "" {
		return "终端密码未设置"
	}
	return ""
}

// sanitizeUploadFilename 规范化上传文件名，兼容 Windows 反斜杠路径并拦截目录穿越与非法字符。
func sanitizeUploadFilename(filename string) (string, bool) {
	normalized := strings.ReplaceAll(filename, "\\", "/")
	name := path.Base(normalized)
	if name == "" || name == "." || name == ".." || name == "/" || strings.ContainsRune(name, 0) {
		return "", false
	}
	return name, true
}

// mapSFTPUploadError 将 SFTP 上传错误映射为安全且准确的 HTTP 状态码与业务提示文案。
func mapSFTPUploadError(err error) (int, string) {
	switch {
	case errors.Is(err, os.ErrPermission):
		return http.StatusForbidden, "远端目录无写入权限"
	case errors.Is(err, syscall.ENOTDIR), errors.Is(err, syscall.EISDIR):
		return http.StatusBadRequest, "目标上传路径无效"
	default:
		return http.StatusInternalServerError, "文件上传失败"
	}
}

// mapSFTPDownloadError 将 SFTP 下载预校验错误映射为安全且准确的 HTTP 状态码与业务提示文案。
func mapSFTPDownloadError(err error, maxDownloadBytes int64) (int, string) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return http.StatusNotFound, "远端文件不存在"
	case errors.Is(err, os.ErrPermission):
		return http.StatusForbidden, "无权限读取远端文件"
	case errors.Is(err, services.ErrRemoteNotRegularFile):
		return http.StatusBadRequest, "仅支持下载普通文件"
	case errors.Is(err, services.ErrRemoteFileTooLarge):
		if maxDownloadBytes <= 0 {
			maxDownloadBytes = 100 << 20
		}
		return http.StatusRequestEntityTooLarge, fmt.Sprintf("文件大小超过下载限制(%dMB)", maxDownloadBytes/(1024*1024))
	default:
		return http.StatusInternalServerError, "文件下载失败"
	}
}

// mapSFTPListError 将 SFTP 目录读取错误映射为安全且准确的 HTTP 状态码与业务提示文案。
func mapSFTPListError(err error) (int, string) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return http.StatusNotFound, "远端目录不存在"
	case errors.Is(err, os.ErrPermission):
		return http.StatusForbidden, "无权限访问远端目录"
	case errors.Is(err, syscall.ENOTDIR):
		return http.StatusBadRequest, "目标路径不是目录"
	default:
		return http.StatusInternalServerError, "获取文件列表失败"
	}
}

// UploadFiles 上传文件到终端
func (c *TerminalController) UploadFiles(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	// 获取终端信息
	terminal, err := c.terminalService.GetTerminalByID(uint(terminalID))
	if err != nil {
		respondError(ctx, http.StatusNotFound, "终端不存在", err)
		return
	}
	if msg := validateTerminalCredentials(terminal); msg != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	// 设置最大文件大小限制（未配置时使用安全默认值，避免 0 导致全部拒绝）
	maxFileSize := config.GlobalConfig.Server.EffectiveMaxUploadBytes()

	// 先解析 multipart 表单（确保 MaxBytesError 不会被 PostForm 吞掉，并统一释放临时文件）
	form, err := ctx.MultipartForm()
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			respondError(ctx, http.StatusRequestEntityTooLarge,
				fmt.Sprintf("上传文件大小超过限制(%dMB)", maxFileSize/(1024*1024)), err)
			return
		}
		respondError(ctx, http.StatusBadRequest, "无效的文件上传请求", err)
		return
	}
	defer func() {
		_ = form.RemoveAll()
	}()

	// 获取上传路径
	uploadPath := ""
	if paths := form.Value["path"]; len(paths) > 0 {
		uploadPath = strings.TrimSpace(paths[0])
	}
	if uploadPath == "" {
		uploadPath = "/tmp"
	}

	files := form.File["files"]
	if len(files) == 0 {
		files = form.File["file"]
	}
	if len(files) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "未选择文件"})
		return
	}

	// 建立 SFTP 连接前先校验所有文件大小与文件名
	safeNames := make([]string, len(files))
	for i, file := range files {
		if file.Size > maxFileSize {
			ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": fmt.Sprintf("文件大小超过限制(%dMB)", maxFileSize/(1024*1024)),
			})
			return
		}
		safeName, ok := sanitizeUploadFilename(file.Filename)
		if !ok {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件名"})
			return
		}
		safeNames[i] = safeName
	}

	// 记录开始时间
	startTime := time.Now()
	logger.Info("开始处理文件上传请求，终端ID: %d, 文件数量: %d", terminalID, len(files))

	// 创建 SFTP 客户端（仅文件传输，无需申请 PTY 或启动交互式 Shell）
	if err := ctx.Request.Context().Err(); err != nil {
		logger.Info("客户端已取消文件上传，终端ID: %d: %v", terminalID, err)
		return
	}
	sshStart := time.Now()
	sshClient, err := services.NewSFTPClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "SSH连接失败，请检查主机、端口与凭据", err)
		return
	}
	defer sshClient.Close()
	// 监听 HTTP 请求取消：客户端断开/刷新时立即关闭底层 SFTP/SSH 连接，
	// 避免已中断的上传继续在后台长时间占用资源；SSHClient.Close 内部由 sync.Once 保证并发安全。
	stopCancelWatch := context.AfterFunc(ctx.Request.Context(), func() {
		_ = sshClient.Close()
	})
	defer stopCancelWatch()
	logger.Info("SFTP连接建立耗时: %v", time.Since(sshStart))

	resolvedUploadDir, err := sshClient.ResolveRemotePath(uploadPath)
	if err != nil {
		if ctx.Request.Context().Err() != nil {
			logger.Info("客户端已取消文件上传，终端ID: %d: %v", terminalID, ctx.Request.Context().Err())
			return
		}
		respondError(ctx, http.StatusInternalServerError, "解析远端上传路径失败", err)
		return
	}

	// 逐个流式上传文件到远端（避免二次落地本地临时文件）
	for i, file := range files {
		if err := ctx.Request.Context().Err(); err != nil {
			logger.Info("客户端已取消文件上传，终端ID: %d: %v", terminalID, err)
			return
		}
		fileStart := time.Now()
		destPath := path.Join(resolvedUploadDir, safeNames[i])

		src, openErr := file.Open()
		if openErr != nil {
			respondError(ctx, http.StatusInternalServerError, "读取上传文件失败", openErr)
			return
		}

		uploadErr := sshClient.UploadReader(src, destPath)
		_ = src.Close()
		if uploadErr != nil {
			if ctx.Request.Context().Err() != nil {
				logger.Info("客户端已取消文件上传，终端ID: %d, 文件: %s: %v", terminalID, safeNames[i], ctx.Request.Context().Err())
				return
			}
			status, msg := mapSFTPUploadError(uploadErr)
			respondError(ctx, status, msg, uploadErr)
			return
		}
		logger.Info("文件 [%s] (大小: %d) SFTP上传耗时: %v", safeNames[i], file.Size, time.Since(fileStart))
	}

	totalDuration := time.Since(startTime)
	logger.Info("所有文件上传完成，总耗时: %v", totalDuration)
	ctx.JSON(http.StatusOK, gin.H{
		"message":  "文件上传成功",
		"duration": totalDuration.String(),
	})
}

// DisconnectTerminal 断开终端连接
func (c *TerminalController) DisconnectTerminal(ctx *gin.Context) {
	// 获取终端ID
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	// 关闭该终端的所有活跃 WebSocket/SSH 会话
	c.closeTerminalSessions(uint(id))

	// 更新终端状态为离线
	if err := c.terminalService.UpdateTerminalStatus(uint(id), "offline"); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "更新终端状态失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "终端已断开连接"})
}

// formatContentDisposition 生成符合 RFC 6266 / RFC 5987 的附件下载响应头，避免非法引号或反斜杠转义。
func formatContentDisposition(filePath string) string {
	filename := path.Base(strings.ReplaceAll(filePath, "\\", "/"))
	encoded := url.PathEscape(filename)
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, encoded, encoded)
}

// DownloadFile 从终端下载文件
func (c *TerminalController) DownloadFile(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	filePath := strings.TrimSpace(ctx.Query("path"))
	if filePath == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "文件路径不能为空"})
		return
	}

	terminal, err := c.terminalService.GetTerminalByID(uint(id))
	if err != nil {
		respondError(ctx, http.StatusNotFound, "终端不存在", err)
		return
	}
	if msg := validateTerminalCredentials(terminal); msg != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	sshClient, err := services.NewSFTPClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "SSH连接失败，请检查主机、端口与凭据", err)
		return
	}
	defer sshClient.Close()

	// 预校验并打开远端文件（在写入任何下载响应头之前完成校验，确保错误返回标准 JSON）
	srcFile, resolvedPath, fileSize, maxBytes, err := sshClient.OpenFileForDownload(filePath)
	if err != nil {
		status, msg := mapSFTPDownloadError(err, config.GlobalConfig.Server.EffectiveMaxUploadBytes())
		respondError(ctx, status, msg, err)
		return
	}
	defer srcFile.Close()

	// 设置响应头（含准确 Content-Length 供前端展示下载进度）
	ctx.Header("Content-Description", "File Transfer")
	ctx.Header("Content-Transfer-Encoding", "binary")
	ctx.Header("Content-Disposition", formatContentDisposition(resolvedPath))
	ctx.Header("Content-Type", "application/octet-stream")
	ctx.Header("Content-Length", strconv.FormatInt(fileSize, 10))
	ctx.Header("Cache-Control", "no-cache")
	ctx.Status(http.StatusOK)

	if _, copyErr := services.CopyStreamWithLimit(ctx.Writer, srcFile, 32*1024, maxBytes, fileSize, nil); copyErr != nil {
		// 响应头已发送，仅记录服务端日志
		logRequestError(ctx, copyErr)
	}
}

// GetFileList 获取终端文件列表
func (c *TerminalController) GetFileList(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	// 获取目录路径
	dirPath := strings.TrimSpace(ctx.Query("path"))
	if dirPath == "" {
		dirPath = "."
	}

	// 获取分页参数
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "100"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 100
	}

	// 获取终端信息
	terminal, err := c.terminalService.GetTerminalByID(uint(terminalID))
	if err != nil {
		respondError(ctx, http.StatusNotFound, "终端不存在", err)
		return
	}
	if msg := validateTerminalCredentials(terminal); msg != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	// 创建 SFTP 客户端（仅列出目录，无需 PTY/Shell）
	sshClient, err := services.NewSFTPClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "SSH连接失败，请检查主机、端口与凭据", err)
		return
	}
	defer sshClient.Close()

	// 获取文件列表与解析后的远端绝对路径
	fileList, resolvedPath, err := sshClient.GetFileListWithPath(dirPath)
	if err != nil {
		status, msg := mapSFTPListError(err)
		respondError(ctx, status, msg, err)
		return
	}

	// 计算分页
	total := len(fileList)
	start := (page - 1) * pageSize
	end := start + pageSize

	// 确保索引不越界
	if start >= total {
		start = total
	}
	if end > total {
		end = total
	}

	// 获取当前页的数据
	var pagedFileList []services.FileInfo
	if start < total {
		pagedFileList = fileList[start:end]
	} else {
		pagedFileList = []services.FileInfo{}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":        pagedFileList,
		"total":       total,
		"page":        page,
		"pageSize":    pageSize,
		"hasMore":     end < total,
		"currentPath": resolvedPath,
	})
}

type initChunkUploadRequest struct {
	Path      string `json:"path"`
	Filename  string `json:"filename" binding:"required"`
	Size      int64  `json:"size"`
	ChunkSize int64  `json:"chunkSize"`
}

type completeChunkUploadRequest struct {
	UploadID string `json:"uploadId" binding:"required"`
}

// InitChunkUpload 初始化零拷贝流式分片上传会话
func (c *TerminalController) InitChunkUpload(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	var req initChunkUploadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	if req.Size < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "文件大小无效"})
		return
	}
	maxFileSize := config.GlobalConfig.Server.EffectiveMaxUploadBytes()
	if req.Size > maxFileSize {
		ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": fmt.Sprintf("文件大小超过限制(%dMB)", maxFileSize/(1024*1024)),
		})
		return
	}

	safeName, ok := sanitizeUploadFilename(req.Filename)
	if !ok {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件名"})
		return
	}

	uploadPath := strings.TrimSpace(req.Path)
	if uploadPath == "" {
		uploadPath = "/tmp"
	}

	terminal, err := c.getTerminalByID(uint(terminalID))
	if err != nil {
		respondError(ctx, http.StatusNotFound, "终端不存在", err)
		return
	}
	if msg := validateTerminalCredentials(terminal); msg != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	if err := ctx.Request.Context().Err(); err != nil {
		logger.Info("客户端已取消分片上传初始化，终端ID: %d: %v", terminalID, err)
		return
	}

	sshClient, err := c.newSFTPClient(terminal)
	if err != nil {
		if ctx.Request.Context().Err() != nil {
			logger.Info("客户端已取消分片上传初始化，终端ID: %d: %v", terminalID, ctx.Request.Context().Err())
			return
		}
		respondError(ctx, http.StatusInternalServerError, "SSH连接失败，请检查主机、端口与凭据", err)
		return
	}
	if err := ctx.Request.Context().Err(); err != nil {
		_ = sshClient.Close()
		logger.Info("客户端已取消分片上传初始化，终端ID: %d: %v", terminalID, err)
		return
	}

	userID := ctx.GetUint("userID")
	res, err := c.chunkUploads.Init(sshClient, uint(terminalID), userID, uploadPath, safeName, req.Size, req.ChunkSize)
	if err != nil {
		if ctx.Request.Context().Err() != nil {
			logger.Info("客户端已取消分片上传初始化，终端ID: %d: %v", terminalID, ctx.Request.Context().Err())
			return
		}
		status, msg := mapSFTPUploadError(err)
		respondError(ctx, status, msg, err)
		return
	}
	if err := ctx.Request.Context().Err(); err != nil {
		_ = c.chunkUploads.Abort(res.UploadID, uint(terminalID), userID)
		logger.Info("客户端已取消分片上传初始化，终端ID: %d, 会话: %s: %v", terminalID, res.UploadID, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"uploadId":   res.UploadID,
		"chunkSize":  res.ChunkSize,
		"remotePath": res.RemotePath,
	})
}

// UploadChunk 接收原始二进制分片并直接流式写入远端 SFTP 文件（无本地临时文件拷贝）
func (c *TerminalController) UploadChunk(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	uploadID := strings.TrimSpace(ctx.Query("uploadId"))
	if uploadID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "缺少上传会话ID"})
		return
	}

	offsetStr := strings.TrimSpace(ctx.Query("offset"))
	offset, err := strconv.ParseInt(offsetStr, 10, 64)
	if err != nil || offset < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的分片偏移量"})
		return
	}

	userID := ctx.GetUint("userID")
	written, totalSize, err := c.chunkUploads.WriteChunk(
		ctx.Request.Context(),
		uploadID,
		uint(terminalID),
		userID,
		offset,
		ctx.Request.Body,
		ctx.Request.ContentLength,
	)
	if err != nil {
		if ctx.Request.Context().Err() != nil {
			logger.Info("客户端已取消分片上传，终端ID: %d, 会话: %s: %v", terminalID, uploadID, ctx.Request.Context().Err())
			return
		}
		switch {
		case errors.Is(err, services.ErrUploadSessionNotFound):
			respondError(ctx, http.StatusNotFound, "上传会话不存在或已过期", err)
		case errors.Is(err, services.ErrUploadSessionForbidden):
			respondError(ctx, http.StatusForbidden, "无权操作该上传会话", err)
		case errors.Is(err, services.ErrUploadOffsetMismatch):
			respondError(ctx, http.StatusConflict, "分片偏移量不匹配", err)
		case errors.Is(err, services.ErrUploadChunkTooLarge):
			respondError(ctx, http.StatusRequestEntityTooLarge, "分片大小超过允许上限", err)
		case errors.Is(err, services.ErrUploadChunkIncomplete):
			respondError(ctx, http.StatusBadRequest, "分片数据不完整，请重试", err)
		default:
			status, msg := mapSFTPUploadError(err)
			respondError(ctx, status, msg, err)
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"uploadId":  uploadID,
		"written":   written,
		"totalSize": totalSize,
	})
}

// CompleteChunkUpload 完成分片上传并原子重命名远端临时文件
func (c *TerminalController) CompleteChunkUpload(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	var req completeChunkUploadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}
	uploadID := strings.TrimSpace(req.UploadID)
	if uploadID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "缺少上传会话ID"})
		return
	}

	userID := ctx.GetUint("userID")
	res, err := c.chunkUploads.Complete(uploadID, uint(terminalID), userID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUploadSessionNotFound):
			respondError(ctx, http.StatusNotFound, "上传会话不存在或已过期", err)
		case errors.Is(err, services.ErrUploadSessionForbidden):
			respondError(ctx, http.StatusForbidden, "无权操作该上传会话", err)
		case errors.Is(err, services.ErrUploadInProgress):
			respondError(ctx, http.StatusConflict, "仍有分片正在上传，请稍后完成", err)
		case errors.Is(err, services.ErrUploadSizeMismatch):
			respondError(ctx, http.StatusBadRequest, "已上传字节数与文件总大小不一致", err)
		default:
			status, msg := mapSFTPUploadError(err)
			respondError(ctx, status, msg, err)
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":    "文件上传成功",
		"remotePath": res.RemotePath,
		"size":       res.Size,
		"duration":   res.Duration.String(),
	})
}

// AbortChunkUpload 取消分片上传并清理远端临时文件（幂等）
func (c *TerminalController) AbortChunkUpload(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	uploadID := strings.TrimSpace(ctx.Param("uploadId"))
	if uploadID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "缺少上传会话ID"})
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.chunkUploads.Abort(uploadID, uint(terminalID), userID); err != nil {
		if errors.Is(err, services.ErrUploadSessionForbidden) {
			respondError(ctx, http.StatusForbidden, "无权操作该上传会话", err)
			return
		}
		respondError(ctx, http.StatusInternalServerError, "取消上传失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "已取消上传",
	})
}
