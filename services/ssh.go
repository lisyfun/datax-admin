package services

import (
	"datax-admin/config"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const sshKeepAliveTimeout = 10 * time.Second

var (
	// ErrRemoteNotRegularFile 表示远端目标不是普通文件（如目录、设备文件、管道等）。
	ErrRemoteNotRegularFile = errors.New("仅支持下载普通文件")
	// ErrRemoteFileTooLarge 表示远端文件超过允许的下载大小上限。
	ErrRemoteFileTooLarge = errors.New("文件大小超过下载限制")
)

// SSHClient SSH客户端结构
type SSHClient struct {
	client        *ssh.Client
	session       *ssh.Session
	sftpClient    *sftp.Client
	stdin         io.WriteCloser
	stdout        io.Reader
	stderr        io.Reader
	closeOnce     sync.Once
	password      string // 添加密码字段
	authType      string // 添加认证类型字段
	keyContent    string // 添加密钥内容字段
	keyPassphrase string // 添加密钥密码字段
}

// dialSSH 建立底层 SSH TCP 连接（不创建会话或 SFTP）
func dialSSH(host string, port int, username, authType, password, keyContent, keyPassphrase string) (*ssh.Client, error) {
	var authMethod ssh.AuthMethod
	if authType == "key" {
		var signer ssh.Signer
		var err error
		if keyPassphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(keyContent), []byte(keyPassphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(keyContent))
		}
		if err != nil {
			return nil, fmt.Errorf("解析私钥失败: %v", err)
		}
		authMethod = ssh.PublicKeys(signer)
	} else {
		authMethod = ssh.Password(password)
	}

	hostKeyCB, err := hostKeyCallback()
	if err != nil {
		return nil, fmt.Errorf("初始化主机密钥校验失败: %v", err)
	}
	sshCfg := &ssh.ClientConfig{
		User:            username,
		Auth:            []ssh.AuthMethod{authMethod},
		HostKeyCallback: hostKeyCB,
		Timeout:         30 * time.Second,
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	client, err := ssh.Dial("tcp", addr, sshCfg)
	if err != nil {
		return nil, fmt.Errorf("SSH连接失败: %v", err)
	}
	return client, nil
}

// initInteractiveSSH 在已建立的 ssh.Client 上初始化 SFTP、PTY 与交互式 Shell。
// 任意步骤失败时确保清理已创建的 sftpClient、session 和 client，避免资源泄漏。
func initInteractiveSSH(client *ssh.Client, authType, password, keyContent, keyPassphrase string) (*SSHClient, error) {
	session, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("创建SSH会话失败: %v", err)
	}

	sftpClient, err := sftp.NewClient(client, sftp.UseConcurrentWrites(true), sftp.MaxConcurrentRequestsPerFile(128))
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return nil, fmt.Errorf("创建SFTP客户端失败: %v", err)
	}

	cleanup := func() {
		_ = session.Close()
		_ = sftpClient.Close()
		_ = client.Close()
	}

	if err = session.RequestPty("xterm", 40, 80, ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}); err != nil {
		cleanup()
		return nil, fmt.Errorf("请求伪终端失败: %v", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("获取标准输入失败: %v", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("获取标准输出失败: %v", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("获取标准错误失败: %v", err)
	}

	if err := session.Shell(); err != nil {
		cleanup()
		return nil, fmt.Errorf("启动Shell失败: %v", err)
	}

	return &SSHClient{
		client:        client,
		session:       session,
		sftpClient:    sftpClient,
		stdin:         stdin,
		stdout:        stdout,
		stderr:        stderr,
		password:      password,
		authType:      authType,
		keyContent:    keyContent,
		keyPassphrase: keyPassphrase,
	}, nil
}

// NewSSHClient 创建新的SSH客户端（密码认证）
func NewSSHClient(host string, port int, username, password string) (*SSHClient, error) {
	client, err := dialSSH(host, port, username, "password", password, "", "")
	if err != nil {
		return nil, err
	}
	return initInteractiveSSH(client, "password", password, "", "")
}

// NewSSHClientWithKey 创建新的SSH客户端（密钥认证）
func NewSSHClientWithKey(host string, port int, username, keyContent, keyPassphrase string) (*SSHClient, error) {
	client, err := dialSSH(host, port, username, "key", "", keyContent, keyPassphrase)
	if err != nil {
		return nil, err
	}
	return initInteractiveSSH(client, "key", "", keyContent, keyPassphrase)
}

// NewSSHClientWithAuth 根据认证类型创建SSH客户端（含交互式 PTY/Shell + SFTP）
func NewSSHClientWithAuth(host string, port int, username, authType, password, keyContent, keyPassphrase string) (*SSHClient, error) {
	if authType == "key" {
		return NewSSHClientWithKey(host, port, username, keyContent, keyPassphrase)
	}
	return NewSSHClient(host, port, username, password)
}

// NewSFTPClientWithAuth 创建仅用于文件传输的 SFTP 客户端，不申请 PTY 也不启动交互式 Shell。
func NewSFTPClientWithAuth(host string, port int, username, authType, password, keyContent, keyPassphrase string) (*SSHClient, error) {
	if authType != "key" {
		authType = "password"
	}
	client, err := dialSSH(host, port, username, authType, password, keyContent, keyPassphrase)
	if err != nil {
		return nil, err
	}
	sftpClient, err := sftp.NewClient(client, sftp.UseConcurrentWrites(true), sftp.MaxConcurrentRequestsPerFile(128))
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("创建SFTP客户端失败: %v", err)
	}
	return &SSHClient{
		client:        client,
		sftpClient:    sftpClient,
		password:      password,
		authType:      authType,
		keyContent:    keyContent,
		keyPassphrase: keyPassphrase,
	}, nil
}

// NewSSHClientFromSFTP 使用已有 *sftp.Client 包装 SSHClient（用于测试或自定义 SFTP 传输）。
func NewSSHClientFromSFTP(sftpClient *sftp.Client) *SSHClient {
	return &SSHClient{sftpClient: sftpClient}
}

// KeepAlive 返回一个带超时上限的 keepalive@openssh.com 探测函数和关闭通知 channel。
// 当探测失败或超过 sshKeepAliveTimeout（半开连接）时主动关闭底层连接并通知调用方退出。
func (s *SSHClient) KeepAlive() (func(), <-chan struct{}) {
	done := make(chan struct{})
	var once sync.Once
	fail := func() {
		once.Do(func() {
			close(done)
			_ = s.Close()
		})
	}
	fn := func() {
		if s.client == nil {
			fail()
			return
		}
		resCh := make(chan error, 1)
		go func() {
			_, _, err := s.client.SendRequest("keepalive@openssh.com", true, nil)
			resCh <- err
		}()
		timer := time.NewTimer(sshKeepAliveTimeout)
		defer timer.Stop()
		select {
		case err := <-resCh:
			if err != nil {
				fail()
			}
		case <-timer.C:
			fail()
		case <-done:
		}
	}
	return fn, done
}

// Write 写入数据到SSH会话
func (s *SSHClient) Write(data []byte) (int, error) {
	return s.stdin.Write(data)
}

// Read 从SSH会话读取数据
func (s *SSHClient) Read(p []byte) (int, error) {
	return s.stdout.Read(p)
}

// Close 关闭SSH连接（按 session -> sftpClient -> client 顺序关闭）
func (s *SSHClient) Close() error {
	var err error
	s.closeOnce.Do(func() {
		if s.session != nil {
			_ = s.session.Close()
		}
		if s.sftpClient != nil {
			if closeErr := s.sftpClient.Close(); closeErr != nil && err == nil {
				err = closeErr
			}
		}
		if s.client != nil {
			if closeErr := s.client.Close(); closeErr != nil && err == nil {
				err = closeErr
			}
		}
	})
	return err
}

// ResizeTerminal 调整终端大小
func (s *SSHClient) ResizeTerminal(width, height int) error {
	return s.session.WindowChange(height, width)
}

// ProgressCallback 定义进度回调函数类型
type ProgressCallback func(current, total int64)

// CopyStreamWithLimit 按 Go io.Reader 语义先处理 n > 0 再判断 err == io.EOF，
// 防止最后一块数据伴随 io.EOF 返回时被截断，同时支持可选的最大字节数限制与进度回调。
func CopyStreamWithLimit(dst io.Writer, src io.Reader, bufSize int, maxBytes int64, fileSize int64, progressCb ProgressCallback) (int64, error) {
	if bufSize <= 0 {
		bufSize = 32 * 1024
	}
	buf := make([]byte, bufSize)
	var total int64
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if maxBytes > 0 && total+int64(n) > maxBytes {
				return total, fmt.Errorf("文件大小超过限制(%d字节)", maxBytes)
			}
			written, writeErr := dst.Write(buf[:n])
			total += int64(written)
			if writeErr != nil {
				return total, fmt.Errorf("写入文件失败: %w", writeErr)
			}
			if written != n {
				return total, io.ErrShortWrite
			}
			if progressCb != nil {
				progressCb(total, fileSize)
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				return total, nil
			}
			return total, fmt.Errorf("读取文件失败: %w", readErr)
		}
	}
}

