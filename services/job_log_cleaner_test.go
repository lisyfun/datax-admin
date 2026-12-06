package services

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNextDailyCleanupDelay(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)

	cases := []struct {
		name      string
		now       time.Time
		wantDelay time.Duration
	}{
		{
			name:      "before_2am_same_day",
			now:       time.Date(2026, 5, 10, 0, 30, 0, 0, loc),
			wantDelay: 90 * time.Minute,
		},
		{
			name:      "exactly_2am_schedules_next_day",
			now:       time.Date(2026, 5, 10, 2, 0, 0, 0, loc),
			wantDelay: 24 * time.Hour,
		},
		{
			name:      "afternoon_schedules_next_day_2am",
			now:       time.Date(2026, 5, 10, 15, 0, 0, 0, loc),
			wantDelay: 11 * time.Hour,
		},
		{
			name:      "late_night_schedules_next_day_2am",
			now:       time.Date(2026, 5, 10, 23, 45, 0, 0, loc),
			wantDelay: 2*time.Hour + 15*time.Minute,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := nextDailyCleanupDelay(tc.now, jobLogCleanupHour)
			if got != tc.wantDelay {
				t.Errorf("nextDailyCleanupDelay(%v) = %v, want %v", tc.now, got, tc.wantDelay)
			}
		})
	}
}

func TestJobLogCleaner_PathContainment(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)

	outsideFile := filepath.Join(workDir, "outside.txt")
	if err := os.WriteFile(outsideFile, []byte("keep"), 0600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}

	if err := removeJobLogFile(outsideFile); err == nil {
		t.Fatalf("expected error removing file outside logs/jobs")
	}
	if _, err := os.Stat(outsideFile); err != nil {
		t.Fatalf("outside file should remain intact: %v", err)
	}

	insideDir := filepath.Join(workDir, "logs", "jobs")
	if err := os.MkdirAll(insideDir, 0750); err != nil {
		t.Fatalf("mkdir logs/jobs: %v", err)
	}
	insideFile := filepath.Join(insideDir, "job_1.json")
	if err := os.WriteFile(insideFile, []byte("{}"), 0600); err != nil {
		t.Fatalf("write inside file: %v", err)
	}
	if err := removeJobLogFile(insideFile); err != nil {
		t.Fatalf("expected inside file removal to succeed: %v", err)
	}
	if _, err := os.Stat(insideFile); !os.IsNotExist(err) {
		t.Fatalf("expected inside file to be removed")
	}
}

func TestJobLogCleaner_StopIdempotent(t *testing.T) {
	c := NewJobLogCleaner(7 * 24 * time.Hour)
	c.Stop()
	c.Stop()
}
