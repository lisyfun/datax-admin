package controllers

import (
	"datax-admin/config"
	"datax-admin/services"
	"datax-admin/types"
	"datax-admin/utils/logger"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"encoding/json"
	"path/filepath"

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
	sessionsMu      sync.Mutex
	sessions        map[uint]map[*activeTerminalSession]struct{}
}

// NewTerminalController 创建终端控制器
func NewTerminalController() *TerminalController {
	return &TerminalController{
		terminalService: services.NewTerminalService(),
		sessions:        make(map[uint]map[*activeTerminalSession]struct{}),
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
	if terminal.AuthType == "key" {
		if terminal.KeyFile == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "终端密钥未设置"})
			return
		}
	} else if terminal.Password == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "终端密码未设置"})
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
		respondError(ctx, http.StatusBadRequest, "终端不存在", err)
		return
	}

	// 获取上传路径
	uploadPath := ctx.PostForm("path")
	if uploadPath == "" {
		uploadPath = "/tmp"
	}

	// 获取文件
	form, err := ctx.MultipartForm()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件上传请求"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "未选择文件"})
		return
	}

	// 记录开始时间
	startTime := time.Now()
	logger.Info("开始处理文件上传请求，文件数量: %d", len(files))

	// 创建 SFTP 客户端（仅文件传输，无需申请 PTY 或启动交互式 Shell）
	sshStart := time.Now()
	sshClient, err := services.NewSFTPClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "SSH连接失败"})
		return
	}
	defer sshClient.Close()
	logger.Info("SFTP连接建立耗时: %v", time.Since(sshStart))

	// 设置最大文件大小限制（未配置时使用安全默认值，避免 0 导致全部拒绝）
	maxFileSize := config.GlobalConfig.Server.EffectiveMaxUploadBytes()

	// 上传文件
	for _, file := range files {
		fileStart := time.Now()
		if file.Size > maxFileSize {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("文件大小超过限制(%dMB)", maxFileSize/(1024*1024)),
			})
			return
		}

		safeFilename := filepath.Base(file.Filename)
		if safeFilename == "" || safeFilename == "." || safeFilename == ".." {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件名"})
			return
		}

		// 创建目标文件路径
		destPath := filepath.Join(uploadPath, safeFilename)

		// 生成本地临时文件路径
		localTmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("upload-%d-%s", time.Now().UnixNano(), safeFilename))

		// 保存上传的文件到本地
		saveStart := time.Now()
		if err := ctx.SaveUploadedFile(file, localTmpFile); err != nil {
			respondError(ctx, http.StatusInternalServerError, "保存临时文件失败", err)
			return
		}
		logger.Info("文件 [%s] (大小: %d) 保存到本地服务器耗时: %v", file.Filename, file.Size, time.Since(saveStart))

		// 上传文件到远程
		scpStart := time.Now()
		err = sshClient.UploadLocalFile(localTmpFile, destPath)
		logger.Info("文件 [%s] 从本地服务器SCP到远程服务器耗时: %v", file.Filename, time.Since(scpStart))

		// 清理本地临时文件
		_ = os.Remove(localTmpFile)

		if err != nil {
			respondError(ctx, http.StatusInternalServerError, "文件上传失败", err)
			return
		}
		logger.Info("文件 [%s] 总处理耗时: %v", file.Filename, time.Since(fileStart))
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
	filename := filepath.Base(filePath)
	encoded := url.PathEscape(filename)
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, encoded, encoded)
}

// DownloadFile 从终端下载文件
func (c *TerminalController) DownloadFile(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid terminal ID"})
		return
	}

	filePath := ctx.Query("path")
	if filePath == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "File path is required"})
		return
	}

	terminal, err := c.terminalService.GetTerminalByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Terminal not found"})
		return
	}

	sshClient, err := services.NewSFTPClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create SSH client"})
		return
	}
	defer sshClient.Close()

	// 先下载到本地临时文件
	localPath, size, err := sshClient.DownloadFileToLocal(filePath)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "文件下载失败", err)
		return
	}
	defer os.Remove(localPath)

	// 设置响应头
	ctx.Header("Content-Description", "File Transfer")
	ctx.Header("Content-Transfer-Encoding", "binary")
	ctx.Header("Content-Disposition", formatContentDisposition(filePath))
	ctx.Header("Content-Type", "application/octet-stream")
	ctx.Header("Content-Length", strconv.FormatInt(size, 10))
	ctx.Header("Cache-Control", "no-cache")

	ctx.File(localPath)
}

// GetFileList 获取终端文件列表
func (c *TerminalController) GetFileList(ctx *gin.Context) {
	terminalID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的终端ID"})
		return
	}

	// 获取目录路径
	dirPath := ctx.Query("path")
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
		respondError(ctx, http.StatusBadRequest, "终端不存在", err)
		return
	}

	// 创建 SFTP 客户端（仅列出目录，无需 PTY/Shell）
	sshClient, err := services.NewSFTPClientWithAuth(terminal.Host, terminal.Port, terminal.Username, terminal.AuthType, terminal.Password, terminal.KeyFile, terminal.KeyPassphrase)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "SSH连接失败"})
		return
	}
	defer sshClient.Close()

	// 获取文件列表
	fileList, err := sshClient.GetFileList(dirPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件列表失败"})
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
		"data":     pagedFileList,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
		"hasMore":  end < total,
	})
}
