package shell

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"pc_restore/internal/engine/base/core"
)

// DirSyncRequest는 공통 디렉터리 백업·복원 작업 요청 DTO이다.
type DirSyncRequest struct {
	ItemID     int
	Code       string
	SourceDir  string
	DestDir    string
	SkipIfSame bool
	Now        time.Time
	Exclude    func(relPath string, isDir bool) bool
	OnProgress func(relPath string, sizeBytes int64)
}

func isExcludedRel(fn func(string, bool) bool, rel string, isDir bool) bool {
	return fn != nil && fn(rel, isDir)
}

func newEmptyItemResult(itemID int, code string) core.ItemResult {
	return core.ItemResult{
		ItemID:      itemID,
		Code:        code,
		FailedPaths: []string{},
		Files:       []core.FileRecord{},
	}
}

func ensureWalkableDir(rootDir string) (bool, error) {
	info, err := os.Stat(rootDir)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() {
		return false, fmt.Errorf("디렉터리가 아닙니다: %s", rootDir)
	}
	return true, nil
}

type walkHandlers struct {
	exclude func(string, bool) bool
	onErr   func(path string)
	visit   func(src, rel string, info fs.FileInfo) error
}

func handleWalkErr(path string, d fs.DirEntry, onErr func(string)) error {
	if onErr != nil {
		onErr(path)
	}
	if d != nil && d.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

func skipOrVisitEntry(rootDir, path string, d fs.DirEntry, h walkHandlers) error {
	rel, relErr := filepath.Rel(rootDir, path)
	if relErr != nil || rel == "." {
		return relErr
	}
	if d.Type()&os.ModeSymlink != 0 || isExcludedRel(h.exclude, rel, d.IsDir()) {
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	}
	if d.IsDir() {
		return nil
	}
	info, infoErr := d.Info()
	if infoErr != nil {
		return handleWalkErr(path, d, h.onErr)
	}
	return h.visit(path, rel, info)
}

func walkSourceFiles(rootDir string, h walkHandlers) error {
	ok, err := ensureWalkableDir(rootDir)
	if err != nil || !ok {
		return err
	}
	return filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return handleWalkErr(path, d, h.onErr)
		}
		return skipOrVisitEntry(rootDir, path, d, h)
	})
}

// CountDirStats는 심볼릭 링크와 제외 경로를 건너뛰며 디렉터리의 파일 수와 총 바이트를 집계한다.
func CountDirStats(rootDir string, exclude func(relPath string, isDir bool) bool) (core.DirStats, error) {
	var stats core.DirStats
	err := walkSourceFiles(rootDir, walkHandlers{
		exclude: exclude,
		visit: func(_ string, _ string, info fs.FileInfo) error {
			stats.FileCount++
			stats.TotalBytes += info.Size()
			return nil
		},
	})
	if err != nil {
		return core.DirStats{}, fmt.Errorf("디렉터리 통계 집계 실패(%s): %w", rootDir, err)
	}
	return stats, nil
}

// CalcDirSize는 심볼릭 링크와 제외 경로를 건너뛰며 디렉터리 총 용량(바이트)을 계산한다.
func CalcDirSize(rootDir string, exclude func(relPath string, isDir bool) bool) (int64, error) {
	var total int64
	err := walkSourceFiles(rootDir, walkHandlers{
		exclude: exclude,
		visit: func(_ string, _ string, info fs.FileInfo) error {
			total += info.Size()
			return nil
		},
	})
	if err != nil {
		return 0, fmt.Errorf("디렉터리 용량 계산 실패(%s): %w", rootDir, err)
	}
	return total, nil
}

func notifyProgress(fn func(string, int64), rel string, size int64) {
	if fn != nil {
		fn(filepath.ToSlash(rel), size)
	}
}

// BackupDir는 원본 디렉터리 구조를 유지해 대상 경로로 복사하고 실패 파일을 누락 없이 기록한다.
func BackupDir(req DirSyncRequest) (core.ItemResult, error) {
	res := newEmptyItemResult(req.ItemID, req.Code)
	err := walkSourceFiles(req.SourceDir, walkHandlers{
		exclude: req.Exclude,
		onErr: func(path string) {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, path)
		},
		visit: func(src, rel string, info fs.FileInfo) error {
			dst := filepath.Join(req.DestDir, rel)
			rec, copyErr := CopyFileWithRetry(src, dst, defaultCopyRetries)
			notifyProgress(req.OnProgress, rel, info.Size())
			if copyErr != nil {
				res.Failed++
				res.FailedPaths = append(res.FailedPaths, src)
				return nil
			}
			rec.RelPath = filepath.ToSlash(rel)
			res.Copied++
			res.Files = append(res.Files, rec)
			return nil
		},
	})
	if err != nil {
		return res, fmt.Errorf("디렉터리 백업 순회 실패(%s): %w", req.SourceDir, err)
	}
	return res, nil
}

// RestoreDir는 백업 디렉터리에서 원본 경로로 충돌 정책(.bak 대피/동일 스킵)을 적용해 복원한다.
func RestoreDir(req DirSyncRequest) (core.ItemResult, error) {
	res := newEmptyItemResult(req.ItemID, req.Code)
	err := walkSourceFiles(req.SourceDir, walkHandlers{
		exclude: req.Exclude,
		onErr: func(path string) {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, path)
		},
		visit: func(src, rel string, info fs.FileInfo) error {
			dst := filepath.Join(req.DestDir, rel)
			action, copyErr := BackupAndCopyFile(src, dst, req.SkipIfSame, req.Now)
			notifyProgress(req.OnProgress, rel, info.Size())
			if copyErr != nil {
				res.Failed++
				res.FailedPaths = append(res.FailedPaths, dst)
				return nil
			}
			if action == core.ActionSkip {
				res.Skipped++
				return nil
			}
			res.Copied++
			return nil
		},
	})
	if err != nil {
		return res, fmt.Errorf("디렉터리 복원 순회 실패(%s): %w", req.SourceDir, err)
	}
	return res, nil
}
