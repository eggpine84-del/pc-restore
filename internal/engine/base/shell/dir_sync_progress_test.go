package shell

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"

	"pc_restore/internal/engine/base/core"
)

type progressEvent struct {
	rel  string
	size int64
}

func writeTestBytes(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("폴더 생성 실패: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("파일 생성 실패: %v", err)
	}
}

func sortEvents(events []progressEvent) {
	sort.Slice(events, func(i, j int) bool {
		return events[i].rel < events[j].rel
	})
}

func TestCountDirStatsAndProgressCallbacks(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	bakDir := filepath.Join(root, "bak")
	dstDir := filepath.Join(root, "dst")

	writeTestBytes(t, filepath.Join(srcDir, "alpha.txt"), []byte("12345"))
	writeTestBytes(t, filepath.Join(srcDir, "sub", "beta.txt"), []byte("1234567"))
	writeTestBytes(t, filepath.Join(srcDir, "skip.tmp"), []byte("999"))

	excludeTmp := func(rel string, _ bool) bool {
		return filepath.Ext(rel) == ".tmp"
	}

	gotStats, err := CountDirStats(srcDir, excludeTmp)
	if err != nil {
		t.Fatalf("CountDirStats 실패: %v", err)
	}
	wantStats := core.DirStats{FileCount: 2, TotalBytes: 12}
	if gotStats != wantStats {
		t.Fatalf("CountDirStats = %+v, want %+v", gotStats, wantStats)
	}

	wantEvents := []progressEvent{
		{rel: "alpha.txt", size: 5},
		{rel: "sub/beta.txt", size: 7},
	}

	var backupEvents []progressEvent
	bakRes, bakErr := BackupDir(DirSyncRequest{
		ItemID:    1,
		Code:      "test",
		SourceDir: srcDir,
		DestDir:   bakDir,
		Exclude:   excludeTmp,
		OnProgress: func(relPath string, sizeBytes int64) {
			backupEvents = append(backupEvents, progressEvent{rel: relPath, size: sizeBytes})
		},
	})
	if bakErr != nil || bakRes.Copied != 2 || bakRes.Failed != 0 {
		t.Fatalf("BackupDir 결과 오류: res=%+v err=%v", bakRes, bakErr)
	}
	sortEvents(backupEvents)
	if !reflect.DeepEqual(backupEvents, wantEvents) {
		t.Fatalf("백업 진행 콜백 불일치: got=%+v want=%+v", backupEvents, wantEvents)
	}

	var restoreEvents []progressEvent
	rstRes, rstErr := RestoreDir(DirSyncRequest{
		ItemID:     1,
		Code:       "test",
		SourceDir:  bakDir,
		DestDir:    dstDir,
		SkipIfSame: true,
		Now:        time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC),
		OnProgress: func(relPath string, sizeBytes int64) {
			restoreEvents = append(restoreEvents, progressEvent{rel: relPath, size: sizeBytes})
		},
	})
	if rstErr != nil || rstRes.Copied != 2 || rstRes.Failed != 0 {
		t.Fatalf("RestoreDir 결과 오류: res=%+v err=%v", rstRes, rstErr)
	}
	sortEvents(restoreEvents)
	if !reflect.DeepEqual(restoreEvents, wantEvents) {
		t.Fatalf("복원 진행 콜백 불일치: got=%+v want=%+v", restoreEvents, wantEvents)
	}
}
