package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/npki/core"
)

func TestNPKIEstimateBackupRestore(t *testing.T) {
	root := t.TempDir()
	localLow := filepath.Join(root, "LocalLow")
	backupRoot := filepath.Join(root, "backup")

	plan, err := core.BuildNPKIPlan(localLow, backupRoot)
	if err != nil {
		t.Fatalf("BuildNPKIPlan 실패: %v", err)
	}

	// 미존재 시 용량 0 반환 및 백업 0건
	emptySize, err := EstimateSize(plan)
	if err != nil {
		t.Fatalf("빈 EstimateSize 실패: %v", err)
	}
	if emptySize != 0 {
		t.Fatalf("빈 용량 불일치: got=%d want=0", emptySize)
	}

	certPath := filepath.Join(plan.SourceDir, "yessign", "USER", "signCert.der")
	if err := baseshell.WriteAtomic(certPath, []byte("cert-v1")); err != nil {
		t.Fatalf("인증서 모의 파일 생성 실패: %v", err)
	}

	size, err := EstimateSize(plan)
	if err != nil {
		t.Fatalf("EstimateSize 실패: %v", err)
	}
	if size != 7 {
		t.Fatalf("용량 불일치: got=%d want=7", size)
	}

	bakRes, err := Backup(plan)
	if err != nil {
		t.Fatalf("Backup 실패: %v", err)
	}
	if bakRes.ItemID != core.NPKIItemID || bakRes.Code != core.NPKICode || bakRes.Copied != 1 || bakRes.Failed != 0 {
		t.Fatalf("백업 통계 불일치: %+v", bakRes)
	}
	if len(bakRes.Files) != 1 || bakRes.Files[0].SHA256 == "" || bakRes.Files[0].RelPath != "NPKI/yessign/USER/signCert.der" {
		t.Fatalf("SHA-256 또는 매니페스트 RelPath 불일치: %+v", bakRes.Files)
	}

	// .bak_ 잔여 파일이 재백업에서 제외되는지 확인
	if err := baseshell.WriteAtomic(certPath+basecore.BackupSuffixPrefix+"old", []byte("old-bak")); err != nil {
		t.Fatalf("잔여 백업 파일 생성 실패: %v", err)
	}
	reBakRes, err := Backup(plan)
	if err != nil || reBakRes.Copied != 1 {
		t.Fatalf("bak 파일 제외 실패: res=%+v err=%v", reBakRes, err)
	}

	// 기존 인증서 존재 시 폴더 단위 NPKI.bak_YYYYMMDD_HHMMSS 대피 후 복원
	now := time.Date(2026, 12, 21, 15, 30, 0, 0, time.UTC)
	res, err := Restore(plan, now)
	if err != nil {
		t.Fatalf("Restore 실패: %v", err)
	}
	if res.Copied != 1 || res.Skipped != 0 || res.Failed != 0 {
		t.Fatalf("복원 통계 불일치: %+v", res)
	}
	bakFolder := plan.SourceDir + basecore.BackupSuffixPrefix + "20261221_153000"
	if _, err := os.Stat(bakFolder); err != nil {
		t.Fatalf("기존 NPKI 폴더 대피 누락(%s): %v", bakFolder, err)
	}
}
