package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	basecore "pc_restore/internal/engine/base/core"
	appscore "pc_restore/internal/engine/modules/apps/core"
	appsshell "pc_restore/internal/engine/modules/apps/shell"
	browsercore "pc_restore/internal/engine/modules/browser/core"
	browsershell "pc_restore/internal/engine/modules/browser/shell"
	drivercore "pc_restore/internal/engine/modules/driver/core"
	drivershell "pc_restore/internal/engine/modules/driver/shell"
	misccore "pc_restore/internal/engine/modules/misc/core"
	miscshell "pc_restore/internal/engine/modules/misc/shell"
	npkicore "pc_restore/internal/engine/modules/npki/core"
	npkishell "pc_restore/internal/engine/modules/npki/shell"
	personalcore "pc_restore/internal/engine/modules/personal/core"
	personalshell "pc_restore/internal/engine/modules/personal/shell"
	wificore "pc_restore/internal/engine/modules/wifi/core"
	wifishell "pc_restore/internal/engine/modules/wifi/shell"
)

func execPersonal(req ExecItemRequest) (basecore.ItemResult, error) {
	plan := personalcore.BuildPersonalPlan(req.Folders, "")
	if req.Mode == basecore.ModeRestore {
		return personalshell.Restore(plan, req.BackupRoot, req.Now)
	}
	return personalshell.Backup(plan, req.BackupRoot)
}

func resolveWinDir() string {
	windir := strings.TrimSpace(os.Getenv("WINDIR"))
	if windir != "" {
		return windir
	}
	return strings.TrimSpace(os.Getenv("SYSTEMROOT"))
}

func execNPKI(req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	plan, err := npkicore.BuildNPKIPlan(req.Folders.LocalAppDataLow, req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return npkishell.Restore(plan, req.Now)
	}
	fmt.Fprintln(out, plan.Warning)
	return npkishell.Backup(plan)
}

func execBrowser(ctx context.Context, req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	plan, err := browsercore.BuildBrowserPlan(req.Folders.LocalAppData, req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	running, detErr := browsershell.DetectRunningBrowsers(ctx, plan.Specs)
	if detErr == nil && len(running) > 0 {
		fmt.Fprintf(out, "경고: 실행 중인 브라우저 감지(%s). 북마크 손상 방지를 위해 종료 후 실행을 권장합니다.\n", strings.Join(running, ", "))
	}
	if req.Mode == basecore.ModeRestore {
		return browsershell.Restore(plan, req.Now)
	}
	return browsershell.Backup(plan)
}

func execDriver(ctx context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
	plan, err := drivercore.BuildDriverPlan(resolveWinDir(), req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return drivershell.Restore(ctx, plan)
	}
	return drivershell.Backup(ctx, plan)
}

func execApps(ctx context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
	plan, err := appscore.BuildAppsPlan(req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return appsshell.Restore(ctx, plan)
	}
	return appsshell.Backup(ctx, plan)
}

func execWifi(ctx context.Context, req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	plan, err := wificore.BuildWifiPlan(req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return wifishell.Restore(ctx, plan)
	}
	fmt.Fprintln(out, plan.Warning)
	return wifishell.Backup(ctx, plan)
}

func execMisc(req ExecItemRequest) (basecore.ItemResult, error) {
	plan, err := misccore.BuildMiscPlan(req.Folders, req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return miscshell.Restore(plan, req.Now)
	}
	return miscshell.Backup(plan)
}

// DefaultExecuteItemWithWriter는 1~7번 항목 ID를 대응 모듈로 디스패치하고 경고를 출력한다.
func DefaultExecuteItemWithWriter(ctx context.Context, req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	switch req.ItemID {
	case 1:
		return execPersonal(req)
	case 2:
		return execNPKI(req, out)
	case 3:
		return execBrowser(ctx, req, out)
	case 4:
		return execDriver(ctx, req)
	case 5:
		return execApps(ctx, req)
	case 6:
		return execWifi(ctx, req, out)
	case 7:
		return execMisc(req)
	default:
		return basecore.ItemResult{}, fmt.Errorf("지원하지 않는 항목 번호입니다: %d", req.ItemID)
	}
}

func adminItemIDList() string {
	var ids []string
	for _, meta := range basecore.Catalog() {
		if meta.RequiresAdmin {
			ids = append(ids, fmt.Sprintf("%d", meta.ID))
		}
	}
	return strings.Join(ids, "·")
}

func printItemOutcome(out io.Writer, id int, res basecore.ItemResult) {
	fmt.Fprintf(out, "[%d] 처리=%d / 건너뜀=%d / 실패=%d\n", id, res.Copied, res.Skipped, res.Failed)
	for _, failPath := range res.FailedPaths {
		fmt.Fprintf(out, "  - 실패 경로: %s\n", failPath)
	}
}

func estimateSingleItem(folders basecore.KnownFolderPaths, itemID int, backupRoot string) (int64, error) {
	switch itemID {
	case 1:
		return personalshell.EstimateSize(personalcore.BuildPersonalPlan(folders, ""))
	case 2:
		plan, err := npkicore.BuildNPKIPlan(folders.LocalAppDataLow, backupRoot)
		if err != nil {
			return 0, err
		}
		return npkishell.EstimateSize(plan)
	case 3:
		plan, err := browsercore.BuildBrowserPlan(folders.LocalAppData, backupRoot)
		if err != nil {
			return 0, err
		}
		return browsershell.EstimateSize(plan)
	case 4:
		return drivershell.EstimateSize(resolveWinDir())
	case 7:
		plan, err := misccore.BuildMiscPlan(folders, backupRoot)
		if err != nil {
			return 0, err
		}
		return miscshell.EstimateSize(plan)
	default:
		return 0, nil
	}
}

// DefaultEstimateBytes는 선택된 항목들의 사전 예상 바이트 용량을 합산한다.
func DefaultEstimateBytes(folders basecore.KnownFolderPaths, itemIDs []int, backupRoot string) (int64, error) {
	var total int64
	for _, id := range itemIDs {
		size, err := estimateSingleItem(folders, id, backupRoot)
		if err != nil {
			return 0, err
		}
		total += size
	}
	return total, nil
}
