package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"sync"
	"time"

	"github.com/pkg/sftp"
)

const (
	// DefaultUploadChunkSize 默认分片大小：4MB
	DefaultUploadChunkSize int64 = 4 * 1024 * 1024
	// MinUploadChunkSize 最小分片大小：256KB
	MinUploadChunkSize int64 = 256 * 1024
	// MaxUploadChunkSize 最大分片大小：16MB
	MaxUploadChunkSize int64 = 16 * 1024 * 1024
	// DefaultChunkUploadIdleTTL 分片上传会话空闲超时时间
	DefaultChunkUploadIdleTTL = 10 * time.Minute
	// DefaultChunkUploadCleanupInterval 空闲会话后台清理周期
	DefaultChunkUploadCleanupInterval = 1 * time.Minute
	// defaultSFTPCancelGrace 取消分片写入后等待 SFTP 优雅退出的宽限时间，超时则强制关闭底层连接
	defaultSFTPCancelGrace = 5 * time.Second
	// chunkWriteBufSize 单次 WriteAt 的流式缓冲大小（512KB，零本地落盘）
	chunkWriteBufSize = 512 * 1024
)

var (
	// ErrUploadSessionNotFound 表示上传会话不存在或已过期。
	ErrUploadSessionNotFound = errors.New("上传会话不存在或已过期")
	// ErrUploadSessionForbidden 表示当前用户或终端无权操作该上传会话。
	ErrUploadSessionForbidden = errors.New("无权操作该上传会话")
	// ErrUploadOffsetMismatch 表示请求的分片偏移量未按 chunkSize 对齐或超出文件范围。
	ErrUploadOffsetMismatch = errors.New("分片偏移量不匹配")
	// ErrUploadChunkTooLarge 表示分片大小超过单片上限或文件剩余大小。
	ErrUploadChunkTooLarge = errors.New("分片大小超过允许上限")
	// ErrUploadChunkIncomplete 表示分片实际接收字节数少于预期长度，客户端可重试该分片。
	ErrUploadChunkIncomplete = errors.New("分片数据不完整")
	// ErrUploadInProgress 表示仍有分片正在写入，暂不能完成上传。
	ErrUploadInProgress = errors.New("仍有分片正在上传")
	// ErrUploadSizeMismatch 表示完成上传时已写入字节数与声明的文件总大小不一致或存在缺失分片。
	ErrUploadSizeMismatch = errors.New("已上传字节数与文件总大小不一致")
)

// ClampChunkSize 将请求的分片大小限制在 [MinUploadChunkSize, MaxUploadChunkSize] 范围内，
// 未指定（<= 0）时返回 DefaultUploadChunkSize。
func ClampChunkSize(requested int64) int64 {
	if requested <= 0 {
		return DefaultUploadChunkSize
	}
	if requested < MinUploadChunkSize {
		return MinUploadChunkSize
	}
	if requested > MaxUploadChunkSize {
		return MaxUploadChunkSize
	}
	return requested
}

// ChunkUploadInitResult 分片上传初始化结果
type ChunkUploadInitResult struct {
	UploadID   string
	ChunkSize  int64
	RemotePath string
}

// ChunkUploadCompleteResult 分片上传完成结果
type ChunkUploadCompleteResult struct {
	RemotePath string
	Size       int64
	Duration   time.Duration
}

type chunkUploadSession struct {
	mu              sync.Mutex
	writesDone      *sync.Cond
	id              string
	terminalID      uint
	userID          uint
	sshClient       *SSHClient
	remoteFile      *sftp.File
	remotePath      string
	tempPath        string
	totalSize       int64
	chunkSize       int64
	written         int64
	completedChunks map[int64]int64
	activeWrites    int
	createdAt       time.Time
	lastActive      time.Time
	aborting        bool
	closed          bool
	abortCh         chan struct{}
	abortOnce       sync.Once
}

