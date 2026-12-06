package controllers

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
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
