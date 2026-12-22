package shell

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/wifi/core"
)

const (
	wifiCmdTimeout = 60 * time.Second
	dirPerm        = 0o755
)

// CommandExec는 외부 netsh CLI 실행기를 주입하기 위한 함수 시그니처이다.
type CommandExec func(context.Context, baseshell.CommandRequest) (baseshell.CommandResult, error)

func newWifiResult() basecore.ItemResult {
	return basecore.ItemResult{
		ItemID:      core.WifiItemID,
		Code:        core.WifiCode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
}

func backupWithExecProgress(ctx context.Context, plan core.WifiPlan, execFn CommandExec, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	if err := os.MkdirAll(plan.BackupDir, dirPerm); err != nil {
		return newWifiResult(), fmt.Errorf("Wi-Fi 백업 폴더 생성 실패(%s): %w", plan.BackupDir, err)
	}
	res := newWifiResult()
	cmdRes, cmdErr := execFn(ctx, baseshell.CommandRequest{
		Name:    core.NetshExe,
		Args:    core.BuildExportArgs(plan.BackupDir),
		Timeout: wifiCmdTimeout,
		OnTick:  progress.TickFunc("Wi-Fi 프로필 내보내기"),
	})
	if cmdErr != nil || cmdRes.ExitCode != 0 {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, core.NetshExe)
		return res, nil
	}
	entries, err := os.ReadDir(plan.BackupDir)
	if err != nil {
		return res, fmt.Errorf("Wi-Fi 백업 폴더 열기 실패(%s): %w", plan.BackupDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !core.IsProfileXML(entry.Name()) {
			continue
		}
		full := filepath.Join(plan.BackupDir, entry.Name())
		hash, hashErr := baseshell.ComputeSHA256(full)
		info, infoErr := entry.Info()
		if hashErr != nil || infoErr != nil {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, full)
			continue
		}
		res.Copied++
		res.Files = append(res.Files, basecore.FileRecord{
			RelPath: entry.Name(),
			Size:    info.Size(),
			ModUnix: info.ModTime().Unix(),
			SHA256:  hash,
		})
	}
	return res, nil
}

// BackupWithExec는 주입된 실행기로 Wi-Fi 프로필 XML을 내보내고 SHA-256 레코드를 수집한다.
func BackupWithExec(ctx context.Context, plan core.WifiPlan, execFn CommandExec) (basecore.ItemResult, error) {
	return backupWithExecProgress(ctx, plan, execFn, nil)
}

func collectProfileXMLNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Wi-Fi 백업 폴더 열기 실패(%s): %w", dir, err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && core.IsProfileXML(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func restoreWithExecProgress(ctx context.Context, plan core.WifiPlan, execFn CommandExec, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	res := newWifiResult()
	names, err := collectProfileXMLNames(plan.BackupDir)
	if err != nil {
		return res, err
	}
	for idx, name := range names {
		xmlPath := filepath.Join(plan.BackupDir, name)
		stepLabel := fmt.Sprintf("Wi-Fi 프로필 복원 (%d/%d) %s", idx+1, len(names), name)
		cmdRes, cmdErr := execFn(ctx, baseshell.CommandRequest{
			Name:    core.NetshExe,
			Args:    core.BuildImportArgs(xmlPath),
			Timeout: wifiCmdTimeout,
			OnTick:  progress.TickFunc(stepLabel),
		})
		if cmdErr != nil || cmdRes.ExitCode != 0 {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, xmlPath)
			continue
		}
		res.Copied++
	}
	return res, nil
}

// RestoreWithExec는 백업 폴더의 모든 Wi-Fi XML 프로필을 netsh로 순차 복원한다.
func RestoreWithExec(ctx context.Context, plan core.WifiPlan, execFn CommandExec) (basecore.ItemResult, error) {
	return restoreWithExecProgress(ctx, plan, execFn, nil)
}

// BackupWithProgress는 진행률 추적기와 함께 6번 Wi-Fi 프로필 백업을 수행한다.
func BackupWithProgress(ctx context.Context, plan core.WifiPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return backupWithExecProgress(ctx, plan, baseshell.RunCommand, progress)
}

// RestoreWithProgress는 진행률 추적기와 함께 6번 Wi-Fi 프로필 복원을 수행한다.
func RestoreWithProgress(ctx context.Context, plan core.WifiPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return restoreWithExecProgress(ctx, plan, baseshell.RunCommand, progress)
}

// Backup은 시스템 netsh 명령으로 6번 Wi-Fi 프로필 백업을 수행한다.
func Backup(ctx context.Context, plan core.WifiPlan) (basecore.ItemResult, error) {
	return BackupWithProgress(ctx, plan, nil)
}

// Restore는 시스템 netsh 명령으로 6번 Wi-Fi 프로필 복원을 수행한다.
func Restore(ctx context.Context, plan core.WifiPlan) (basecore.ItemResult, error) {
	return RestoreWithProgress(ctx, plan, nil)
}