func copyStreamWithLimit(dst io.Writer, src io.Reader, bufSize int, maxBytes int64, fileSize int64, progressCb ProgressCallback) (int64, error) {
	return CopyStreamWithLimit(dst, src, bufSize, maxBytes, fileSize, progressCb)
}

// resolveRemotePath 使用 POSIX 路径语义将远端路径解析为绝对路径，支持空路径、"."、"~"、"~/..." 及相对路径。
func resolveRemotePath(rawPath, cwd string) string {
	base := strings.TrimSpace(cwd)
	if base == "" {
		base = "/"
	}
	base = path.Clean(base)

	p := strings.TrimSpace(rawPath)
	switch {
	case p == "", p == ".", p == "~":
		return base
	case strings.HasPrefix(p, "~/"):
		return path.Clean(path.Join(base, strings.TrimPrefix(p, "~/")))
	case strings.HasPrefix(p, "/"):
		return path.Clean(p)
	default:
		return path.Clean(path.Join(base, p))
	}
}

// ResolveRemotePath 将远端路径解析为 POSIX 绝对路径（展开 "." 与 "~"）。
func (c *SSHClient) ResolveRemotePath(rawPath string) (string, error) {
	if c.sftpClient == nil {
		return "", fmt.Errorf("SFTP客户端未创建")
	}

	p := strings.TrimSpace(rawPath)
	if strings.HasPrefix(p, "/") {
		return path.Clean(p), nil
	}

	cwd, err := c.sftpClient.Getwd()
	if err != nil {
		return "", fmt.Errorf("获取远端工作目录失败: %w", err)
	}
	return resolveRemotePath(p, cwd), nil
}

