package services

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClampChunkSize(t *testing.T) {
	cases := []struct {
		in   int64
		want int64
	}{
		{0, DefaultUploadChunkSize},
		{-100, DefaultUploadChunkSize},
		{1024, MinUploadChunkSize},
		{MinUploadChunkSize, MinUploadChunkSize},
		{1024 * 1024, 1024 * 1024},
		{MaxUploadChunkSize, MaxUploadChunkSize},
		{MaxUploadChunkSize * 2, MaxUploadChunkSize},
	}
	for _, tc := range cases {
		if got := ClampChunkSize(tc.in); got != tc.want {
			t.Errorf("ClampChunkSize(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func assertNoUploadingTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s) failed: %v", dir, err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".uploading.") {
			t.Fatalf("unexpected leftover temp file in %s: %s", dir, e.Name())
		}
	}
}

func TestChunkUploadMultiChunkAndAtomicRename(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	// Pre-create an existing destination file to verify atomic overwrite
	destDir := filepath.Join(remoteRoot, "uploads")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(destDir, "data.bin"), []byte("old-content"), 0o644); err != nil {
		t.Fatalf("WriteFile existing failed: %v", err)
	}

	// Build a multi-chunk payload (~700KB > 256KB min chunk size)
	payload := bytes.Repeat([]byte("chunk-upload-zero-copy-0123456789ABCDEF\n"), 18*1024)
	totalSize := int64(len(payload))

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 1, 42, filepath.ToSlash(destDir), "data.bin", totalSize, MinUploadChunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if initRes.ChunkSize != MinUploadChunkSize {
		t.Fatalf("expected chunkSize=%d, got %d", MinUploadChunkSize, initRes.ChunkSize)
	}

	// Stream chunks sequentially
	var offset int64
	chunkCount := 0
	for offset < totalSize {
		end := offset + initRes.ChunkSize
		if end > totalSize {
			end = totalSize
		}
		chunk := payload[offset:end]
		written, gotTotal, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 1, 42, offset, bytes.NewReader(chunk), int64(len(chunk)))
		if err != nil {
			t.Fatalf("WriteChunk(offset=%d) failed: %v", offset, err)
		}
		if gotTotal != totalSize || written != end {
			t.Fatalf("unexpected progress: written=%d want=%d total=%d", written, end, gotTotal)
		}
		offset = end
		chunkCount++
	}
	if chunkCount < 2 {
		t.Fatalf("expected multi-chunk upload (>=2 chunks), got %d", chunkCount)
	}

	// Complete and verify atomic rename + content equality + no leftover temp file
	compRes, err := mgr.Complete(initRes.UploadID, 1, 42)
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if compRes.Size != totalSize {
		t.Fatalf("Complete size mismatch: got %d, want %d", compRes.Size, totalSize)
	}
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected 0 active sessions after Complete, got %d", mgr.ActiveCount())
	}

	got, err := os.ReadFile(filepath.Join(destDir, "data.bin"))
	if err != nil {
		t.Fatalf("ReadFile final dest failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("final file content mismatch: got %d bytes, want %d bytes", len(got), len(payload))
	}
	assertNoUploadingTempFiles(t, destDir)
}

func TestChunkUploadZeroByteFile(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 2, 10, filepath.ToSlash(remoteRoot), "empty.txt", 0, 0)
	if err != nil {
		t.Fatalf("Init 0-byte failed: %v", err)
	}

	compRes, err := mgr.Complete(initRes.UploadID, 2, 10)
	if err != nil {
		t.Fatalf("Complete 0-byte failed: %v", err)
	}
	if compRes.Size != 0 {
		t.Fatalf("expected size=0, got %d", compRes.Size)
	}

	got, err := os.ReadFile(filepath.Join(remoteRoot, "empty.txt"))
	if err != nil || len(got) != 0 {
		t.Fatalf("expected 0-byte file on disk, got len=%d err=%v", len(got), err)
	}
	assertNoUploadingTempFiles(t, remoteRoot)
}

