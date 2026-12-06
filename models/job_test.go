package models

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestJobHistoryAppendLogRoundTripAndLegacyCompat(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "job_1_1.json")

	jh := &JobHistory{
		JobID:     1,
		StartTime: time.Now(),
		LogPath:   logPath,
	}

	// Append multiple chunks (stdout + stderr + secret redaction)
	if err := jh.AppendLogToFile("line1\n", ""); err != nil {
		t.Fatalf("append 1 failed: %v", err)
	}
	if err := jh.AppendLogToFile("password=supersecret\n", "err1\n"); err != nil {
		t.Fatalf("append 2 failed: %v", err)
	}
	if err := jh.AppendLogToFile("", "err2\n"); err != nil {
		t.Fatalf("append 3 failed: %v", err)
	}

	reader := &JobHistory{LogPath: logPath}
	if err := reader.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	if !strings.HasPrefix(reader.Output, "line1\n") {
		t.Fatalf("unexpected output: %q", reader.Output)
	}
	if strings.Contains(reader.Output, "supersecret") {
		t.Fatalf("expected secret to be redacted in output: %q", reader.Output)
	}
	if reader.Error != "err1\nerr2\n" {
		t.Fatalf("unexpected error log: got %q, want %q", reader.Error, "err1\nerr2\n")
	}
}

func TestJobHistoryLegacyPrettyJSONAndAppend(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "legacy.json")

	legacyData, err := json.MarshalIndent(JobLogData{
		Output: "legacy-out\n",
		Error:  "legacy-err\n",
	}, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	if err := os.WriteFile(logPath, legacyData, 0600); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	// Read pure legacy JSON
	jh := &JobHistory{LogPath: logPath}
	if err := jh.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile legacy failed: %v", err)
	}
	if jh.Output != "legacy-out\n" || jh.Error != "legacy-err\n" {
		t.Fatalf("legacy mismatch: output=%q error=%q", jh.Output, jh.Error)
	}

	// Append NDJSON chunks onto legacy file and read back
	if err := jh.AppendLogToFile("appended-out\n", "appended-err\n"); err != nil {
		t.Fatalf("AppendLogToFile onto legacy failed: %v", err)
	}
	if err := jh.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile mixed failed: %v", err)
	}
	if jh.Output != "legacy-out\nappended-out\n" {
		t.Fatalf("mixed output mismatch: %q", jh.Output)
	}
	if jh.Error != "legacy-err\nappended-err\n" {
		t.Fatalf("mixed error mismatch: %q", jh.Error)
	}
}

func TestJobHistoryConcurrentAppendRace(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "concurrent.json")

	const workers = 8
	const perWorker = 25
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			jh := &JobHistory{
				ID:        42,
				JobID:     7,
				StartTime: time.Unix(1700000000, 0),
				LogPath:   logPath,
			}
			for i := 0; i < perWorker; i++ {
				if err := jh.AppendLogToFile("o", "e"); err != nil {
					t.Errorf("concurrent append failed: %v", err)
				}
			}
		}()
	}
	wg.Wait()

	reader := &JobHistory{LogPath: logPath}
	if err := reader.ReadLogFromFile(); err != nil {
		t.Fatalf("ReadLogFromFile failed: %v", err)
	}
	wantLen := workers * perWorker
	if len(reader.Output) != wantLen || len(reader.Error) != wantLen {
		t.Fatalf("concurrent append lost data: output=%d error=%d want=%d",
			len(reader.Output), len(reader.Error), wantLen)
	}
}

func TestJobAndHistoryIndexTags(t *testing.T) {
	jobType := reflect.TypeOf(Job{})
	statusField, ok := jobType.FieldByName("Status")
	if !ok || !strings.Contains(statusField.Tag.Get("gorm"), "index") {
		t.Fatalf("Job.Status missing gorm index tag: %q", statusField.Tag.Get("gorm"))
	}

	histType := reflect.TypeOf(JobHistory{})
	for _, fieldName := range []string{"JobID", "Status", "StartTime", "LogPath", "CreatedAt"} {
		f, ok := histType.FieldByName(fieldName)
		if !ok || !strings.Contains(f.Tag.Get("gorm"), "index") {
			t.Fatalf("JobHistory.%s missing gorm index tag: %q", fieldName, f.Tag.Get("gorm"))
		}
	}
}