// UploadFileWithTemp 通过临时文件上传
func (c *SSHClient) UploadFileWithTemp(src io.Reader, destPath string, fileSize int64, progressCb ProgressCallback) error {
	if c.client == nil {
		return fmt.Errorf("SSH客户端未创建")
	}

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "upload-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %v", err)
	}
	tempPath := tempFile.Name()

	// 保存文件到临时目录（先写 n > 0 再判断 EOF，避免尾部截断）
	if _, err := copyStreamWithLimit(tempFile, src, 1024*1024, 0, fileSize, progressCb); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
		return err
	}

	// 确保所有数据都写入磁盘
	if err := tempFile.Sync(); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
		return fmt.Errorf("同步临时文件失败: %v", err)
	}

	// 关闭临时文件
	_ = tempFile.Close()

	// 调用 UploadLocalFile 进行上传
	if err := c.UploadLocalFile(tempPath, destPath); err != nil {
		_ = os.Remove(tempPath)
		return err
	}

	// 上传成功后删除临时文件
	_ = os.Remove(tempPath)

	return nil
}

// UploadReader 直接将流式内容通过 SFTP 上传到远端目标路径，避免额外的本地临时文件拷贝。
func (c *SSHClient) UploadReader(src io.Reader, destPath string) error {
	if c.sftpClient == nil {
		return fmt.Errorf("SFTP客户端未创建")
	}

	resolvedDest, err := c.ResolveRemotePath(destPath)
	if err != nil {
		return err
	}

	// 自动创建远端目录（使用 POSIX path.Dir）
	if dir := path.Dir(resolvedDest); dir != "" && dir != "." && dir != "/" {
		if err := c.sftpClient.MkdirAll(dir); err != nil {
			return fmt.Errorf("创建远端目录失败: %w", err)
		}
	}

	dst, err := c.sftpClient.Create(resolvedDest)
	if err != nil {
		return fmt.Errorf("创建远端文件失败: %w", err)
	}

	// 直接调用 ReadFromWithConcurrency(src, 0) 以管线化并发发送 SFTP 写包：
	// 在 Go 1.22+ 中 *os.File 实现了 io.WriterTo，io.Copy(dst, src) 会优先走 os.File.WriteTo
	// 从而绕过 sftp.File.ReadFrom 退化为逐包 32KB 串行等待（高延迟链路上 80MB 需 5 分钟以上）。
	if _, err := dst.ReadFromWithConcurrency(src, 0); err != nil {
		_ = dst.Close()
		_ = c.sftpClient.Remove(resolvedDest)
		return fmt.Errorf("远端传输失败: %w", err)
	}
	if err := dst.Close(); err != nil {
		_ = c.sftpClient.Remove(resolvedDest)
		return fmt.Errorf("关闭远端文件失败: %w", err)
	}

	return nil
}