func TestChunkUploadOffsetMismatchAndOwnership(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	totalSize := MinUploadChunkSize + 10
	chunk0 := bytes.Repeat([]byte("A"), int(MinUploadChunkSize))

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 5, 100, filepath.ToSlash(remoteRoot), "file.bin", totalSize, MinUploadChunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Wrong user or terminal must be rejected with ErrUploadSessionForbidden
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 5, 999, 0, bytes.NewReader(chunk0), int64(len(chunk0))); !errors.Is(err, ErrUploadSessionForbidden) {
		t.Fatalf("expected ErrUploadSessionForbidden for wrong user, got %v", err)
	}
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 6, 100, 0, bytes.NewReader(chunk0), int64(len(chunk0))); !errors.Is(err, ErrUploadSessionForbidden) {
		t.Fatalf("expected ErrUploadSessionForbidden for wrong terminal, got %v", err)
	}

	// Misaligned offset (5 is not a multiple of chunkSize)
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 5, 100, 5, bytes.NewReader([]byte("12345")), 5); !errors.Is(err, ErrUploadOffsetMismatch) {
		t.Fatalf("expected ErrUploadOffsetMismatch for misaligned offset, got %v", err)
	}
	// Out-of-range offset (>= totalSize)
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 5, 100, 2*MinUploadChunkSize, bytes.NewReader([]byte("12345")), 5); !errors.Is(err, ErrUploadOffsetMismatch) {
		t.Fatalf("expected ErrUploadOffsetMismatch for out-of-range offset, got %v", err)
	}

	// Short body (known & unknown Content-Length) must fail with ErrUploadChunkIncomplete and allow retry
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 5, 100, 0, bytes.NewReader([]byte("short")), 5); !errors.Is(err, ErrUploadChunkIncomplete) {
		t.Fatalf("expected ErrUploadChunkIncomplete (known length), got %v", err)
	}
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 5, 100, 0, bytes.NewReader([]byte("short")), -1); !errors.Is(err, ErrUploadChunkIncomplete) {
		t.Fatalf("expected ErrUploadChunkIncomplete (unknown length), got %v", err)
	}

	// Valid first chunk
	if written, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 5, 100, 0, bytes.NewReader(chunk0), int64(len(chunk0))); err != nil || written != MinUploadChunkSize {
		t.Fatalf("expected written=%d, got %d err=%v", MinUploadChunkSize, written, err)
	}

	// Complete with missing second chunk must fail with ErrUploadSizeMismatch and clean temp file
	if _, err := mgr.Complete(initRes.UploadID, 5, 100); !errors.Is(err, ErrUploadSizeMismatch) {
		t.Fatalf("expected ErrUploadSizeMismatch, got %v", err)
	}
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected 0 active sessions after incomplete Complete, got %d", mgr.ActiveCount())
	}
	assertNoUploadingTempFiles(t, remoteRoot)
}

func TestChunkUploadSizeOverflowRejection(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 1, 1, filepath.ToSlash(remoteRoot), "small.bin", 8, MinUploadChunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// 1. Known Content-Length exceeding remaining size
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 1, 1, 0, bytes.NewReader([]byte("123456789")), 9); !errors.Is(err, ErrUploadChunkTooLarge) {
		t.Fatalf("expected ErrUploadChunkTooLarge (known length), got %v", err)
	}

	// 2. Unknown Content-Length (-1, chunked encoding) exceeding remaining size
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 1, 1, 0, bytes.NewReader([]byte("123456789")), -1); !errors.Is(err, ErrUploadChunkTooLarge) {
		t.Fatalf("expected ErrUploadChunkTooLarge (unknown length), got %v", err)
	}

	// 3. Session must still be usable at offset 0 for the exact 8 bytes
	written, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 1, 1, 0, bytes.NewReader([]byte("abcdefgh")), 8)
	if err != nil || written != 8 {
		t.Fatalf("expected valid retry after overflow to succeed, written=%d err=%v", written, err)
	}
	if _, err := mgr.Complete(initRes.UploadID, 1, 1); err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(remoteRoot, "small.bin"))
	if err != nil || string(got) != "abcdefgh" {
		t.Fatalf("unexpected file content: %q err=%v", string(got), err)
	}
}

func TestChunkUploadAbortCleanupAndIdempotency(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 3, 7, filepath.ToSlash(remoteRoot), "abort.bin", MinUploadChunkSize+7, MinUploadChunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 3, 7, MinUploadChunkSize, bytes.NewReader([]byte("partial")), 7); err != nil {
		t.Fatalf("WriteChunk failed: %v", err)
	}

	// Wrong user cannot abort
	if err := mgr.Abort(initRes.UploadID, 3, 99); !errors.Is(err, ErrUploadSessionForbidden) {
		t.Fatalf("expected ErrUploadSessionForbidden, got %v", err)
	}

	// Owner aborts -> temp file removed
	if err := mgr.Abort(initRes.UploadID, 3, 7); err != nil {
		t.Fatalf("Abort failed: %v", err)
	}
	assertNoUploadingTempFiles(t, remoteRoot)
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected 0 active sessions after Abort, got %d", mgr.ActiveCount())
	}

	// Second abort is idempotent
	if err := mgr.Abort(initRes.UploadID, 3, 7); err != nil {
		t.Fatalf("second Abort should be idempotent, got %v", err)
	}
}