func (s *chunkUploadSession) signalAbort() {
	s.abortOnce.Do(func() {
		close(s.abortCh)
	})
}

// abortAndCleanup 先广播中止信号，再等待所有在途 WriteAt 退出（超时后强制关闭底层 SSH 连接），
// 最后安全关闭远端文件、删除临时文件并释放连接。
func (s *chunkUploadSession) abortAndCleanup() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.aborting = true
	sshClient := s.sshClient
	s.mu.Unlock()

	s.signalAbort()

	s.mu.Lock()
	if s.activeWrites > 0 {
		waitDone := make(chan struct{})
		go func() {
			timer := time.NewTimer(defaultSFTPCancelGrace)
			defer timer.Stop()
			select {
			case <-waitDone:
			case <-timer.C:
				if sshClient != nil {
					_ = sshClient.Close()
				}
			}
		}()
		for s.activeWrites > 0 {
			s.writesDone.Wait()
		}
		close(waitDone)
	}
	s.cleanupLocked()
	s.mu.Unlock()
}

// cleanupLocked 关闭远端文件、清理临时文件并关闭 SSH/SFTP 连接。
// 调用方必须已持有 s.mu。
func (s *chunkUploadSession) cleanupLocked() {
	if s.closed {
		return
	}
	s.closed = true
	if s.remoteFile != nil {
		_ = s.remoteFile.Close()
		s.remoteFile = nil
	}
	if s.sshClient != nil {
		if s.sshClient.sftpClient != nil && s.tempPath != "" {
			_ = s.sshClient.sftpClient.Remove(s.tempPath)
		}
		_ = s.sshClient.Close()
		s.sshClient = nil
	}
}

// ChunkUploadManager 管理零拷贝流式分片上传会话（内存态，线程安全，支持空闲 TTL 清理）。
type ChunkUploadManager struct {
	mu       sync.Mutex
	sessions map[string]*chunkUploadSession
	idleTTL  time.Duration
	stopCh   chan struct{}
	stopOnce sync.Once
}

// NewChunkUploadManager 创建分片上传会话管理器并启动后台过期清理协程。
func NewChunkUploadManager(idleTTL, cleanupInterval time.Duration) *ChunkUploadManager {
	if idleTTL <= 0 {
		idleTTL = DefaultChunkUploadIdleTTL
	}
	if cleanupInterval <= 0 {
		cleanupInterval = DefaultChunkUploadCleanupInterval
		if idleTTL < cleanupInterval {
			cleanupInterval = idleTTL / 2
			if cleanupInterval <= 0 {
				cleanupInterval = 10 * time.Millisecond
			}
		}
	}

	m := &ChunkUploadManager{
		sessions: make(map[string]*chunkUploadSession),
		idleTTL:  idleTTL,
		stopCh:   make(chan struct{}),
	}
	go m.cleanupLoop(cleanupInterval)
	return m
}

func (m *ChunkUploadManager) cleanupLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case now := <-ticker.C:
			m.CleanupExpired(now)
		case <-m.stopCh:
			return
		}
	}
}

// Close 停止后台清理协程并释放所有残留上传会话。
func (m *ChunkUploadManager) Close() {
	m.stopOnce.Do(func() {
		close(m.stopCh)
	})

	m.mu.Lock()
	all := make([]*chunkUploadSession, 0, len(m.sessions))
	for id, sess := range m.sessions {
		all = append(all, sess)
		delete(m.sessions, id)
	}
	m.mu.Unlock()

	for _, sess := range all {
		sess.abortAndCleanup()
	}
}