// UploadLocalFile 直接上传本地文件到远程（通过 SFTP，避免 shell 命令注入）
func (c *SSHClient) UploadLocalFile(localPath, destPath string) error {
	if c.sftpClient == nil {
		return fmt.Errorf("SFTP客户端未创建")
	}

	// #nosec G304 -- localPath 由 os.CreateTemp 生成或内部下载流程传入的临时文件路径
	src, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("打开本地文件失败: %w", err)
	}
	defer src.Close()

	return c.UploadReader(src, destPath)
}

// UploadFile 上传文件（保持原有方法作为备选）
func (c *SSHClient) UploadFile(src io.Reader, destPath string, fileSize int64, progressCb ProgressCallback) error {
	// 默认使用新的上传方法
	return c.UploadFileWithTemp(src, destPath, fileSize, progressCb)
}

// GetFileInfo 获取文件信息
func (c *SSHClient) GetFileInfo(filePath string) (os.FileInfo, error) {
	if c.sftpClient == nil {
		return nil, fmt.Errorf("SFTP客户端未创建")
	}

	fileInfo, err := c.sftpClient.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %v", err)
	}

	return fileInfo, nil
}

// DownloadFile 下载文件
func (c *SSHClient) DownloadFile(filePath string, writer io.Writer) error {
	if c.sftpClient == nil {
		return fmt.Errorf("SFTP客户端未创建")
	}

	// 打开远程文件
	srcFile, err := c.sftpClient.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开远程文件失败: %v", err)
	}
	defer srcFile.Close()

	// 读取并写入文件（先处理 n > 0 再判断 EOF，防止尾部截断）
	_, err = copyStreamWithLimit(writer, srcFile, 32*1024, 0, 0, nil)
	return err
}

// FileInfo 文件信息结构
type FileInfo struct {
	Name    string      `json:"name"`
	Path    string      `json:"path"`
	Size    int64       `json:"size"`
	Mode    os.FileMode `json:"mode"`
	ModTime time.Time   `json:"modTime"`
	IsDir   bool        `json:"isDir"`
}

// GetFileList 获取目录下的文件列表（仅使用 SFTP，避免命令注入）
func (c *SSHClient) GetFileList(dirPath string) ([]FileInfo, error) {
	list, _, err := c.GetFileListWithPath(dirPath)
	return list, err
}

