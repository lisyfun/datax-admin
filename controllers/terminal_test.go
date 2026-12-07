package controllers

import (
	"bytes"
	"context"
	"datax-admin/services"
	"datax-admin/types"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/pkg/sftp"
)

func TestFormatContentDispositionNoLiteralBackslashes(t *testing.T) {
	got := formatContentDisposition("/var/log/my report (1).txt")
	if strings.Contains(got, `\"`) {
		t.Fatalf("Content-Disposition contains literal escaped quotes: %s", got)
	}
	if !strings.HasPrefix(got, `attachment; filename="`) {
		t.Fatalf("unexpected Content-Disposition prefix: %s", got)
	}
	if !strings.Contains(got, "filename*=UTF-8''") {
		t.Fatalf("missing RFC 5987 filename*: %s", got)
	}
}

func TestTerminalControllerSessionTrackingAndDisconnect(t *testing.T) {
	ctrl := NewTerminalController()

	var closed atomic.Int32
	s1 := &activeTerminalSession{closeFn: func() { closed.Add(1) }}
	s2 := &activeTerminalSession{closeFn: func() { closed.Add(1) }}
	sOther := &activeTerminalSession{closeFn: func() { closed.Add(1) }}

	ctrl.registerSession(10, s1)
	ctrl.registerSession(10, s2)
	ctrl.registerSession(20, sOther)

	// Unregistering s1 while s2 is still active must NOT report terminal 10 as idle
	if empty := ctrl.unregisterSession(10, s1); empty {
		t.Fatalf("expected terminal 10 to still have active session s2")
	}

	// Re-register s1 and disconnect terminal 10 concurrently
	ctrl.registerSession(10, s1)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctrl.closeTerminalSessions(10)
		}()
	}
	wg.Wait()

	if got := closed.Load(); got != 2 {
		t.Fatalf("expected 2 sessions closed for terminal 10, got %d", got)
	}
	// Terminal 20 should remain untouched until explicitly unregistered
	if empty := ctrl.unregisterSession(20, sOther); !empty {
		t.Fatalf("expected terminal 20 to be empty after unregistering its only session")
	}
}