func generateUploadID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("生成上传会话ID失败: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// Init 初始化分片上传会话：在远端创建目录并打开临时文件，接管 sshClient 生命周期。
// 任意步骤失败时自动关闭 sshClient，防止资源泄漏。
func (m *ChunkUploadManager) Init(
	sshClient *SSHClient,
	terminalID, userID uint,
	remoteDir, safeName string,
	totalSize, requestedChunkSize int64,
) (*ChunkUploadInitResult, error) {
	if sshClient == nil || sshClient.sftpClient == nil {
		if sshClient != nil {
			_ = sshClient.Close()
		}
		return nil, fmt.Errorf("SFTP客户端未创建")
	}

	chunkSize := ClampChunkSize(requestedChunkSize)
	uploadID, err := generateUploadID()
	if err != nil {
		_ = sshClient.Close()
		return nil, err
	}

	destDir, err := sshClient.ResolveRemotePath(remoteDir)
	if err != nil {
		_ = sshClient.Close()
		return nil, err
	}
	if destDir != "" && destDir != "." && destDir != "/" {
		if err := sshClient.sftpClient.MkdirAll(destDir); err != nil {
			_ = sshClient.Close()
			return nil, fmt.Errorf("创建远端目录失败: %w", err)
		}
	}

	remotePath := path.Join(destDir, safeName)
	tempPath := path.Join(destDir, fmt.Sprintf(".%s.uploading.%s", safeName, uploadID))

	remoteFile, err := sshClient.sftpClient.OpenFile(tempPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		_ = sshClient.Close()
		return nil, fmt.Errorf("创建远端临时文件失败: %w", err)
	}

	now := time.Now()
	sess := &chunkUploadSession{
		id:              uploadID,
		terminalID:      terminalID,
		userID:          userID,
		sshClient:       sshClient,
		remoteFile:      remoteFile,
		remotePath:      remotePath,
		tempPath:        tempPath,
		totalSize:       totalSize,
		chunkSize:       chunkSize,
		written:         0,
		completedChunks: make(map[int64]int64),
		createdAt:       now,
		lastActive:      now,
		abortCh:         make(chan struct{}),
	}
	sess.writesDone = sync.NewCond(&sess.mu)

	m.mu.Lock()
	m.sessions[uploadID] = sess
	m.mu.Unlock()

	return &ChunkUploadInitResult{
		UploadID:   uploadID,
		ChunkSize:  chunkSize,
		RemotePath: remotePath,
	}, nil
}

func isMaxBytesError(err error) bool {
	if err == nil {
		return false
	}
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}

type chunkReadResult struct {
	buf      []byte
	n        int
	eof      bool
	overflow bool
	err      error
}

// WriteChunk 将单个分片从 body 零拷贝流式并发写入远端已打开的 *sftp.File（支持乱序并发与幂等重试）。
// contentLength 可为 -1（未知长度，如 chunked 传输编码）。
func (m *ChunkUploadManager) WriteChunk(
	ctx context.Context,
	uploadID string,
	terminalID, userID uint,
	offset int64,
	body io.Reader,
	contentLength int64,
) (int64, int64, error) {
	m.mu.Lock()
	sess := m.sessions[uploadID]
	m.mu.Unlock()
	if sess == nil {
		return 0, 0, ErrUploadSessionNotFound
	}

	sess.mu.Lock()
	if sess.closed || sess.aborting {
		sess.mu.Unlock()
		return 0, 0, ErrUploadSessionNotFound
	}
	if sess.terminalID != terminalID || sess.userID != userID {
		sess.mu.Unlock()
		return 0, 0, ErrUploadSessionForbidden
	}
	if offset < 0 || offset >= sess.totalSize || offset%sess.chunkSize != 0 {
		written, total := sess.written, sess.totalSize
		sess.mu.Unlock()
		return written, total, ErrUploadOffsetMismatch
	}

	expectedLen := sess.chunkSize
	if rem := sess.totalSize - offset; rem < expectedLen {
		expectedLen = rem
	}

	// 快速拒绝声明长度明显超限或不足的请求，避免无效网络传输
	if contentLength > expectedLen {
		written, total := sess.written, sess.totalSize
		sess.mu.Unlock()
		return written, total, ErrUploadChunkTooLarge
	}
	if contentLength >= 0 && contentLength < expectedLen {
		written, total := sess.written, sess.totalSize
		sess.mu.Unlock()
		return written, total, ErrUploadChunkIncomplete
	}
	if err := ctx.Err(); err != nil {
		written, total := sess.written, sess.totalSize
		sess.mu.Unlock()
		return written, total, err
	}

	sess.activeWrites++
	sess.lastActive = time.Now()
	remoteFile := sess.remoteFile
	abortCh := sess.abortCh
	chunkSize := sess.chunkSize
	totalSize := sess.totalSize
	sess.mu.Unlock()

	defer func() {
		sess.mu.Lock()
		sess.activeWrites--
		if sess.activeWrites == 0 {
			sess.writesDone.Broadcast()
		}
		sess.mu.Unlock()
	}()

	// 有界双缓冲（单缓冲上限 512KB，零本地磁盘落盘），将 HTTP body 读取与 SFTP WriteAt 重叠执行，
	// 同时在读取阶段响应 HTTP ctx 取消与会话级 abortCh 中止。
	bufSize := int64(chunkWriteBufSize)
	if expectedLen < bufSize {
		bufSize = expectedLen
	}
	if bufSize <= 0 {
		bufSize = 1
	}

	freeCh := make(chan []byte, 2)
	freeCh <- make([]byte, bufSize)
	freeCh <- make([]byte, bufSize)

	readCh := make(chan chunkReadResult, 1)
	readerStop := make(chan struct{})
	defer close(readerStop)

	go readChunkStream(body, expectedLen, freeCh, readCh, readerStop)

	var chunkWritten int64
	for {
		select {
		case <-abortCh:
			return 0, totalSize, context.Canceled
		case <-ctx.Done():
			return 0, totalSize, ctx.Err()
		case res, ok := <-readCh:
			if !ok {
				goto doneReading
			}
			if res.n > 0 {
				// 写入前再检查一次取消/中止状态
				select {
				case <-abortCh:
					return 0, totalSize, context.Canceled
				case <-ctx.Done():
					return 0, totalSize, ctx.Err()
				default:
				}

				nw, writeErr := remoteFile.WriteAt(res.buf[:res.n], offset+chunkWritten)
				freeCh <- res.buf
				if writeErr != nil {
					select {
					case <-abortCh:
						return 0, totalSize, context.Canceled
					default:
					}
					if err := ctx.Err(); err != nil {
						return 0, totalSize, err
					}
					return 0, totalSize, fmt.Errorf("远端传输失败: %w", writeErr)
				}
				if nw != res.n {
					return 0, totalSize, fmt.Errorf("远端传输失败: %w", io.ErrShortWrite)
				}
				chunkWritten += int64(nw)
			}
			if res.overflow {
				return 0, totalSize, ErrUploadChunkTooLarge
			}
			if res.err != nil {
				select {
				case <-abortCh:
					return 0, totalSize, context.Canceled
				default:
				}
				if err := ctx.Err(); err != nil {
					return 0, totalSize, err
				}
				return 0, totalSize, fmt.Errorf("读取分片数据失败: %w", res.err)
			}
			if res.eof {
				goto doneReading
			}
		}
	}

doneReading:
	select {
	case <-abortCh:
		return 0, totalSize, context.Canceled
	default:
	}
	if err := ctx.Err(); err != nil {
		return 0, totalSize, err
	}
	if chunkWritten < expectedLen {
		return 0, totalSize, ErrUploadChunkIncomplete
	}

	chunkIdx := offset / chunkSize
	sess.mu.Lock()
	if sess.closed || sess.aborting {
		sess.mu.Unlock()
		return 0, totalSize, context.Canceled
	}
	if _, exists := sess.completedChunks[chunkIdx]; !exists {
		sess.completedChunks[chunkIdx] = expectedLen
		sess.written += expectedLen
	}
	sess.lastActive = time.Now()
	written := sess.written
	sess.mu.Unlock()

	return written, totalSize, nil
}

// readChunkStream 从 body 持续填满有界缓冲并发送给 WriteAt 协程，
// 到达 expectedLen 后探测 1 字节以拦截超长分片（chunked 传输编码场景）。
func readChunkStream(
	body io.Reader,
	expectedLen int64,
	freeCh <-chan []byte,
	readCh chan<- chunkReadResult,
	stop <-chan struct{},
) {
	defer close(readCh)
	var totalRead int64

	for totalRead < expectedLen {
		var buf []byte
		select {
		case buf = <-freeCh:
		case <-stop:
			return
		}

		toRead := int64(len(buf))
		if rem := expectedLen - totalRead; rem < toRead {
			toRead = rem
		}

		filled := 0
		var readErr error
		for filled < int(toRead) {
			n, err := body.Read(buf[filled:toRead])
			if n > 0 {
				filled += n
				totalRead += int64(n)
			}
			if err != nil {
				readErr = err
				break
			}
			select {
			case <-stop:
				return
			default:
			}
		}

		if filled > 0 {
			res := chunkReadResult{buf: buf, n: filled}
			if readErr == io.EOF {
				res.eof = true
			} else if readErr != nil {
				if isMaxBytesError(readErr) {
					res.overflow = true
				} else {
					res.err = readErr
				}
			}
			select {
			case readCh <- res:
			case <-stop:
				return
			}
			if readErr != nil {
				return
			}
		} else if readErr != nil {
			res := chunkReadResult{}
			if readErr == io.EOF {
				res.eof = true
			} else if isMaxBytesError(readErr) {
				res.overflow = true
			} else {
				res.err = readErr
			}
			select {
			case readCh <- res:
			case <-stop:
				return
			}
			return
		}
	}

	// 已达到 expectedLen，探测是否还存在多余字节
	var extra [1]byte
	extraN, extraErr := body.Read(extra[:])
	if extraN > 0 || isMaxBytesError(extraErr) {
		select {
		case readCh <- chunkReadResult{overflow: true}:
		case <-stop:
		}
		return
	}
	if extraErr != nil && extraErr != io.EOF {
		select {
		case readCh <- chunkReadResult{err: extraErr}:
		case <-stop:
		}
		return
	}
	select {
	case readCh <- chunkReadResult{eof: true}:
	case <-stop:
	}
}

// Complete 校验在途写入、总字节数与分片完整性，关闭远端临时文件并原子重命名为最终目标路径。
func (m *ChunkUploadManager) Complete(uploadID string, terminalID, userID uint) (*ChunkUploadCompleteResult, error) {
	m.mu.Lock()
	sess := m.sessions[uploadID]
	m.mu.Unlock()
	if sess == nil {
		return nil, ErrUploadSessionNotFound
	}
	if sess.terminalID != terminalID || sess.userID != userID {
		return nil, ErrUploadSessionForbidden
	}

	sess.mu.Lock()
	if sess.closed || sess.aborting {
		sess.mu.Unlock()
		return nil, ErrUploadSessionNotFound
	}
	if sess.activeWrites > 0 {
		sess.mu.Unlock()
		return nil, ErrUploadInProgress
	}

	complete := sess.written == sess.totalSize
	if complete && sess.totalSize > 0 {
		numChunks := (sess.totalSize + sess.chunkSize - 1) / sess.chunkSize
		if int64(len(sess.completedChunks)) != numChunks {
			complete = false
		} else {
			for i := int64(0); i < numChunks; i++ {
				if _, ok := sess.completedChunks[i]; !ok {
					complete = false
					break
				}
			}
		}
	}
	if !complete {
		sess.cleanupLocked()
		sess.mu.Unlock()
		m.deleteSession(uploadID, sess)
		return nil, ErrUploadSizeMismatch
	}

	sess.closed = true
	remoteFile := sess.remoteFile
	sess.remoteFile = nil
	sshClient := sess.sshClient
	sess.sshClient = nil
	remotePath := sess.remotePath
	tempPath := sess.tempPath
	written := sess.written
	createdAt := sess.createdAt
	sess.mu.Unlock()

	m.deleteSession(uploadID, sess)

	if remoteFile != nil {
		if err := remoteFile.Close(); err != nil {
			if sshClient != nil {
				if sshClient.sftpClient != nil {
					_ = sshClient.sftpClient.Remove(tempPath)
				}
				_ = sshClient.Close()
			}
			return nil, fmt.Errorf("关闭远端文件失败: %w", err)
		}
	}

	if sshClient != nil && sshClient.sftpClient != nil {
		if err := sshClient.sftpClient.PosixRename(tempPath, remotePath); err != nil {
			_ = sshClient.sftpClient.Remove(remotePath)
			if renameErr := sshClient.sftpClient.Rename(tempPath, remotePath); renameErr != nil {
				_ = sshClient.sftpClient.Remove(tempPath)
				_ = sshClient.Close()
				return nil, fmt.Errorf("重命名远端文件失败: %w", renameErr)
			}
		}
		_ = sshClient.Close()
	}

	return &ChunkUploadCompleteResult{
		RemotePath: remotePath,
		Size:       written,
		Duration:   time.Since(createdAt),
	}, nil
}

// Abort 取消分片上传并清理远端临时文件与连接。若会话已不存在则幂等返回 nil。
func (m *ChunkUploadManager) Abort(uploadID string, terminalID, userID uint) error {
	m.mu.Lock()
	sess := m.sessions[uploadID]
	if sess == nil {
		m.mu.Unlock()
		return nil
	}
	if sess.terminalID != terminalID || sess.userID != userID {
		m.mu.Unlock()
		return ErrUploadSessionForbidden
	}
	delete(m.sessions, uploadID)
	m.mu.Unlock()

	sess.abortAndCleanup()
	return nil
}

// AbortByTerminal 清理指定终端下的所有活跃上传会话（如终端被删除时）。
func (m *ChunkUploadManager) AbortByTerminal(terminalID uint) {
	m.mu.Lock()
	var targets []*chunkUploadSession
	for id, sess := range m.sessions {
		if sess.terminalID == terminalID {
			targets = append(targets, sess)
			delete(m.sessions, id)
		}
	}
	m.mu.Unlock()

	for _, sess := range targets {
		sess.abortAndCleanup()
	}
}

// CleanupExpired 清理超过 idleTTL 未活跃的上传会话，返回本次清理的会话数量。
func (m *ChunkUploadManager) CleanupExpired(now time.Time) int {
	m.mu.Lock()
	candidates := make([]*chunkUploadSession, 0, len(m.sessions))
	for _, sess := range m.sessions {
		candidates = append(candidates, sess)
	}
	m.mu.Unlock()

	cleaned := 0
	for _, sess := range candidates {
		// 使用 TryLock 并跳过当前仍有在途写入的活跃会话
		if !sess.mu.TryLock() {
			continue
		}
		expired := !sess.closed && !sess.aborting && sess.activeWrites == 0 && now.Sub(sess.lastActive) >= m.idleTTL
		if expired {
			sess.cleanupLocked()
			cleaned++
		}
		sess.mu.Unlock()

		if expired {
			m.deleteSession(sess.id, sess)
		}
	}
	return cleaned
}

func (m *ChunkUploadManager) deleteSession(id string, target *chunkUploadSession) {
	m.mu.Lock()
	if m.sessions[id] == target {
		delete(m.sessions, id)
	}
	m.mu.Unlock()
}

// ActiveCount 返回当前活跃的上传会话数量（主要用于测试与监控）。
func (m *ChunkUploadManager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sessions)
}
