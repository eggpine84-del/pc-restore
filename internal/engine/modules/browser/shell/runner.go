package shell

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/browser/core"
)

const (
	defaultProfileDir = "Default"
	profileDirPrefix  = "Profile "
	copyRetryCount    = 3
	cliTimeout        = 15 * time.Second
)

type execFunc func(context.Context, baseshell.CommandRequest) (baseshell.CommandResult, error)

func isProfileDir(name string) bool {
	return name == defaultProfileDir || strings.HasPrefix(name, profileDirPrefix)
}

func newBrowserResult() basecore.ItemResult {
	return basecore.ItemResult{
		ItemID:      core.BrowserItemID,
		Code:        core.BrowserCode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
}

// FindBookmarkFiles는 브라우저 User Data 디렉터리 내 프로필별 Bookmarks 파일 경로를 반환한다.
func FindBookmarkFiles(userDataDir string) ([]string, error) {
	entries, err := os.ReadDir(userDataDir)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("브라우저 폴더 조회 실패(%s): %w", userDataDir, err)
	}
	var found []string
	for _, entry := range entries {
		if !entry.IsDir() || !isProfileDir(entry.Name()) {
			continue
		}
		bmPath := filepath.Join(userDataDir, entry.Name(), core.BookmarksFileName)
		info, statErr := os.Stat(bmPath)
		if statErr == nil && !info.IsDir() {
			found = append(found, bmPath)
		}
	}
	return found, nil
}

func detectRunningWithExec(ctx context.Context, specs []core.BrowserSpec, run execFunc) ([]string, error) {
	res, err := run(ctx, baseshell.CommandRequest{
		Name:    "tasklist",
		Args:    []string{"/FO", "CSV", "/NH"},
		Timeout: cliTimeout,
	})
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("실행 프로세스 조회 실패(exit=%d): %s", res.ExitCode, strings.TrimSpace(res.Stderr))
	}
	lowerOut := strings.ToLower(res.Stdout)
	var running []string
	for _, spec := range specs {
		if strings.Contains(lowerOut, `"`+strings.ToLower(spec.ProcessName)+`"`) {
			running = append(running, spec.Name)
		}
	}
	return running, nil
}

// DetectRunningBrowsers는 현재 실행 중인 크롬·엣지·웨일 프로세스 이름 목록을 반환한다.
func DetectRunningBrowsers(ctx context.Context, specs []core.BrowserSpec) ([]string, error) {
	return detectRunningWithExec(ctx, specs, baseshell.RunCommand)
}

func resolveBrowserExe(processName string) (string, error) {
	appPathKey := `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\` + processName
	roots := []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER}
	for _, root := range roots {
		k, err := registry.OpenKey(root, appPathKey, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		exePath, _, valErr := k.GetStringValue("")
		closeErr := k.Close()
		if valErr == nil && closeErr == nil && exePath != "" {
			return exePath, nil
		}
	}
	return "", fmt.Errorf("브라우저 실행 파일을 찾을 수 없습니다: %s", processName)
}

// OpenPasswordPage는 브라우저 실행 파일을 직접 호출해 비밀번호 설정 화면을 연다.
func OpenPasswordPage(ctx context.Context, spec core.BrowserSpec) error {
	exePath, err := resolveBrowserExe(spec.ProcessName)
	if err != nil {
		return err
	}
	res, err := baseshell.RunCommand(ctx, baseshell.CommandRequest{
		Name:    exePath,
		Args:    []string{spec.PasswordURL},
		Timeout: cliTimeout,
	})
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("비밀번호 화면 열기 실패(%s): exit=%d", spec.PasswordURL, res.ExitCode)
	}
	return nil
}

// EstimateSize는 탐지된 모든 브라우저 Bookmarks 파일의 합산 바이트를 반환한다.
func EstimateSize(plan core.BrowserPlan) (int64, error) {
	var total int64
	for _, spec := range plan.Specs {
		files, err := FindBookmarkFiles(spec.UserDataDir)
		if err != nil {
			return 0, err
		}
		for _, f := range files {
			info, statErr := os.Stat(f)
			if statErr != nil {
				return 0, statErr
			}
			total += info.Size()
		}
	}
	return total, nil
}

func collectPasswordCSVs(csvDir string, res *basecore.ItemResult) {
	entries, err := os.ReadDir(csvDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !core.IsCSVPasswordFile(entry.Name()) {
			continue
		}
		full := filepath.Join(csvDir, entry.Name())
		hash, hashErr := baseshell.ComputeSHA256(full)
		info, infoErr := entry.Info()
		if hashErr != nil || infoErr != nil {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, full)
			continue
		}
		res.Files = append(res.Files, basecore.FileRecord{
			RelPath: filepath.ToSlash(filepath.Join(core.PasswordsDirName, entry.Name())),
			Size:    info.Size(),
			ModUnix: info.ModTime().Unix(),
			SHA256:  hash,
		})
	}
}

func backupSingleBrowser(spec core.BrowserSpec, backupDir string, res *basecore.ItemResult) error {
	files, err := FindBookmarkFiles(spec.UserDataDir)
	if err != nil {
		return err
	}
	for _, src := range files {
		profile := filepath.Base(filepath.Dir(src))
		rel := filepath.Join(spec.ID, profile, core.BookmarksFileName)
		rec, copyErr := baseshell.CopyFileWithRetry(src, filepath.Join(backupDir, rel), copyRetryCount)
		if copyErr != nil {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, src)
			continue
		}
		rec.RelPath = filepath.ToSlash(rel)
		res.Copied++
		res.Files = append(res.Files, rec)
	}
	return nil
}

// Backup은 3대 브라우저 프로필의 Bookmarks 파일과 저장된 비밀번호 CSV 목록을 백업·검증한다.
func Backup(plan core.BrowserPlan) (basecore.ItemResult, error) {
	res := newBrowserResult()
	for _, spec := range plan.Specs {
		if err := backupSingleBrowser(spec, plan.BackupDir, &res); err != nil {
			return res, err
		}
	}
	collectPasswordCSVs(plan.PasswordBackupDir, &res)
	return res, nil
}

func restoreProfileBookmark(src, dst string, now time.Time, res *basecore.ItemResult) {
	srcInfo, statErr := os.Stat(src)
	if os.IsNotExist(statErr) || (statErr == nil && srcInfo.IsDir()) {
		return
	}
	if statErr != nil {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, src)
		return
	}
	action, copyErr := baseshell.BackupAndCopyFile(src, dst, false, now)
	if copyErr != nil || action == "" {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, dst)
		return
	}
	res.Copied++
}

func restoreSingleBrowser(spec core.BrowserSpec, backupDir string, now time.Time, res *basecore.ItemResult) error {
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
		restoreProfileBookmark(src, dst, now, res)
	}
	return nil
}

// Restore는 백업된 Bookmarks 파일을 기존 파일 .bak 대피 후 각 브라우저 프로필로 복원한다.
func Restore(plan core.BrowserPlan, now time.Time) (basecore.ItemResult, error) {
	res := newBrowserResult()
	for _, spec := range plan.Specs {
		if err := restoreSingleBrowser(spec, plan.BackupDir, now, &res); err != nil {
			return res, err
		}
	}
	return res, nil
}