func TestSanitizeUploadFilename(t *testing.T) {
	validCases := []struct {
		in   string
		want string
	}{
		{"report.csv", "report.csv"},
		{"/var/log/app.log", "app.log"},
		{`C:\Users\alice\Desktop\data.txt`, "data.txt"},
		{"../../etc/passwd", "passwd"},
		{"中文 文件 (1).xlsx", "中文 文件 (1).xlsx"},
	}
	for _, tc := range validCases {
		got, ok := sanitizeUploadFilename(tc.in)
		if !ok || got != tc.want {
			t.Errorf("sanitizeUploadFilename(%q) = (%q, %v), want (%q, true)", tc.in, got, ok, tc.want)
		}
	}

	invalidCases := []string{"", ".", "..", "/", `\`, "bad\x00name.txt"}
	for _, in := range invalidCases {
		if got, ok := sanitizeUploadFilename(in); ok {
			t.Errorf("sanitizeUploadFilename(%q) = (%q, true), want invalid", in, got)
		}
	}
}

func TestMapSFTPErrors(t *testing.T) {
	if status, _ := mapSFTPDownloadError(fmt.Errorf("wrap: %w", os.ErrNotExist), 100<<20); status != http.StatusNotFound {
		t.Fatalf("expected 404 for ErrNotExist, got %d", status)
	}
	if status, _ := mapSFTPDownloadError(fmt.Errorf("wrap: %w", os.ErrPermission), 100<<20); status != http.StatusForbidden {
		t.Fatalf("expected 403 for ErrPermission, got %d", status)
	}
	if status, msg := mapSFTPDownloadError(services.ErrRemoteNotRegularFile, 100<<20); status != http.StatusBadRequest || msg != "仅支持下载普通文件" {
		t.Fatalf("expected 400 for non-regular file, got %d %q", status, msg)
	}
	if status, msg := mapSFTPDownloadError(fmt.Errorf("%w(100MB)", services.ErrRemoteFileTooLarge), 100<<20); status != http.StatusRequestEntityTooLarge || !strings.Contains(msg, "100MB") {
		t.Fatalf("expected 413 for file too large, got %d %q", status, msg)
	}
	if status, _ := mapSFTPDownloadError(errors.New("unknown"), 100<<20); status != http.StatusInternalServerError {
		t.Fatalf("expected 500 for unknown download error, got %d", status)
	}

	if status, _ := mapSFTPUploadError(fmt.Errorf("wrap: %w", os.ErrPermission)); status != http.StatusForbidden {
		t.Fatalf("expected 403 for upload permission error, got %d", status)
	}
	if status, _ := mapSFTPUploadError(fmt.Errorf("wrap: %w", syscall.ENOTDIR)); status != http.StatusBadRequest {
		t.Fatalf("expected 400 for upload ENOTDIR, got %d", status)
	}

	if status, _ := mapSFTPListError(fmt.Errorf("wrap: %w", os.ErrNotExist)); status != http.StatusNotFound {
		t.Fatalf("expected 404 for list not exist, got %d", status)
	}
	if status, _ := mapSFTPListError(fmt.Errorf("wrap: %w", os.ErrPermission)); status != http.StatusForbidden {
		t.Fatalf("expected 403 for list permission denied, got %d", status)
	}
}

func TestValidateTerminalCredentials(t *testing.T) {
	if msg := validateTerminalCredentials(&types.TerminalInfo{AuthType: "key", KeyFile: ""}); msg == "" {
		t.Fatalf("expected error for missing keyfile")
	}
	if msg := validateTerminalCredentials(&types.TerminalInfo{AuthType: "key", KeyFile: "PEM"}); msg != "" {
		t.Fatalf("unexpected error for valid keyfile: %s", msg)
	}
	if msg := validateTerminalCredentials(&types.TerminalInfo{AuthType: "password", Password: ""}); msg == "" {
		t.Fatalf("expected error for missing password")
	}
	if msg := validateTerminalCredentials(&types.TerminalInfo{AuthType: "password", Password: "secret"}); msg != "" {
		t.Fatalf("unexpected error for valid password: %s", msg)
	}
}

type testPipeRWC struct {
	io.Reader
	io.WriteCloser
}

func newTestControllerSFTPClient(t *testing.T, workDir string) *services.SSHClient {
	t.Helper()
	clientRead, serverWrite := io.Pipe()
	serverRead, clientWrite := io.Pipe()

	server, err := sftp.NewServer(
		&testPipeRWC{Reader: serverRead, WriteCloser: serverWrite},
		sftp.WithServerWorkingDirectory(workDir),
	)
	if err != nil {
		t.Fatalf("sftp.NewServer failed: %v", err)
	}
	go func() {
		_ = server.Serve()
		_ = server.Close()
	}()

	sftpClient, err := sftp.NewClientPipe(clientRead, clientWrite, sftp.UseConcurrentWrites(true))
	if err != nil {
		_ = server.Close()
		t.Fatalf("sftp.NewClientPipe failed: %v", err)
	}

	sshClient := services.NewSSHClientFromSFTP(sftpClient)
	t.Cleanup(func() {
		_ = sshClient.Close()
		_ = server.Close()
	})
	return sshClient
}

func TestTerminalControllerChunkUploadLifecycleHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	remoteRoot := t.TempDir()

	ctrl := NewTerminalController()
	defer ctrl.chunkUploads.Close()
	ctrl.getTerminalByID = func(id uint) (*types.TerminalInfo, error) {
		return &types.TerminalInfo{
			ID:       id,
			Host:     "127.0.0.1",
			Port:     22,
			Username: "tester",
			AuthType: "password",
			Password: "secret",
		}, nil
	}
	ctrl.newSFTPClient = func(*types.TerminalInfo) (*services.SSHClient, error) {
		return newTestControllerSFTPClient(t, remoteRoot), nil
	}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		if c.GetHeader("X-Test-User") == "other" {
			c.Set("userID", uint(2))
		} else {
			c.Set("userID", uint(1))
		}
		c.Next()
	})
	r.POST("/api/v1/terminals/:id/upload/init", ctrl.InitChunkUpload)
	r.POST("/api/v1/terminals/:id/upload/chunk", ctrl.UploadChunk)
	r.POST("/api/v1/terminals/:id/upload/complete", ctrl.CompleteChunkUpload)
	r.DELETE("/api/v1/terminals/:id/upload/:uploadId", ctrl.AbortChunkUpload)

	// 1. Init multi-chunk upload (chunk 0: 256KB, chunk 1: 13 bytes)
	chunkSize := services.MinUploadChunkSize
	chunk0 := bytes.Repeat([]byte("A"), int(chunkSize))
	chunk1 := []byte("hello-chunk-2")
	payload := append(append([]byte(nil), chunk0...), chunk1...)
	initBody, _ := json.Marshal(map[string]any{
		"path":      filepath.ToSlash(remoteRoot),
		"filename":  "demo.txt",
		"size":      len(payload),
		"chunkSize": chunkSize,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/init", bytes.NewReader(initBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("init failed: status=%d body=%s", w.Code, w.Body.String())
	}
	var initResp struct {
		UploadID   string `json:"uploadId"`
		ChunkSize  int64  `json:"chunkSize"`
		RemotePath string `json:"remotePath"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &initResp); err != nil {
		t.Fatalf("unmarshal init response failed: %v", err)
	}
	if initResp.UploadID == "" || initResp.ChunkSize != chunkSize {
		t.Fatalf("unexpected init response: %+v", initResp)
	}

	// 2. Different user gets 403
	reqOther := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/chunk?uploadId="+initResp.UploadID+"&offset=0", bytes.NewReader(chunk0))
	reqOther.Header.Set("X-Test-User", "other")
	wOther := httptest.NewRecorder()
	r.ServeHTTP(wOther, reqOther)
	if wOther.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for other user, got %d body=%s", wOther.Code, wOther.Body.String())
	}

	// 3. Misaligned offset gets 409
	reqBadOff := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/chunk?uploadId="+initResp.UploadID+"&offset=5", bytes.NewReader(chunk1))
	wBadOff := httptest.NewRecorder()
	r.ServeHTTP(wBadOff, reqBadOff)
	if wBadOff.Code != http.StatusConflict {
		t.Fatalf("expected 409 for offset mismatch, got %d body=%s", wBadOff.Code, wBadOff.Body.String())
	}

	// 3b. Short chunk body gets 400 (client can retry)
	reqShort := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/chunk?uploadId="+initResp.UploadID+"&offset=0", bytes.NewReader([]byte("too-short")))
	wShort := httptest.NewRecorder()
	r.ServeHTTP(wShort, reqShort)
	if wShort.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short chunk, got %d body=%s", wShort.Code, wShort.Body.String())
	}

	// 4. Upload two chunks out-of-order (chunk 1 first, then chunk 0, plus idempotent retry of chunk 1)
	reqC2 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/terminals/1/upload/chunk?uploadId=%s&offset=%d", initResp.UploadID, chunkSize), bytes.NewReader(chunk1))
	reqC2.Header.Set("Content-Type", "application/octet-stream")
	wC2 := httptest.NewRecorder()
	r.ServeHTTP(wC2, reqC2)
	if wC2.Code != http.StatusOK {
		t.Fatalf("chunk 2 failed: status=%d body=%s", wC2.Code, wC2.Body.String())
	}

	reqC2Retry := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/terminals/1/upload/chunk?uploadId=%s&offset=%d", initResp.UploadID, chunkSize), bytes.NewReader(chunk1))
	reqC2Retry.Header.Set("Content-Type", "application/octet-stream")
	wC2Retry := httptest.NewRecorder()
	r.ServeHTTP(wC2Retry, reqC2Retry)
	if wC2Retry.Code != http.StatusOK {
		t.Fatalf("chunk 2 retry failed: status=%d body=%s", wC2Retry.Code, wC2Retry.Body.String())
	}

	reqC1 := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/chunk?uploadId="+initResp.UploadID+"&offset=0", bytes.NewReader(chunk0))
	reqC1.Header.Set("Content-Type", "application/octet-stream")
	wC1 := httptest.NewRecorder()
	r.ServeHTTP(wC1, reqC1)
	if wC1.Code != http.StatusOK {
		t.Fatalf("chunk 1 failed: status=%d body=%s", wC1.Code, wC1.Body.String())
	}

	// 5. Complete
	compBody, _ := json.Marshal(map[string]any{"uploadId": initResp.UploadID})
	reqComp := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/complete", bytes.NewReader(compBody))
	reqComp.Header.Set("Content-Type", "application/json")
	wComp := httptest.NewRecorder()
	r.ServeHTTP(wComp, reqComp)
	if wComp.Code != http.StatusOK {
		t.Fatalf("complete failed: status=%d body=%s", wComp.Code, wComp.Body.String())
	}

	got, err := os.ReadFile(filepath.Join(remoteRoot, "demo.txt"))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("final file mismatch: got %q err=%v", string(got), err)
	}

	// 6. Abort on already-completed session is idempotent (200)
	reqAbort := httptest.NewRequest(http.MethodDelete, "/api/v1/terminals/1/upload/"+initResp.UploadID, nil)
	wAbort := httptest.NewRecorder()
	r.ServeHTTP(wAbort, reqAbort)
	if wAbort.Code != http.StatusOK {
		t.Fatalf("idempotent abort failed: status=%d body=%s", wAbort.Code, wAbort.Body.String())
	}
}

