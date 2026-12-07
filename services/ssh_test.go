package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pkg/sftp"
)

// eofWithDataReader mimics an io.Reader that returns (n > 0, io.EOF) on the final Read.
type eofWithDataReader struct {
	chunks [][]byte
	idx    int
}

func (r *eofWithDataReader) Read(p []byte) (int, error) {
	if r.idx >= len(r.chunks) {
		return 0, io.EOF
	}
	chunk := r.chunks[r.idx]
	r.idx++
	n := copy(p, chunk)
	if r.idx == len(r.chunks) {
		return n, io.EOF
	}
	return n, nil
}

func TestCopyStreamWithLimitHandlesDataWithEOF(t *testing.T) {
	src := &eofWithDataReader{
		chunks: [][]byte{
			[]byte("hello "),
			{}, // zero-length non-EOF read should not abort early
			[]byte("world-final-tail"),
		},
	}

	var dst bytes.Buffer
	var progressCalls int
	var lastCurrent int64
	total, err := copyStreamWithLimit(&dst, src, 64, 0, 22, func(current, total int64) {
		progressCalls++
		lastCurrent = current
	})
	if err != nil {
		t.Fatalf("copyStreamWithLimit failed: %v", err)
	}
	want := "hello world-final-tail"
	if dst.String() != want {
		t.Fatalf("tail truncated or corrupted: got %q, want %q", dst.String(), want)
	}
	if total != int64(len(want)) || lastCurrent != int64(len(want)) || progressCalls != 2 {
		t.Fatalf("unexpected progress/total: total=%d lastCurrent=%d calls=%d", total, lastCurrent, progressCalls)
	}
}

func TestCopyStreamWithLimitEnforcesMaxBytes(t *testing.T) {
	src := &eofWithDataReader{
		chunks: [][]byte{
			[]byte("12345"),
			[]byte("67890"),
		},
	}
	var dst bytes.Buffer
	_, err := copyStreamWithLimit(&dst, src, 64, 8, 10, nil)
	if err == nil || !strings.Contains(err.Error(), "超过限制") {
		t.Fatalf("expected size limit error, got: %v", err)
	}
}

type errAfterDataReader struct {
	sent bool
}

func (r *errAfterDataReader) Read(p []byte) (int, error) {
	if !r.sent {
		r.sent = true
		n := copy(p, "partial")
		return n, errors.New("broken pipe")
	}
	return 0, io.EOF
}

func TestCopyStreamWithLimitPropagatesReadError(t *testing.T) {
	var dst bytes.Buffer
	_, err := copyStreamWithLimit(&dst, &errAfterDataReader{}, 64, 0, 0, nil)
	if err == nil || !strings.Contains(err.Error(), "broken pipe") {
		t.Fatalf("expected read error, got: %v", err)
	}
}

func TestSSHClientNilKeepAliveAndClose(t *testing.T) {
	c := &SSHClient{}
	keepAlive, done := c.KeepAlive()
	keepAlive()
	select {
	case <-done:
	default:
		t.Fatalf("expected KeepAlive done channel to close when client is nil")
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close on empty SSHClient failed: %v", err)
	}
}

func TestResolveRemotePath(t *testing.T) {
	cases := []struct {
		raw  string
		cwd  string
		want string
	}{
		{"", "/home/ubuntu", "/home/ubuntu"},
		{".", "/home/ubuntu", "/home/ubuntu"},
		{"~", "/home/ubuntu", "/home/ubuntu"},
		{"~/logs/", "/home/ubuntu", "/home/ubuntu/logs"},
		{"/tmp/", "/home/ubuntu", "/tmp"},
		{"/", "/home/ubuntu", "/"},
		{"sub/file.txt", "/home/ubuntu", "/home/ubuntu/sub/file.txt"},
		{"..", "/home/ubuntu", "/home"},
		{"  ~/data/../bin  ", "/root", "/root/bin"},
		{"~", "", "/"},
	}

	for _, tc := range cases {
		got := resolveRemotePath(tc.raw, tc.cwd)
		if got != tc.want {
			t.Errorf("resolveRemotePath(%q, %q) = %q, want %q", tc.raw, tc.cwd, got, tc.want)
		}
	}
}

