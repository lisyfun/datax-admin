package services

import (
	"sync"
	"testing"
	"time"
)

func TestGetOnlineUserCount_ConcurrentExpirationRaceFree(t *testing.T) {
	onlineUsersLock.Lock()
	onlineUsers = make(map[uint]time.Time)
	for i := uint(1); i <= 50; i++ {
		onlineUsers[i] = time.Now().Add(-31 * time.Minute)
	}
	for i := uint(51); i <= 75; i++ {
		onlineUsers[i] = time.Now()
	}
	onlineUsersLock.Unlock()
	defer func() {
		onlineUsersLock.Lock()
		onlineUsers = make(map[uint]time.Time)
		onlineUsersLock.Unlock()
	}()

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				_ = GetOnlineUserCount()
				UpdateUserOnlineStatus(uint(100 + id))
				RemoveUserOnlineStatus(uint(100 + id))
			}
		}(g)
	}
	wg.Wait()

	if got := GetOnlineUserCount(); got != 25 {
		t.Fatalf("expected 25 active online users after cleanup, got %d", got)
	}
}

func TestVersionQueryAndTrendExprDialects(t *testing.T) {
	cases := []struct {
		dialect     string
		wantVersion string
		wantExpr    string
	}{
		{"", "SELECT VERSION()", "DATE_FORMAT(created_at, '%Y-%m-%d')"},
		{"mysql", "SELECT VERSION()", "DATE_FORMAT(created_at, '%Y-%m-%d')"},
		{"postgres", "SELECT version()", "TO_CHAR(created_at, 'YYYY-MM-DD')"},
		{"postgresql", "SELECT version()", "TO_CHAR(created_at, 'YYYY-MM-DD')"},
		{"gaussdb", "SELECT version()", "TO_CHAR(created_at, 'YYYY-MM-DD')"},
	}
	for _, tc := range cases {
		if got := versionQueryForDBType(tc.dialect); got != tc.wantVersion {
			t.Errorf("versionQueryForDBType(%q) = %q, want %q", tc.dialect, got, tc.wantVersion)
		}
		if got := jobTrendDateExpr(tc.dialect); got != tc.wantExpr {
			t.Errorf("jobTrendDateExpr(%q) = %q, want %q", tc.dialect, got, tc.wantExpr)
		}
	}
}

func TestDashboardService_StopIdempotent(t *testing.T) {
	s := &DashboardService{stopChan: make(chan struct{})}
	s.Stop()
	s.Stop() // must not panic
}
