package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/personal/core"
)

func TestPersonalEstimateBackupRestore(t *testing.T) {
	root := t.TempDir()
	desktop := filepath.Join(root, "Desktop")
	docs := filepath.Join(root, "Documents")
	downloads := filepath.Join(root, "Downloads")
	pictures := filepath.Join(root, "Pictures")
	kakao := filepath.Join(docs, core.KakaoTalkDefaultRel)
	backupRoot := filepath.Join(root, "backup")

	if err := baseshell.WriteAtomic(filepath.Join(desktop, "memo.txt"), []byte("hello")); err != nil {
		t.Fatalf("바탕화면 파일 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(filepath.Join(docs, "work.hwp"), []byte("123456")); err != nil {
		t.Fatalf("문서 파일 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(filepath.Join(docs, "My Games", "game.sav"), []byte("skip-game")); err != nil {
		t.Fatalf("게임 세이브 파일 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(filepath.Join(kakao, "chat.jpg"), []byte("imgdata")); err != nil {
		t.Fatalf("카카오톡 파일 생성 실패: %v", err)
	}

	folders := basecore.KnownFolderPaths{
		Desktop:   desktop,
		Documents: docs,
		Downloads: downloads,
		Pictures:  pictures,
	}
	plan := core.BuildPersonalPlan(folders, "")

	size, err := EstimateSize(plan)
	if err != nil {
		t.Fatalf("EstimateSize 실패: %v", err)
	}
	// memo(5) + work(6) + chat(7) = 18 (My Games 제외, 카카오톡 중복 제외)
	if size != 18 {
		t.Fatalf("예상 용량 불일치: got=%d want=18", size)
	}

	bakRes, err := Backup(plan, backupRoot)
	if err != nil {
		t.Fatalf("Backup 실패: %v", err)
	}
	if bakRes.Copied != 3 || bakRes.Failed != 0 || len(bakRes.Files) != 3 {
		t.Fatalf("백업 통계 불일치: %+v", bakRes)
	}

	// 동일 파일 상태에서 복원 -> 3건 모두 Skip
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	skipRes, err := Restore(plan, backupRoot, now)
	if err != nil {
		t.Fatalf("동일 파일 복원 실패: %v", err)
	}
	if skipRes.Skipped != 3 || skipRes.Copied != 0 || skipRes.Failed != 0 {
		t.Fatalf("동일 파일 스킵 통계 불일치: %+v", skipRes)
	}

	// 바탕화면 파일 변경 후 복원 -> 1건 대피 복원, 2건 스킵
	if err := baseshell.WriteAtomic(filepath.Join(desktop, "memo.txt"), []byte("changed-longer")); err != nil {
		t.Fatalf("변경 파일 쓰기 실패: %v", err)
	}
	restoreRes, err := Restore(plan, backupRoot, now)
	if err != nil {
		t.Fatalf("변경 파일 복원 실패: %v", err)
	}
	if restoreRes.Copied != 1 || restoreRes.Skipped != 2 || restoreRes.Failed != 0 {
		t.Fatalf("충돌 복원 통계 불일치: %+v", restoreRes)
	}
	bakFile := filepath.Join(desktop, "memo.txt"+basecore.BackupSuffixPrefix+"20261221_140000")
	if _, err := os.Stat(bakFile); err != nil {
		t.Fatalf("대피 파일 누락(%s): %v", bakFile, err)
	}
}
