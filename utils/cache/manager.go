package cache

import (
	"sync"
	"time"
)

var (
	// 全局缓存管理器实例
	globalManager *Manager
	once          sync.Once
)

// CacheInterface 缓存接口
type CacheInterface interface {
	Clear()
	Cleanup()
	GetItemCount() int
}

// Manager 缓存管理器
type Manager struct {
	caches     map[string]CacheInterface
	mu         sync.RWMutex
	interval   time.Duration
	intervalCh chan time.Duration
	stopChan   chan struct{}
	stopOnce   sync.Once
}

// GetManager 获取全局缓存管理器实例
func GetManager() *Manager {
	once.Do(func() {
		globalManager = &Manager{
			caches:     make(map[string]CacheInterface),
			interval:   5 * time.Minute, // 默认清理间隔
			intervalCh: make(chan time.Duration, 1),
			stopChan:   make(chan struct{}),
		}
		go globalManager.startCleanup()
	})
	return globalManager
}

// GetOrCreate 获取或创建缓存
func GetOrCreate[T any](name string) *Cache[T] {
	mgr := GetManager()
	mgr.mu.Lock()
	defer mgr.mu.Unlock()

	if c, ok := mgr.caches[name]; ok {
		if typedCache, ok := c.(*Cache[T]); ok {
			return typedCache
		}
		// 如果类型不匹配，删除旧缓存（托管缓存无独立协程，不会泄漏）
		delete(mgr.caches, name)
	}

	c := newManagedCache[T]()
	mgr.caches[name] = c
	return c
}

// SetCleanupInterval 线程安全地设置清理间隔并通知后台清理协程重置 ticker。
func (m *Manager) SetCleanupInterval(interval time.Duration) {
	if interval <= 0 {
		return
	}
	m.mu.Lock()
	m.interval = interval
	m.mu.Unlock()

	if m.intervalCh != nil {
		select {
		case m.intervalCh <- interval:
		default:
			select {
			case <-m.intervalCh:
			default:
			}
			select {
			case m.intervalCh <- interval:
			default:
			}
		}
	}
}

// Stop 停止缓存管理器的后台清理协程（幂等）。
func (m *Manager) Stop() {
	if m == nil || m.stopChan == nil {
		return
	}
	m.stopOnce.Do(func() {
		close(m.stopChan)
	})
}

// Clear 清空所有缓存
func (m *Manager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, cache := range m.caches {
		cache.Clear()
	}
}

// startCleanup 启动定期清理
func (m *Manager) startCleanup() {
	m.mu.RLock()
	interval := m.interval
	m.mu.RUnlock()
	if interval <= 0 {
		interval = 5 * time.Minute
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.cleanup()
		case newInterval := <-m.intervalCh:
			if newInterval > 0 {
				ticker.Reset(newInterval)
			}
		case <-m.stopChan:
			return
		}
	}
}

// cleanup 清理所有缓存中的过期项
func (m *Manager) cleanup() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, cache := range m.caches {
		cache.Cleanup()
	}
}

// Stats 缓存统计信息
type Stats struct {
	CacheCount  int            // 缓存实例数量
	ItemsCount  map[string]int // 每个缓存中的项目数量
	TotalItems  int            // 所有缓存中的总项目数量
	MemoryUsage int64          // 预估内存使用量（字节）
	CreatedTime time.Time      // 缓存管理器创建时间
	LastCleanup time.Time      // 最后一次清理时间
}

// GetStats 获取缓存统计信息
func (m *Manager) GetStats() Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := Stats{
		CacheCount:  len(m.caches),
		ItemsCount:  make(map[string]int),
		CreatedTime: time.Now(),
	}

	for name, cache := range m.caches {
		itemCount := cache.GetItemCount()
		stats.ItemsCount[name] = itemCount
		stats.TotalItems += itemCount
	}

	return stats
}
