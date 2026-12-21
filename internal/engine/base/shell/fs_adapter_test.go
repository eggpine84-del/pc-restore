package shell

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"pc_restore/internal/engine/base/core"
)

func TestWriteAtomicAndSHA256(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sub", "hello.txt")
	payload := []byte("pc-restore-atomic")

	if err := WriteAtomic(target, payload); err != nil {
		t.Fatalf("WriteAtomic 실패: %v", err)
	}
	gotBytes, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile 실패: %v", err)
	}
	if string(gotBytes) != string(payload) {
		t.Fatalf("내용 불일치: got=%q want=%q", gotBytes, payload)
	}
	hash, err := ComputeSHA256(target)
	if err != nil {
		t.Fatalf("ComputeSHA256 실패: %v", err)
	}
	wantHash := "7a558e83a36f7edac0f61fb5ba4b0ba68a7bb4183641da2ae45a4c7c91c59257"
	if hash != wantHash {
		t.Fatalf("해시 불일치: got=%s want=%s", hash, wantHash)
	}
}

func TestCopyAndBackupConflict(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := WriteAtomic(src, []byte("version-1")); err != nil {
		t.Fatalf("원본 생성 실패: %v", err)
	}
	fixedTime := time.Date(2026, 12, 21, 10, 20, 30, 0, time.UTC)

	action, err := BackupAndCopyFile(src, dst, true, fixedTime)
	if err != nil {
		t.Fatalf("초기 복사 실패: %v", err)
	}
	if action != core.ActionCopy {
		t.Fatalf("초기 액션 불일치: got=%s want=%s", action, core.ActionCopy)
	}

	actionSame, err := BackupAndCopyFile(src, dst, true, fixedTime)
	if err != nil {
		t.Fatalf("동일 파일 스킵 실패: %v", err)
	}
	if actionSame != core.ActionSkip {
		t.Fatalf("스킵 액션 불일치: got=%s want=%s", actionSame, core.ActionSkip)
	}

	if err := WriteAtomic(src, []byte("version-2-longer")); err != nil {
		t.Fatalf("원본 갱신 실패: %v", err)
	}
	actionReplace, err := BackupAndCopyFile(src, dst, true, fixedTime)
	if err != nil {
		t.Fatalf("대피 복사 실패: %v", err)
	}
	if actionReplace != core.ActionBackupAndCopy {
		t.Fatalf("교체 액션 불일치: got=%s want=%s", actionReplace, core.ActionBackupAndCopy)
	}

	bakPath := dst + ".bak_20261221_102030"
	bakData, err := os.ReadFile(bakPath)
	if err != nil {
		t.Fatalf("대피 파일 누락(%s): %v", bakPath, err)
	}
	if string(bakData) != "version-1" {
		t.Fatalf("대피 내용 불일치: got=%q want=%q", bakData, "version-1")
	}

	// 원본 미존재 시 기존 대상 파일 보존 확인
	missingSrc := filepath.Join(dir, "missing.txt")
	_, missingErr := BackupAndCopyFile(missingSrc, dst, false, fixedTime)
	if missingErr == nil {
		t.Fatalf("원본 미존재 에러가 반환되지 않음")
	}
	stillThere, err := os.ReadFile(dst)
	if err != nil || string(stillThere) != "version-2-longer" {
		t.Fatalf("원본 미존재 시 기존 파일 훼손: got=%q err=%v", stillThere, err)
	}
}

func TestSaveAndLoadManifest(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 21, 11, 0, 0, 0, time.UTC)
	want := core.NewManifest(now, core.ModeBackup, "HOST-1", []core.ItemResult{
		{ItemID: 1, Code: "personal", Copied: 2, Skipped: 0, Failed: 0, FailedPaths: []string{}, Files: []core.FileRecord{}},
	})
	if err := SaveManifest(dir, want); err != nil {
		t.Fatalf("SaveManifest 실패: %v", err)
	}
	got, err := LoadManifest(dir)
	if err != nil {
		t.Fatalf("LoadManifest 실패: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Manifest 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}
}
