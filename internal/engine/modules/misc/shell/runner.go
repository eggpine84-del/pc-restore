package shell

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/misc/core"
)

type miscTarget struct {
	label      string
	sourceDir  string
	backupDir  string
	skipIfSame bool
	exclude    func(relPath string, isDir bool) bool
}

func excludeNonFont(relPath string, isDir bool) bool {
	if isDir {
		return false
	}
	return !core.IsFontFile(relPath)
}

func excludeNonSticky(relPath string, isDir bool) bool {
	if isDir {
		return false
	}
	return !core.IsStickyDBFile(relPath)
}

func buildTargets(plan core.MiscPlan) []miscTarget {
	return []miscTarget{
		{label: core.FontsSubDir, sourceDir: plan.UserFontsDir, backupDir: filepath.Join(plan.BackupDir, core.FontsSubDir), skipIfSame: false, exclude: excludeNonFont},
		{label: core.StickySubDir, sourceDir: plan.StickyDir, backupDir: filepath.Join(plan.BackupDir, core.StickySubDir), skipIfSame: false, exclude: excludeNonSticky},
		{label: path.Join(core.GamesSubDir, "my_games"), sourceDir: plan.MyGamesDir, backupDir: filepath.Join(plan.BackupDir, core.GamesSubDir, "my_games"), skipIfSame: true},
		{label: path.Join(core.GamesSubDir, "saved_games"), sourceDir: plan.SavedGamesDir, backupDir: filepath.Join(plan.BackupDir, core.GamesSubDir, "saved_games"), skipIfSame: true},
	}
}

func newMiscResult() basecore.ItemResult {
	return basecore.ItemResult{
		ItemID:      core.MiscItemID,
		Code:        core.MiscCode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
}

// EstimateSize는 7번 글꼴·스티커 메모·게임 세이브 대상의 총 용량(바이트)을 합산한다.
func EstimateSize(plan core.MiscPlan) (int64, error) {
	var total int64
	for _, tgt := range buildTargets(plan) {
		size, err := baseshell.CalcDirSize(tgt.sourceDir, tgt.exclude)
		if err != nil {
			return 0, err
		}
		total += size
	}
	return total, nil
}

func countMiscStats(plan core.MiscPlan, isRestore bool) basecore.DirStats {
	var total basecore.DirStats
	for _, tgt := range buildTargets(plan) {
		dir := tgt.sourceDir
		if isRestore {
			dir = tgt.backupDir
		}
		part, err := baseshell.CountDirStats(dir, tgt.exclude)
		if err != nil {
			continue
		}
		total.FileCount += part.FileCount
		total.TotalBytes += part.TotalBytes
	}
	return total
}

// BackupWithProgress는 진행률 추적기와 함께 7번 항목을 백업한다.
func BackupWithProgress(plan core.MiscPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if progress != nil {
		progress.SetTotals(countMiscStats(plan, false))
	}
	total := newMiscResult()
	for _, tgt := range buildTargets(plan) {
		part, err := baseshell.BackupDir(baseshell.DirSyncRequest{
			ItemID:     core.MiscItemID,
			Code:       core.MiscCode,
			SourceDir:  tgt.sourceDir,
			DestDir:    tgt.backupDir,
			Exclude:    tgt.exclude,
			OnProgress: progress.FileCallback(),
		})
		if err != nil {
			return total, err
		}
		basecore.MergeItemResult(&total, part, tgt.label)
	}
	return total, nil
}

// Backup은 추가 글꼴·스티커 메모 DB·게임 세이브를 백업 폴더로 복사한다.
func Backup(plan core.MiscPlan) (basecore.ItemResult, error) {
	return BackupWithProgress(plan, nil)
}

func backupExistingStickyFiles(stickyDir string, now time.Time) error {
	names := []string{"plum.sqlite", "plum.sqlite-wal", "plum.sqlite-shm"}
	stamp := basecore.BackupSuffixPrefix + now.UTC().Format(basecore.BackupTimeLayout)
	for _, name := range names {
		full := filepath.Join(stickyDir, name)
		info, err := os.Stat(full)
		if os.IsNotExist(err) || (err == nil && info.IsDir()) {
			continue
		}
		if err != nil {
			return fmt.Errorf("스티커 메모 파일 상태 확인 실패(%s): %w", full, err)
		}
		if err := os.Rename(full, full+stamp); err != nil {
			return fmt.Errorf("기존 스티커 메모 파일 대피 실패(%s): %w", full, err)
		}
	}
	return nil
}

func restoreMiscWithProgress(plan core.MiscPlan, now time.Time, registerFonts bool, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	total := newMiscResult()
	stickyBakDir := filepath.Join(plan.BackupDir, core.StickySubDir)
	if info, err := os.Stat(stickyBakDir); err == nil && info.IsDir() {
		if bErr := backupExistingStickyFiles(plan.StickyDir, now); bErr != nil {
			return total, bErr
		}
	}
	if progress != nil {
		progress.SetTotals(countMiscStats(plan, true))
	}
	for _, tgt := range buildTargets(plan) {
		part, err := baseshell.RestoreDir(baseshell.DirSyncRequest{
			ItemID:     core.MiscItemID,
			Code:       core.MiscCode,
			SourceDir:  tgt.backupDir,
			DestDir:    tgt.sourceDir,
			SkipIfSame: tgt.skipIfSame,
			Now:        now,
			Exclude:    tgt.exclude,
			OnProgress: progress.FileCallback(),
		})
		if err != nil {
			return total, err
		}
		basecore.MergeItemResult(&total, part, tgt.label)
	}
	if registerFonts {
		registerRestoredFonts(plan.UserFontsDir, &total)
	}
	return total, nil
}

// RestoreWithFontReg는 스티커 메모 3종 일괄 대피 및 선택적 사용자 폰트 레지스트리 등록을 포함해 복원한다.
func RestoreWithFontReg(plan core.MiscPlan, now time.Time, registerFonts bool) (basecore.ItemResult, error) {
	return restoreMiscWithProgress(plan, now, registerFonts, nil)
}

// RestoreWithProgress는 진행률 추적기와 함께 사용자 폰트 등록을 포함해 7번 항목을 복원한다.
func RestoreWithProgress(plan core.MiscPlan, now time.Time, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return restoreMiscWithProgress(plan, now, true, progress)
}

// Restore는 사용자 폰트 레지스트리 등록을 포함해 7번 항목을 복원한다.
func Restore(plan core.MiscPlan, now time.Time) (basecore.ItemResult, error) {
	return restoreMiscWithProgress(plan, now, true, nil)
}