func TestTerminalControllerInitChunkUploadCancelCleansUp(t *testing.T) {
	gin.SetMode(gin.TestMode)
	remoteRoot := t.TempDir()

	ctx, cancel := context.WithCancel(context.Background())

	ctrl := NewTerminalController()
	defer ctrl.chunkUploads.Close()
	ctrl.getTerminalByID = func(id uint) (*types.TerminalInfo, error) {
		return &types.TerminalInfo{
			ID:       id,
			Host:     "127.0.0.1",
			Port:     22,
			Username: "tester",
			AuthType: "password",
			Password: "secret",
		}, nil
	}
	ctrl.newSFTPClient = func(*types.TerminalInfo) (*services.SSHClient, error) {
		client := newTestControllerSFTPClient(t, remoteRoot)
		// Simulate client disconnecting right as SSH dial finishes
		cancel()
		return client, nil
	}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", uint(1))
		c.Next()
	})
	r.POST("/api/v1/terminals/:id/upload/init", ctrl.InitChunkUpload)

	initBody, _ := json.Marshal(map[string]any{
		"path":     filepath.ToSlash(remoteRoot),
		"filename": "canceled-init.bin",
		"size":     1024,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/init", bytes.NewReader(initBody)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if ctrl.chunkUploads.ActiveCount() != 0 {
		t.Fatalf("expected 0 active sessions after canceled InitChunkUpload, got %d", ctrl.chunkUploads.ActiveCount())
	}
	entries, err := os.ReadDir(remoteRoot)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".uploading.") {
			t.Fatalf("unexpected leftover temp file after canceled init: %s", e.Name())
		}
	}
}
