package shell

import (
	"path/filepath"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/personal/core"
)

func makeExcludeFn(category string) func(string, bool) bool {
	return func(relPath string, _ bool) bool {
		return core.ShouldExcludeRelPath(category, relPath)
	}
}

func newPersonalResult() basecore.ItemResult {
	return basecore.ItemResult{
		ItemID:      core.PersonalItemID,
		Code:        core.PersonalCode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
}

// EstimateSize는 개인 파일 플랜 전체의 예상 용량(바이트)을 합산한다.
func EstimateSize(plan core.PersonalPlan) (int64, error) {
	var total int64
	for _, src := range plan.Sources {
		if src.SourceDir == "" {
			continue
		}
		size, err := baseshell.CalcDirSize(src.SourceDir, makeExcludeFn(src.Category))
		if err != nil {
			return 0, err
		}
		total += size
	}
	return total, nil
}

func countPersonalStats(plan core.PersonalPlan, backupRoot string, isRestore bool) basecore.DirStats {
	var total basecore.DirStats
	for _, src := range plan.Sources {
		if src.SourceDir == "" {
			continue
		}
		dir := src.SourceDir
		if isRestore {
			dir = filepath.Join(backupRoot, src.BackupSubDir)
		}
		part, err := baseshell.CountDirStats(dir, makeExcludeFn(src.Category))
		if err != nil {
			continue
		}
		total.FileCount += part.FileCount
		total.TotalBytes += part.TotalBytes
	}
	return total
}

// BackupWithProgress는 진행률 추적기와 함께 1번 개인 파일 항목을 백업한다.
func BackupWithProgress(plan core.PersonalPlan, backupRoot string, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if progress != nil {
		progress.SetTotals(countPersonalStats(plan, backupRoot, false))
	}
	total := newPersonalResult()
	for _, src := range plan.Sources {
		if src.SourceDir == "" {
			continue
		}
		part, err := baseshell.BackupDir(baseshell.DirSyncRequest{
			ItemID:     core.PersonalItemID,
			Code:       core.PersonalCode,
			SourceDir:  src.SourceDir,
			DestDir:    filepath.Join(backupRoot, src.BackupSubDir),
			Exclude:    makeExcludeFn(src.Category),
			OnProgress: progress.FileCallback(),
		})
		if err != nil {
			return total, err
		}
		basecore.MergeItemResult(&total, part, src.Category)
	}
	return total, nil
}

// Backup은 1번 개인 파일 항목을 백업 루트 하위 원본 폴더 구조 그대로 복사한다.
func Backup(plan core.PersonalPlan, backupRoot string) (basecore.ItemResult, error) {
	return BackupWithProgress(plan, backupRoot, nil)
}

// RestoreWithProgress는 진행률 추적기와 함께 1번 개인 파일 항목을 복원한다.
func RestoreWithProgress(plan core.PersonalPlan, backupRoot string, now time.Time, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if progress != nil {
		progress.SetTotals(countPersonalStats(plan, backupRoot, true))
	}
	total := newPersonalResult()
	for _, src := range plan.Sources {
		if src.SourceDir == "" {
			continue
		}
		part, err := baseshell.RestoreDir(baseshell.DirSyncRequest{
			ItemID:     core.PersonalItemID,
			Code:       core.PersonalCode,
			SourceDir:  filepath.Join(backupRoot, src.BackupSubDir),
			DestDir:    src.SourceDir,
			SkipIfSame: true,
			Now:        now,
			Exclude:    makeExcludeFn(src.Category),
			OnProgress: progress.FileCallback(),
		})
		if err != nil {
			return total, err
		}
		basecore.MergeItemResult(&total, part, src.Category)
	}
	return total, nil
}

// Restore는 백업된 1번 개인 파일을 원본 위치로 복원하며 동일 파일은 건너뛰고 충돌 시 .bak 대피한다.
func Restore(plan core.PersonalPlan, backupRoot string, now time.Time) (basecore.ItemResult, error) {
	return RestoreWithProgress(plan, backupRoot, now, nil)
}
