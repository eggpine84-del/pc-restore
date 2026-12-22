package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/browser/core"
)

func countBrowserBackupStats(plan core.BrowserPlan) basecore.DirStats {
	var stats basecore.DirStats
	for _, spec := range plan.Specs {
		files, err := FindBookmarkFiles(spec.UserDataDir)
		if err != nil {
			continue
		}
		for _, f := range files {
			info, statErr := os.Stat(f)
			if statErr != nil {
				continue
			}
			stats.FileCount++
			stats.TotalBytes += info.Size()
		}
	}
	return stats
}

func countBrowserRestoreStats(plan core.BrowserPlan) basecore.DirStats {
	var stats basecore.DirStats
	for _, spec := range plan.Specs {
		srcBrowserDir := filepath.Join(plan.BackupDir, spec.ID)
		entries, err := os.ReadDir(srcBrowserDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			src := filepath.Join(srcBrowserDir, entry.Name(), core.BookmarksFileName)
			info, statErr := os.Stat(src)
			if statErr != nil || info.IsDir() {
				continue
			}
			stats.FileCount++
			stats.TotalBytes += info.Size()
		}
	}
	return stats
}

func backupSingleBrowserWithProgress(spec core.BrowserSpec, backupDir string, res *basecore.ItemResult, progress *baseshell.ItemProgress) error {
	files, err := FindBookmarkFiles(spec.UserDataDir)
	if err != nil {
		return err
	}
	for _, src := range files {
		profile := filepath.Base(filepath.Dir(src))
		rel := filepath.Join(spec.ID, profile, core.BookmarksFileName)
		slashRel := filepath.ToSlash(rel)
		info, statErr := os.Stat(src)
		var size int64
		if statErr == nil {
			size = info.Size()
		}
		rec, copyErr := baseshell.CopyFileWithRetry(src, filepath.Join(backupDir, rel), copyRetryCount)
		progress.AdvanceFile(slashRel, size)
		if copyErr != nil {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, src)
			continue
		}
		rec.RelPath = slashRel
		res.Copied++
		res.Files = append(res.Files, rec)
	}
	return nil
}

func restoreSingleBrowserWithProgress(spec core.BrowserSpec, backupDir string, now time.Time, res *basecore.ItemResult, progress *baseshell.ItemProgress) error {
	srcBrowserDir := filepath.Join(backupDir, spec.ID)
	entries, err := os.ReadDir(srcBrowserDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("백업 브라우저 폴더 조회 실패(%s): %w", srcBrowserDir, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		src := filepath.Join(srcBrowserDir, entry.Name(), core.BookmarksFileName)
		dst := filepath.Join(spec.UserDataDir, entry.Name(), core.BookmarksFileName)
		info, statErr := os.Stat(src)
		restoreProfileBookmark(src, dst, now, res)
		if statErr == nil && !info.IsDir() {
			progress.AdvanceFile(filepath.ToSlash(filepath.Join(spec.ID, entry.Name(), core.BookmarksFileName)), info.Size())
		}
	}
	return nil
}

// BackupWithProgress는 진행률 추적기와 함께 브라우저 북마크와 비밀번호 CSV 목록을 백업한다.
func BackupWithProgress(plan core.BrowserPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if progress != nil {
		progress.SetTotals(countBrowserBackupStats(plan))
	}
	res := newBrowserResult()
	for _, spec := range plan.Specs {
		if err := backupSingleBrowserWithProgress(spec, plan.BackupDir, &res, progress); err != nil {
			return res, err
		}
	}
	collectPasswordCSVs(plan.PasswordBackupDir, &res)
	return res, nil
}

// RestoreWithProgress는 진행률 추적기와 함께 브라우저 북마크를 복원한다.
func RestoreWithProgress(plan core.BrowserPlan, now time.Time, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if progress != nil {
		progress.SetTotals(countBrowserRestoreStats(plan))
	}
	res := newBrowserResult()
	for _, spec := range plan.Specs {
		if err := restoreSingleBrowserWithProgress(spec, plan.BackupDir, now, &res, progress); err != nil {
			return res, err
		}
	}
	return res, nil
}
