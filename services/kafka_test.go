package services

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
)

type fakeKafkaReader struct {
	messages []kafka.Message
	idx      int
	delay    time.Duration
	errAt    int
	err      error
}

func (f *fakeKafkaReader) ReadMessage(ctx context.Context) (kafka.Message, error) {
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return kafka.Message{}, ctx.Err()
		}
	}
	if f.err != nil && f.idx == f.errAt {
		return kafka.Message{}, f.err
	}
	if f.idx >= len(f.messages) {
		<-ctx.Done()
		return kafka.Message{}, ctx.Err()
	}
	msg := f.messages[f.idx]
	f.idx++
	return msg, nil
}

func TestConsumeFromReader_FilterReturnsWithoutIdleStall(t *testing.T) {
	reader := &fakeKafkaReader{
		messages: []kafka.Message{
			{Partition: 0, Offset: 10, Key: []byte("skip"), Value: []byte(`{"msgType":"A","msgData":{"x":1}}`)},
			{Partition: 0, Offset: 11, Key: []byte("match-1"), Value: []byte(`{"msgType":"B","msgData":{"x":2}}`)},
			{Partition: 0, Offset: 12, Key: []byte("skip"), Value: []byte("nope")},
			{Partition: 0, Offset: 13, Key: []byte("match-2"), Value: []byte("plain")},
		},
	}

	start := time.Now()
	msgs, err := consumeFromReader(
		context.Background(),
		reader,
		10,
		2,
		"match",
		"",
		2*time.Second,
		200*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 filtered messages, got %d", len(msgs))
	}
	if msgs[0].Offset != 11 || msgs[0].MsgType != "B" || msgs[1].Offset != 13 {
		t.Fatalf("unexpected messages: %+v", msgs)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("expected prompt return without idle stall, took %v", elapsed)
	}
}

func TestConsumeFromReader_IdleTimeoutNoGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()

	reader := &fakeKafkaReader{
		messages: []kafka.Message{
			{Partition: 0, Offset: 1, Key: []byte("k1"), Value: []byte("v1")},
			{Partition: 0, Offset: 2, Key: []byte("k2"), Value: []byte("v2")},
		},
		delay: 120 * time.Millisecond,
	}

	msgs, err := consumeFromReader(
		context.Background(),
		reader,
		1,
		10,
		"",
		"",
		50*time.Millisecond,
		500*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 0 {
		t.Fatalf("expected 0 messages before idle timeout, got %d", len(msgs))
	}

	// consumeFromReader 已等待 readerDone，此处不应残留 goroutine
	time.Sleep(20 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before+2 {
		t.Fatalf("potential goroutine leak: before=%d after=%d", before, after)
	}
}

func TestConsumeFromReader_ErrorPropagation(t *testing.T) {
	wantErr := errors.New("broker disconnected")
	reader := &fakeKafkaReader{
		errAt: 0,
		err:   wantErr,
	}

	msgs, err := consumeFromReader(
		context.Background(),
		reader,
		0,
		5,
		"",
		"",
		500*time.Millisecond,
		200*time.Millisecond,
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got msgs=%v err=%v", wantErr, msgs, err)
	}
}

func TestKafkaBackgroundWorkers_StopIdempotent(t *testing.T) {
	ks := NewKafkaService()
	ks.StartClusterHealthCheck(10 * time.Minute)
	ks.StopHealthCheck()
	ks.StopHealthCheck()

	ts := NewKafkaTopicService(ks)
	ts.StartTopicSyncTask(5 * time.Minute)
	ts.StopTopicSyncTask()
	ts.StopTopicSyncTask()
}