func TestChunkUploadIdleTTLCleanup(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(50*time.Millisecond, 15*time.Millisecond)
	defer mgr.Close()

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 4, 8, filepath.ToSlash(remoteRoot), "idle.bin", MinUploadChunkSize+3, MinUploadChunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 4, 8, MinUploadChunkSize, bytes.NewReader([]byte("abc")), 3); err != nil {
		t.Fatalf("WriteChunk failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.ActiveCount() == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected idle session to be cleaned up by TTL, active=%d", mgr.ActiveCount())
	}
	assertNoUploadingTempFiles(t, remoteRoot)

	if _, _, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 4, 8, 0, bytes.NewReader(bytes.Repeat([]byte("x"), int(MinUploadChunkSize))), MinUploadChunkSize); !errors.Is(err, ErrUploadSessionNotFound) {
		t.Fatalf("expected ErrUploadSessionNotFound after TTL expiry, got %v", err)
	}
}

type chunkBlockingReader struct {
	prefix  []byte
	sent    bool
	started chan struct{}
	unblock chan struct{}
}

func (r *chunkBlockingReader) Read(p []byte) (int, error) {
	if !r.sent && len(r.prefix) > 0 {
		r.sent = true
		return copy(p, r.prefix), nil
	}
	select {
	case <-r.started:
	default:
		close(r.started)
	}
	<-r.unblock
	return 0, errors.New("reader unblocked")
}

func TestChunkUploadInFlightContextCancelUnblocksAndAllowsRetry(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	payload := bytes.Repeat([]byte("R"), 1024)
	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 7, 11, filepath.ToSlash(remoteRoot), "inflight-cancel.bin", int64(len(payload)), MinUploadChunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	reader := &chunkBlockingReader{
		prefix:  []byte("partial-data-before-cancel"),
		started: make(chan struct{}),
		unblock: make(chan struct{}),
	}
	defer close(reader.unblock)

	errCh := make(chan error, 1)
	go func() {
		_, _, wErr := mgr.WriteChunk(ctx, initRes.UploadID, 7, 11, 0, reader, -1)
		errCh <- wErr
	}()

	<-reader.started
	cancel()

	select {
	case wErr := <-errCh:
		if !errors.Is(wErr, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", wErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("WriteChunk did not unblock promptly on context cancel")
	}

	// Single chunk cancel keeps the session alive so the client can retry the chunk
	if mgr.ActiveCount() != 1 {
		t.Fatalf("expected session to remain active after single chunk cancel, got %d", mgr.ActiveCount())
	}

	written, total, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 7, 11, 0, bytes.NewReader(payload), int64(len(payload)))
	if err != nil || written != int64(len(payload)) || total != int64(len(payload)) {
		t.Fatalf("retry after cancel failed: written=%d total=%d err=%v", written, total, err)
	}
	if _, err := mgr.Complete(initRes.UploadID, 7, 11); err != nil {
		t.Fatalf("Complete after retry failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(remoteRoot, "inflight-cancel.bin"))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("final file content mismatch after retry: len=%d err=%v", len(got), err)
	}
	assertNoUploadingTempFiles(t, remoteRoot)
}

func TestChunkUploadConcurrentOutOfOrderChunks(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	// 5 chunks (4 full 256KB chunks + 1 tail chunk of 37KB) with unique deterministic byte patterns per chunk
	chunkSize := MinUploadChunkSize
	totalSize := 4*chunkSize + 37*1024
	payload := make([]byte, totalSize)
	for i := range payload {
		payload[i] = byte((i*31 + i/int(chunkSize)*17) & 0xff)
	}

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 9, 20, filepath.ToSlash(remoteRoot), "concurrent.bin", totalSize, chunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Dispatch all 5 chunks concurrently in scrambled order: 4, 2, 0, 3, 1
	order := []int64{4, 2, 0, 3, 1}
	var wg sync.WaitGroup
	errCh := make(chan error, len(order))
	for _, idx := range order {
		idx := idx
		wg.Add(1)
		go func() {
			defer wg.Done()
			off := idx * chunkSize
			end := off + chunkSize
			if end > totalSize {
				end = totalSize
			}
			chunk := payload[off:end]
			_, gotTotal, wErr := mgr.WriteChunk(context.Background(), initRes.UploadID, 9, 20, off, bytes.NewReader(chunk), int64(len(chunk)))
			if wErr != nil {
				errCh <- wErr
				return
			}
			if gotTotal != totalSize {
				errCh <- errors.New("unexpected totalSize")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for wErr := range errCh {
		t.Fatalf("concurrent WriteChunk failed: %v", wErr)
	}

	compRes, err := mgr.Complete(initRes.UploadID, 9, 20)
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if compRes.Size != totalSize {
		t.Fatalf("Complete size mismatch: got %d, want %d", compRes.Size, totalSize)
	}
	got, err := os.ReadFile(filepath.Join(remoteRoot, "concurrent.bin"))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("concurrent out-of-order file content mismatch: got %d bytes, want %d bytes", len(got), len(payload))
	}
	assertNoUploadingTempFiles(t, remoteRoot)
}

func TestChunkUploadIdempotentRetryNoDoubleCount(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	chunkSize := MinUploadChunkSize
	totalSize := chunkSize + 512
	payload := make([]byte, totalSize)
	for i := range payload {
		payload[i] = byte(i % 251)
	}

	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 10, 21, filepath.ToSlash(remoteRoot), "retry.bin", totalSize, chunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Upload chunk 1 (tail) first, then retry chunk 1 twice
	tail := payload[chunkSize:]
	for attempt := 0; attempt < 3; attempt++ {
		written, total, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 10, 21, chunkSize, bytes.NewReader(tail), int64(len(tail)))
		if err != nil {
			t.Fatalf("chunk 1 attempt %d failed: %v", attempt, err)
		}
		if total != totalSize || written != int64(len(tail)) {
			t.Fatalf("attempt %d double-counted written: got %d, want %d", attempt, written, len(tail))
		}
	}

	// Upload chunk 0, then retry chunk 0
	head := payload[:chunkSize]
	for attempt := 0; attempt < 2; attempt++ {
		written, total, err := mgr.WriteChunk(context.Background(), initRes.UploadID, 10, 21, 0, bytes.NewReader(head), int64(len(head)))
		if err != nil {
			t.Fatalf("chunk 0 attempt %d failed: %v", attempt, err)
		}
		if total != totalSize || written != totalSize {
			t.Fatalf("chunk 0 attempt %d unexpected written: got %d, want %d", attempt, written, totalSize)
		}
	}

	if _, err := mgr.Complete(initRes.UploadID, 10, 21); err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(remoteRoot, "retry.bin"))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("retried file content mismatch: len=%d err=%v", len(got), err)
	}
	assertNoUploadingTempFiles(t, remoteRoot)
}

