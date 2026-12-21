package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"pc_restore/internal/engine/base/core"
)

func TestDirSyncBackupAndRestore(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	bakDir := filepath.Join(root, "bak")
	dstDir := filepath.Join(root, "dst")

	if err := WriteAtomic(filepath.Join(srcDir, "a.txt"), []byte("alpha")); err != nil {
		t.Fatalf("테스트 파일 생성 실패: %v", err)
	}
	if err := WriteAtomic(filepath.Join(srcDir, "skipme", "b.txt"), []byte("beta")); err != nil {
		t.Fatalf("제외 파일 생성 실패: %v", err)
	}

	size, err := CalcDirSize(srcDir, func(rel string, _ bool) bool {
		return filepath.ToSlash(rel) == "skipme" || filepath.ToSlash(rel) == "skipme/b.txt"
	})
	if err != nil {
		t.Fatalf("CalcDirSize 실패: %v", err)
	}
	if size != 5 {
		t.Fatalf("크기 불일치: got=%d want=5", size)
	}

	req := DirSyncRequest{
		ItemID:     1,
		Code:       "test",
		SourceDir:  srcDir,
		DestDir:    bakDir,
		SkipIfSame: false,
		Now:        time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC),
		Exclude: func(rel string, _ bool) bool {
			return filepath.ToSlash(rel) == "skipme" || filepath.ToSlash(rel) == "skipme/b.txt"
		},
	}
	bakRes, err := BackupDir(req)
	if err != nil {
		t.Fatalf("BackupDir 실패: %v", err)
	}
	if bakRes.Copied != 1 || bakRes.Failed != 0 || len(bakRes.Files) != 1 {
		t.Fatalf("백업 결과 불일치: %+v", bakRes)
	}

	if err := WriteAtomic(filepath.Join(dstDir, "a.txt"), []byte("old-alpha")); err != nil {
		t.Fatalf("기존 파일 생성 실패: %v", err)
	}
	restoreReq := DirSyncRequest{
		ItemID:     1,
		Code:       "test",
		SourceDir:  bakDir,
		DestDir:    dstDir,
		SkipIfSame: true,
		Now:        time.Date(2026, 12, 21, 12, 5, 0, 0, time.UTC),
	}
	res, err := RestoreDir(restoreReq)
	if err != nil {
		t.Fatalf("RestoreDir 실패: %v", err)
	}
	if res.Copied != 1 || res.Skipped != 0 || res.Failed != 0 {
		t.Fatalf("복원 결과 불일치: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dstDir, "a.txt"+core.BackupSuffixPrefix+"20261221_120500")); err != nil {
		t.Fatalf("충돌 대피 파일 미생성: %v", err)
	}
}