type readWriteCloser struct {
	io.Reader
	io.WriteCloser
}

func newTestSFTPSSHClient(t *testing.T, workDir string) *SSHClient {
	t.Helper()
	clientRead, serverWrite := io.Pipe()
	serverRead, clientWrite := io.Pipe()

	server, err := sftp.NewServer(
		&readWriteCloser{Reader: serverRead, WriteCloser: serverWrite},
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

	sshClient := &SSHClient{sftpClient: sftpClient}
	t.Cleanup(func() {
		_ = sshClient.Close()
		_ = server.Close()
	})
	return sshClient
}

func TestUploadReaderConcurrentOSFileAndEmptyFile(t *testing.T) {
	remoteRoot := t.TempDir()
	client := newTestSFTPSSHClient(t, remoteRoot)

	// 1. Multi-packet *os.File (> 32KB packet size) to exercise ReadFromWithConcurrency
	payload := bytes.Repeat([]byte("datax-sftp-concurrent-upload-0123456789\n"), 8*1024) // ~320KB
	srcFile, err := os.CreateTemp(t.TempDir(), "upload-src-*.bin")
	if err != nil {
		t.Fatalf("CreateTemp failed: %v", err)
	}
	if _, err := srcFile.Write(payload); err != nil {
		t.Fatalf("write temp file failed: %v", err)
	}
	if _, err := srcFile.Seek(0, io.SeekStart); err != nil {
		t.Fatalf("seek temp file failed: %v", err)
	}
	defer srcFile.Close()

	destPath := filepath.ToSlash(filepath.Join(remoteRoot, "nested", "payload.bin"))
	if err := client.UploadReader(srcFile, destPath); err != nil {
		t.Fatalf("UploadReader(os.File) failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(remoteRoot, "nested", "payload.bin"))
	if err != nil {
		t.Fatalf("ReadFile remote dest failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("uploaded payload mismatch: got %d bytes, want %d bytes", len(got), len(payload))
	}

	// 2. Empty (0-byte) upload
	emptyDest := filepath.ToSlash(filepath.Join(remoteRoot, "empty.txt"))
	if err := client.UploadReader(bytes.NewReader(nil), emptyDest); err != nil {
		t.Fatalf("UploadReader(empty) failed: %v", err)
	}
	emptyGot, err := os.ReadFile(filepath.Join(remoteRoot, "empty.txt"))
	if err != nil || len(emptyGot) != 0 {
		t.Fatalf("expected 0-byte remote file, got len=%d err=%v", len(emptyGot), err)
	}
}

func TestUploadReaderRemovesPartialFileOnError(t *testing.T) {
	remoteRoot := t.TempDir()
	client := newTestSFTPSSHClient(t, remoteRoot)

	destPath := filepath.ToSlash(filepath.Join(remoteRoot, "partial.bin"))
	err := client.UploadReader(&errAfterDataReader{}, destPath)
	if err == nil || !strings.Contains(err.Error(), "broken pipe") {
		t.Fatalf("expected upload error containing 'broken pipe', got: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(remoteRoot, "partial.bin")); !os.IsNotExist(statErr) {
		t.Fatalf("expected partial remote file to be removed on error, statErr=%v", statErr)
	}
}

type blockingReader struct {
	started chan struct{}
	unblock chan struct{}
}

func (r *blockingReader) Read(p []byte) (int, error) {
	select {
	case <-r.started:
	default:
		close(r.started)
	}
	<-r.unblock
	return 0, errors.New("canceled")
}

func TestUploadReaderUnblocksOnContextCancelClose(t *testing.T) {
	remoteRoot := t.TempDir()
	client := newTestSFTPSSHClient(t, remoteRoot)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := &blockingReader{
		started: make(chan struct{}),
		unblock: make(chan struct{}),
	}
	stop := context.AfterFunc(ctx, func() {
		_ = client.Close()
		close(reader.unblock)
	})
	defer stop()

	done := make(chan error, 1)
	go func() {
		destPath := filepath.ToSlash(filepath.Join(remoteRoot, "aborted.bin"))
		done <- client.UploadReader(reader, destPath)
	}()

	<-reader.started
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatalf("expected UploadReader to fail after context cancel")
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("UploadReader did not return promptly after context cancel")
	}
}
