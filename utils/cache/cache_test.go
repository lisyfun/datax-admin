package cache

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestCache_SetGetExpireAndStop(t *testing.T) {
	c := NewCache[string](20 * time.Millisecond)
	defer c.Stop()

	c.Set("k1", "v1", 50*time.Millisecond)
	if v, ok := c.Get("k1"); !ok || v != "v1" {
		t.Fatalf("expected (v1, true), got (%q, %v)", v, ok)
	}

	time.Sleep(80 * time.Millisecond)
	if _, ok := c.Get("k1"); ok {
		t.Fatalf("expected expired key to be absent")
	}

	c.Stop()
	c.Stop() // idempotent
}

func TestManager_NoDoubleTickerAndConcurrentSetInterval(t *testing.T) {
	mgr := GetManager()
	before := runtime.NumGoroutine()

	// 创建并按不同类型覆盖同名缓存，托管缓存不应派生独立 goroutine
	_ = GetOrCreate[string]("test_no_leak")
	_ = GetOrCreate[int]("test_no_leak")
	_ = GetOrCreate[bool]("test_no_leak_2")

	after := runtime.NumGoroutine()
	if after > before+1 {
		t.Fatalf("managed caches should not spawn per-cache goroutines: before=%d after=%d", before, after)
	}

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			mgr.SetCleanupInterval(time.Duration(idx+1) * time.Minute)
			_ = mgr.GetStats()
		}(i)
	}
	wg.Wait()
}