// GetFileListWithPath 获取目录下的文件列表并返回解析后的 POSIX 绝对路径。
// 符号链接会尝试解析目标类型以正确区分目录与普通文件，结果按目录优先 + 名称排序。
func (c *SSHClient) GetFileListWithPath(dirPath string) ([]FileInfo, string, error) {
	if c.sftpClient == nil {
		return nil, "", fmt.Errorf("SFTP客户端未创建")
	}

	resolvedDir, err := c.ResolveRemotePath(dirPath)
	if err != nil {
		return nil, "", err
	}

	entries, err := c.sftpClient.ReadDir(resolvedDir)
	if err != nil {
		return nil, "", fmt.Errorf("读取目录失败: %w", err)
	}

	// 转换为FileInfo结构
	sftpFileList := make([]FileInfo, 0, len(entries))
	for _, entry := range entries {
		fullPath := path.Join(resolvedDir, entry.Name())
		isDir := entry.IsDir()
		size := entry.Size()
		if entry.Mode()&os.ModeSymlink != 0 {
			if targetInfo, statErr := c.sftpClient.Stat(fullPath); statErr == nil {
				isDir = targetInfo.IsDir()
				size = targetInfo.Size()
			}
		}

		fileInfo := FileInfo{
			Name:    entry.Name(),
			Path:    fullPath,
			Size:    size,
			Mode:    entry.Mode(),
			ModTime: entry.ModTime(),
			IsDir:   isDir,
		}
		sftpFileList = append(sftpFileList, fileInfo)
	}

	sort.Slice(sftpFileList, func(i, j int) bool {
		if sftpFileList[i].IsDir != sftpFileList[j].IsDir {
			return sftpFileList[i].IsDir
		}
		li := strings.ToLower(sftpFileList[i].Name)
		lj := strings.ToLower(sftpFileList[j].Name)
		if li != lj {
			return li < lj
		}
		return sftpFileList[i].Name < sftpFileList[j].Name
	})

	return sftpFileList, resolvedDir, nil
}

// OpenFileForDownload 校验并打开远端普通文件以供流式下载，返回可读流、解析后路径、文件大小与大小上限。
func (c *SSHClient) OpenFileForDownload(remotePath string) (reader io.ReadCloser, resolvedPath string, size int64, maxBytes int64, err error) {
	if c.sftpClient == nil {
		return nil, "", 0, 0, fmt.Errorf("SFTP客户端未创建")
	}

	resolvedPath, err = c.ResolveRemotePath(remotePath)
	if err != nil {
		return nil, "", 0, 0, err
	}

	srcFile, err := c.sftpClient.Open(resolvedPath)
	if err != nil {
		return nil, "", 0, 0, fmt.Errorf("打开远程文件失败: %w", err)
	}

	fileInfo, err := srcFile.Stat()
	if err != nil {
		_ = srcFile.Close()
		return nil, "", 0, 0, fmt.Errorf("获取文件信息失败: %w", err)
	}
	// 仅允许下载普通文件，避免读取设备文件/管道导致阻塞或磁盘耗尽
	if !fileInfo.Mode().IsRegular() {
		_ = srcFile.Close()
		return nil, "", 0, 0, ErrRemoteNotRegularFile
	}

	maxDownloadBytes := config.GlobalConfig.Server.EffectiveMaxUploadBytes()
	if maxDownloadBytes <= 0 {
		maxDownloadBytes = 100 * 1024 * 1024
	}
	if fileInfo.Size() > maxDownloadBytes {
		_ = srcFile.Close()
		return nil, "", 0, 0, fmt.Errorf("%w(%dMB)", ErrRemoteFileTooLarge, maxDownloadBytes/(1024*1024))
	}

	return srcFile, resolvedPath, fileInfo.Size(), maxDownloadBytes, nil
}

// DownloadFileToLocal 先将远程文件下载到本地临时文件，返回本地路径和文件大小
func (c *SSHClient) DownloadFileToLocal(remotePath string) (localPath string, size int64, err error) {
	srcFile, _, fileSize, maxDownloadBytes, err := c.OpenFileForDownload(remotePath)
	if err != nil {
		return "", 0, err
	}
	defer srcFile.Close()

	// 创建本地临时文件
	tmpFile, err := os.CreateTemp("", "download-*.tmp")
	if err != nil {
		return "", 0, fmt.Errorf("创建本地临时文件失败: %w", err)
	}
	localPath = tmpFile.Name()
	defer func() {
		_ = tmpFile.Close()
	}()

	// 拷贝内容（带大小上限与正确的 EOF 处理）
	total, err := copyStreamWithLimit(tmpFile, srcFile, 32*1024, maxDownloadBytes, fileSize, nil)
	if err != nil {
		_ = os.Remove(localPath)
		return "", 0, err
	}

	// 确保写入磁盘
	if err := tmpFile.Sync(); err != nil {
		_ = os.Remove(localPath)
		return "", 0, fmt.Errorf("同步本地临时文件失败: %w", err)
	}

	return localPath, total, nil
}
