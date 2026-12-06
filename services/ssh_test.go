package services

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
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