func TestChunkUploadConcurrentAbortUnblocksMultipleActiveWrites(t *testing.T) {
	remoteRoot := t.TempDir()
	mgr := NewChunkUploadManager(time.Minute, time.Minute)
	defer mgr.Close()

	chunkSize := MinUploadChunkSize
	totalSize := 3 * chunkSize
	client := newTestSFTPSSHClient(t, remoteRoot)
	initRes, err := mgr.Init(client, 8, 12, filepath.ToSlash(remoteRoot), "concurrent-abort.bin", totalSize, chunkSize)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	const numWriters = 3
	readers := make([]*chunkBlockingReader, numWriters)
	writeDone := make(chan error, numWriters)
	for i := 0; i < numWriters; i++ {
		readers[i] = &chunkBlockingReader{
			prefix:  []byte("partial-data-before-abort"),
			started: make(chan struct{}),
			unblock: make(chan struct{}),
		}
		defer close(readers[i].unblock)

		idx := int64(i)
		r := readers[i]
		go func() {
			// HTTP context is NOT canceled; only concurrent Abort triggers cancellation
			_, _, wErr := mgr.WriteChunk(context.Background(), initRes.UploadID, 8, 12, idx*chunkSize, r, -1)
			writeDone <- wErr
		}()
	}

	for i := 0; i < numWriters; i++ {
		<-readers[i].started
	}

	// Complete while chunks are actively writing must fail with ErrUploadInProgress and NOT delete session
	if _, err := mgr.Complete(initRes.UploadID, 8, 12); !errors.Is(err, ErrUploadInProgress) {
		t.Fatalf("expected ErrUploadInProgress during active writes, got %v", err)
	}

	// CleanupExpired must skip sessions with activeWrites > 0
	if cleaned := mgr.CleanupExpired(time.Now().Add(10 * time.Hour)); cleaned != 0 {
		t.Fatalf("expected CleanupExpired to skip active session, cleaned=%d", cleaned)
	}

	abortDone := make(chan error, 1)
	go func() {
		abortDone <- mgr.Abort(initRes.UploadID, 8, 12)
	}()

	select {
	case aErr := <-abortDone:
		if aErr != nil {
			t.Fatalf("Abort failed: %v", aErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Abort deadlocked waiting on active WriteChunks")
	}

	for i := 0; i < numWriters; i++ {
		select {
		case wErr := <-writeDone:
			if !errors.Is(wErr, context.Canceled) {
				t.Fatalf("expected active WriteChunk #%d to exit with context.Canceled, got %v", i, wErr)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("active WriteChunk #%d did not unblock after concurrent Abort", i)
		}
	}

	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected 0 active sessions after concurrent Abort, got %d", mgr.ActiveCount())
	}
	assertNoUploadingTempFiles(t, remoteRoot)
}
