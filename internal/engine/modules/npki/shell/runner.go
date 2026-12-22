package shell

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/npki/core"
)

func excludeBackupMarker(relPath string, _ bool) bool {
	return strings.Contains(strings.ToLower(relPath), basecore.BackupSuffixPrefix)
}

// EstimateSize는 공동인증서(NPKI) 폴더의 예상 용량(바이트)을 계산한다.
func EstimateSize(plan core.NPKIPlan) (int64, error) {
	return baseshell.CalcDirSize(plan.SourceDir, excludeBackupMarker)
}

func setNPKIProgressTotals(dir string, progress *baseshell.ItemProgress) {
	if progress == nil {
		return
	}
	stats, statsErr := baseshell.CountDirStats(dir, excludeBackupMarker)
	if statsErr == nil {
		progress.SetTotals(stats)
	}
}

// BackupWithProgress는 진행률 추적기와 함께 공동인증서(NPKI) 폴더를 백업한다.
func BackupWithProgress(plan core.NPKIPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	setNPKIProgressTotals(plan.SourceDir, progress)
	part, err := baseshell.BackupDir(baseshell.DirSyncRequest{
		ItemID:     core.NPKIItemID,
		Code:       core.NPKICode,
		SourceDir:  plan.SourceDir,
		DestDir:    plan.BackupDir,
		Exclude:    excludeBackupMarker,
		OnProgress: progress.FileCallback(),
	})
	if err != nil {
		return part, err
	}
	total := basecore.ItemResult{
		ItemID:      core.NPKIItemID,
		Code:        core.NPKICode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
	basecore.MergeItemResult(&total, part, core.NPKIFolderName)
	return total, nil
}

// Backup은 공동인증서(NPKI) 폴더를 평문 구조 그대로 백업하고 SHA-256 해시를 기록한다.
func Backup(plan core.NPKIPlan) (basecore.ItemResult, error) {
	return BackupWithProgress(plan, nil)
}

func backupExistingNPKIDir(sourceDir string, now time.Time) (string, error) {
	info, err := os.Stat(sourceDir)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("기존 NPKI 폴더 확인 실패(%s): %w", sourceDir, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("NPKI 경로가 폴더가 아닙니다: %s", sourceDir)
	}
	bakDir := sourceDir + basecore.BackupSuffixPrefix + now.UTC().Format(basecore.BackupTimeLayout)
	if err := os.Rename(sourceDir, bakDir); err != nil {
		return "", fmt.Errorf("기존 NPKI 폴더 대피 실패(%s): %w", bakDir, err)
	}
	return bakDir, nil
}

// RestoreWithProgress는 진행률 추적기와 함께 공동인증서(NPKI) 폴더를 복원한다.
func RestoreWithProgress(plan core.NPKIPlan, now time.Time, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	bakInfo, err := os.Stat(plan.BackupDir)
	if os.IsNotExist(err) || (err == nil && !bakInfo.IsDir()) {
		return basecore.ItemResult{ItemID: core.NPKIItemID, Code: core.NPKICode, FailedPaths: []string{}, Files: []basecore.FileRecord{}}, nil
	}
	if err != nil {
		return basecore.ItemResult{}, fmt.Errorf("백업 NPKI 폴더 확인 실패(%s): %w", plan.BackupDir, err)
	}
	bakDir, err := backupExistingNPKIDir(plan.SourceDir, now)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	setNPKIProgressTotals(plan.BackupDir, progress)
	res, err := baseshell.BackupDir(baseshell.DirSyncRequest{
		ItemID:     core.NPKIItemID,
		Code:       core.NPKICode,
		SourceDir:  plan.BackupDir,
		DestDir:    plan.SourceDir,
		Exclude:    excludeBackupMarker,
		OnProgress: progress.FileCallback(),
	})
	if (err != nil || res.Failed > 0) && bakDir != "" {
		if rbErr := os.RemoveAll(plan.SourceDir); rbErr != nil {
			slog.Warn("부분 복원 NPKI 폴더 정리 실패", "path", plan.SourceDir, "error", rbErr)
		}
		if rbErr := os.Rename(bakDir, plan.SourceDir); rbErr != nil {
			slog.Error("기존 NPKI 폴더 원복 실패", "backup", bakDir, "dest", plan.SourceDir, "error", rbErr)
		}
	}
	return res, err
}

// Restore는 기존 NPKI 폴더 전체를 상위 경로에 .bak_YYYYMMDD_HHMMSS로 1회 대피한 뒤 복원한다.
func Restore(plan core.NPKIPlan, now time.Time) (basecore.ItemResult, error) {
	return RestoreWithProgress(plan, now, nil)
}
