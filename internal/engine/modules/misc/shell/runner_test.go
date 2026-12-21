package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/misc/core"
)

func TestMiscEstimateBackupAndRestore(t *testing.T) {
	root := t.TempDir()
	folders := basecore.KnownFolderPaths{
		Documents:    filepath.Join(root, "Documents"),
		LocalAppData: filepath.Join(root, "Local"),
		UserProfile:  filepath.Join(root, "Profile"),
	}
	plan, err := core.BuildMiscPlan(folders, filepath.Join(root, "backup"))
	if err != nil {
		t.Fatalf("BuildMiscPlan 실패: %v", err)
	}

	fontFile := filepath.Join(plan.UserFontsDir, "CustomSub", "Custom.ttf")
	stickyDB := filepath.Join(plan.StickyDir, "plum.sqlite")
	stickyWAL := filepath.Join(plan.StickyDir, "plum.sqlite-wal")
	saveFile := filepath.Join(plan.MyGamesDir, "RPG", "slot1.sav")
	if err := baseshell.WriteAtomic(fontFile, []byte("font")); err != nil {
		t.Fatalf("폰트 모의 파일 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(filepath.Join(plan.UserFontsDir, "ignore.txt"), []byte("nope")); err != nil {
		t.Fatalf("제외 파일 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(stickyDB, []byte("sqlite")); err != nil {
		t.Fatalf("스티커 메모 모의 파일 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(saveFile, []byte("save123")); err != nil {
		t.Fatalf("세이브 모의 파일 생성 실패: %v", err)
	}

	size, err := EstimateSize(plan)
	if err != nil {
		t.Fatalf("EstimateSize 실패: %v", err)
	}
	// font(4) + sqlite(6) + save123(7) = 17 (하위 폴더 폰트 포함!)
	if size != 17 {
		t.Fatalf("예상 용량 불일치: got=%d want=17", size)
	}

	bakRes, err := Backup(plan)
	if err != nil {
		t.Fatalf("Backup 실패: %v", err)
	}
	if bakRes.Copied != 3 || bakRes.Failed != 0 || len(bakRes.Files) != 3 {
		t.Fatalf("백업 통계 불일치: %+v", bakRes)
	}
	foundGameRel := false
	for _, f := range bakRes.Files {
		if f.RelPath == "game_saves/my_games/RPG/slot1.sav" {
			foundGameRel = true
		}
	}
	if !foundGameRel {
		t.Fatalf("게임 세이브 RelPath 불일치: %+v", bakRes.Files)
	}

	// 복원 대상 PC에 잔존 WAL 파일 생성 후 복원 -> WAL도 함께 .bak_ 대피되어야 함
	if err := baseshell.WriteAtomic(stickyWAL, []byte("stale-wal")); err != nil {
		t.Fatalf("잔존 WAL 생성 실패: %v", err)
	}
	now := time.Date(2026, 12, 21, 17, 0, 0, 0, time.UTC)
	res, err := RestoreWithFontReg(plan, now, false)
	if err != nil {
		t.Fatalf("Restore 실패: %v", err)
	}
	if res.Copied != 2 || res.Skipped != 1 || res.Failed != 0 {
		t.Fatalf("복원 통계 불일치: %+v", res)
	}
	if _, err := os.Stat(stickyDB + basecore.BackupSuffixPrefix + "20261221_170000"); err != nil {
		t.Fatalf("스티커 메모 대피 파일 누락: %v", err)
	}
	if _, err := os.Stat(stickyWAL + basecore.BackupSuffixPrefix + "20261221_170000"); err != nil {
		t.Fatalf("잔존 WAL 대피 파일 누락: %v", err)
	}
}
