package shell

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/registry"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/apps/core"
)

const (
	wingetTimeout = 15 * time.Minute
	dirPerm       = 0o755
)

// CommandExec는 외부 winget CLI 실행기를 주입하기 위한 함수 시그니처이다.
type CommandExec func(context.Context, baseshell.CommandRequest) (baseshell.CommandResult, error)

// ListAppsFunc는 설치 앱 목록 조회기를 주입하기 위한 함수 시그니처이다.
type ListAppsFunc func() ([]core.InstalledApp, error)

type uninstallHive struct {
	root registry.Key
	path string
}

func newAppsResult() basecore.ItemResult {
	return basecore.ItemResult{
		ItemID:      core.AppsItemID,
		Code:        core.AppsCode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
}

func readAppEntry(parent registry.Key, subName string) (core.InstalledApp, bool) {
	sub, err := registry.OpenKey(parent, subName, registry.QUERY_VALUE)
	if err != nil {
		return core.InstalledApp{}, false
	}
	defer sub.Close()

	name, _, nameErr := sub.GetStringValue("DisplayName")
	if nameErr != nil || name == "" {
		return core.InstalledApp{}, false
	}
	ver, _, verErr := sub.GetStringValue("DisplayVersion")
	if verErr != nil {
		ver = ""
	}
	pub, _, pubErr := sub.GetStringValue("Publisher")
	if pubErr != nil {
		pub = ""
	}
	return core.InstalledApp{Name: name, Version: ver, Publisher: pub}, true
}

func readHiveApps(h uninstallHive) []core.InstalledApp {
	rootKey, err := registry.OpenKey(h.root, h.path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return []core.InstalledApp{}
	}
	defer rootKey.Close()

	names, err := rootKey.ReadSubKeyNames(-1)
	if err != nil {
		return []core.InstalledApp{}
	}
	var apps []core.InstalledApp
	for _, n := range names {
		if app, ok := readAppEntry(rootKey, n); ok {
			apps = append(apps, app)
		}
	}
	return apps
}

// ListInstalledApps는 HKLM/HKCU(32/64비트) Uninstall 레지스트리에서 설치 앱 목록을 수집한다.
func ListInstalledApps() ([]core.InstalledApp, error) {
	hives := []uninstallHive{
		{root: registry.LOCAL_MACHINE, path: `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{root: registry.LOCAL_MACHINE, path: `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{root: registry.CURRENT_USER, path: `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
	}
	var all []core.InstalledApp
	for _, h := range hives {
		all = append(all, readHiveApps(h)...)
	}
	return all, nil
}

func appendFileRecord(res *basecore.ItemResult, fullPath string) {
	hash, hashErr := baseshell.ComputeSHA256(fullPath)
	info, statErr := os.Stat(fullPath)
	if hashErr != nil || statErr != nil {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, fullPath)
		return
	}
	res.Copied++
	res.Files = append(res.Files, basecore.FileRecord{
		RelPath: filepath.Base(fullPath),
		Size:    info.Size(),
		ModUnix: info.ModTime().Unix(),
		SHA256:  hash,
	})
}

func backupWithExecProgress(ctx context.Context, plan core.AppsPlan, execFn CommandExec, listFn ListAppsFunc, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if err := os.MkdirAll(plan.BackupDir, dirPerm); err != nil {
		return newAppsResult(), fmt.Errorf("프로그램 백업 폴더 생성 실패(%s): %w", plan.BackupDir, err)
	}
	res := newAppsResult()
	cmdRes, cmdErr := execFn(ctx, baseshell.CommandRequest{
		Name:    core.WingetExe,
		Args:    []string{"export", "-o", plan.WingetFile, "--include-versions", "--accept-source-agreements"},
		Timeout: wingetTimeout,
		OnTick:  progress.TickFunc("winget 목록 내보내기"),
	})
	var wingetRaw string
	if cmdErr != nil || cmdRes.ExitCode != 0 {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, plan.WingetFile)
	} else {
		rawBytes, readErr := os.ReadFile(plan.WingetFile)
		if readErr == nil {
			wingetRaw = string(rawBytes)
		}
		appendFileRecord(&res, plan.WingetFile)
	}
	progress.UpdateStep("미지원 앱 리포트 생성", 0)
	installed, listErr := listFn()
	if listErr != nil {
		return res, listErr
	}
	manual := core.FilterManualApps(installed, wingetRaw)
	if err := baseshell.WriteAtomic(plan.ReportFile, []byte(core.FormatManualReport(manual))); err != nil {
		return res, err
	}
	appendFileRecord(&res, plan.ReportFile)
	return res, nil
}

// BackupWithExec는 winget export 실행과 미지원 앱 텍스트 리포트 생성을 수행한다.
func BackupWithExec(ctx context.Context, plan core.AppsPlan, execFn CommandExec, listFn ListAppsFunc) (basecore.ItemResult, error) {
	return backupWithExecProgress(ctx, plan, execFn, listFn, nil)
}

func restoreWithExecProgress(ctx context.Context, plan core.AppsPlan, execFn CommandExec, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	res := newAppsResult()
	cmdRes, cmdErr := execFn(ctx, baseshell.CommandRequest{
		Name:    core.WingetExe,
		Args:    []string{"import", "-i", plan.WingetFile, "--accept-package-agreements", "--accept-source-agreements"},
		Timeout: wingetTimeout,
		OnTick:  progress.TickFunc("winget 프로그램 일괄 설치"),
	})
	if cmdErr != nil || cmdRes.ExitCode != 0 {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, plan.WingetFile)
		return res, nil
	}
	res.Copied++
	return res, nil
}

// RestoreWithExec는 winget-packages.json으로 프로그램을 일괄 무인 설치한다.
func RestoreWithExec(ctx context.Context, plan core.AppsPlan, execFn CommandExec) (basecore.ItemResult, error) {
	return restoreWithExecProgress(ctx, plan, execFn, nil)
}

// BackupWithProgress는 진행률 추적기와 함께 5번 프로그램 백업을 수행한다.
func BackupWithProgress(ctx context.Context, plan core.AppsPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return backupWithExecProgress(ctx, plan, baseshell.RunCommand, ListInstalledApps, progress)
}

// RestoreWithProgress는 진행률 추적기와 함께 5번 프로그램 일괄 복원을 수행한다.
func RestoreWithProgress(ctx context.Context, plan core.AppsPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return restoreWithExecProgress(ctx, plan, baseshell.RunCommand, progress)
}

// Backup은 시스템 기본 winget과 레지스트리 조회기로 5번 프로그램 백업을 수행한다.
func Backup(ctx context.Context, plan core.AppsPlan) (basecore.ItemResult, error) {
	return BackupWithProgress(ctx, plan, nil)
}

// Restore는 시스템 기본 winget으로 5번 프로그램 일괄 복원을 수행한다.
func Restore(ctx context.Context, plan core.AppsPlan) (basecore.ItemResult, error) {
	return RestoreWithProgress(ctx, plan, nil)
}
