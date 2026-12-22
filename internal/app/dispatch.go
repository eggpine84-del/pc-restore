package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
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
	defer req.Progress.Finish()
	plan := personalcore.BuildPersonalPlan(req.Folders, "")
	if req.Mode == basecore.ModeRestore {
		return personalshell.RestoreWithProgress(plan, req.BackupRoot, req.Now, req.Progress)
	}
	return personalshell.BackupWithProgress(plan, req.BackupRoot, req.Progress)
}

func resolveWinDir() string {
	windir := strings.TrimSpace(os.Getenv("WINDIR"))
	if windir != "" {
		return windir
	}
	return strings.TrimSpace(os.Getenv("SYSTEMROOT"))
}

func execNPKI(req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	defer req.Progress.Finish()
	plan, err := npkicore.BuildNPKIPlan(req.Folders.LocalAppDataLow, req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return npkishell.RestoreWithProgress(plan, req.Now, req.Progress)
	}
	fmt.Fprintln(out, plan.Warning)
	return npkishell.BackupWithProgress(plan, req.Progress)
}

func execBrowser(ctx context.Context, req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	defer req.Progress.Finish()
	plan, err := browsercore.BuildBrowserPlan(req.Folders.LocalAppData, req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	running, detErr := browsershell.DetectRunningBrowsers(ctx, plan.Specs)
	if detErr == nil && len(running) > 0 {
		fmt.Fprintf(out, "경고: 실행 중인 브라우저 감지(%s). 북마크 손상 방지를 위해 종료 후 실행을 권장합니다.\n", strings.Join(running, ", "))
	}
	if req.Mode == basecore.ModeRestore {
		return browsershell.RestoreWithProgress(plan, req.Now, req.Progress)
	}
	return browsershell.BackupWithProgress(plan, req.Progress)
}

func execDriver(ctx context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
	defer req.Progress.Finish()
	plan, err := drivercore.BuildDriverPlan(resolveWinDir(), req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return drivershell.RestoreWithProgress(ctx, plan, req.Progress)
	}
	return drivershell.BackupWithProgress(ctx, plan, req.Progress)
}

func execApps(ctx context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
	defer req.Progress.Finish()
	plan, err := appscore.BuildAppsPlan(req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return appsshell.RestoreWithProgress(ctx, plan, req.Progress)
	}
	return appsshell.BackupWithProgress(ctx, plan, req.Progress)
}

func execWifi(ctx context.Context, req ExecItemRequest, out io.Writer) (basecore.ItemResult, error) {
	defer req.Progress.Finish()
	plan, err := wificore.BuildWifiPlan(req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return wifishell.RestoreWithProgress(ctx, plan, req.Progress)
	}
	fmt.Fprintln(out, plan.Warning)
	return wifishell.BackupWithProgress(ctx, plan, req.Progress)
}

func execMisc(req ExecItemRequest) (basecore.ItemResult, error) {
	defer req.Progress.Finish()
	plan, err := misccore.BuildMiscPlan(req.Folders, req.BackupRoot)
	if err != nil {
		return basecore.ItemResult{}, err
	}
	if req.Mode == basecore.ModeRestore {
		return miscshell.RestoreWithProgress(plan, req.Now, req.Progress)
	}
	return miscshell.BackupWithProgress(plan, req.Progress)
}

func checkAdminNotice(deps AppDeps) error {
	isAdmin, err := deps.IsAdmin()
	if err != nil {
		return err
	}
	if !isAdmin {
		fmt.Fprintf(deps.Out, "경고: 관리자 권한이 아닙니다. %s번 항목은 관리자 권한 실행이 필요합니다.\n", adminItemIDList())
	}
	return nil
}

const modeRecovery = "recovery"

func openRecoveryWithDeps(ctx context.Context, deps AppDeps) error {
	if deps.OpenRecovery == nil {
		return fmt.Errorf("Windows 복구 설정 실행기가 연결되지 않았습니다")
	}
	if err := deps.OpenRecovery(ctx); err != nil {
		return err
	}
	fmt.Fprintln(deps.Out, "Windows 초기화(복구) 설정 화면을 열었습니다.")
	return nil
}

func handleRecoveryMode(ctx context.Context, reader *bufio.Reader, deps AppDeps) error {
	ans, err := readLine(reader, deps.Out, "백업을 먼저 완료하셨습니까? Windows 초기화(복구) 설정 화면을 여시겠습니까? (Y/N): ")
	if err != nil {
		return err
	}
	if !strings.EqualFold(ans, "Y") {
		return ErrCancelled
	}
	return openRecoveryWithDeps(ctx, deps)
}

func promptPostBackupRecovery(ctx context.Context, reader *bufio.Reader, deps AppDeps, drive basecore.DriveInfo, results []basecore.ItemResult) error {
	totalFailed := 0
	for _, r := range results {
		totalFailed += r.Failed
	}
	if !basecore.CanOfferRecoveryAfterBackup(drive, totalFailed) {
		return nil
	}
	ans, err := readLine(reader, deps.Out, "Windows 초기화(복구) 설정 화면을 바로 여시겠습니까? (Y/N): ")
	if err != nil || !strings.EqualFold(ans, "Y") {
		return nil
	}
	return openRecoveryWithDeps(ctx, deps)
}

func selectBackupDrive(reader *bufio.Reader, deps AppDeps) (basecore.DriveInfo, error) {
	drives, err := deps.ListDrives()
	if err != nil {
		return basecore.DriveInfo{}, err
	}
	if len(drives) == 0 {
		return basecore.DriveInfo{}, ErrNoAvailableDrive
	}
	fmt.Fprintln(deps.Out, "=== 백업 저장 드라이브 목록 ===")
	for i, d := range drives {
		tag := ""
		if d.IsSystem {
			tag = " [주의: 시스템 드라이브]"
		}
		freeGB := float64(d.FreeBytes) / float64(bytesPerGB)
		fmt.Fprintf(deps.Out, "[%d] %s (%s) 여유 %.1f GB%s\n", i+1, d.Letter, d.RootPath, freeGB, tag)
	}
	raw, err := readLine(reader, deps.Out, "드라이브 번호를 선택하십시오: ")
	if err != nil {
		return basecore.DriveInfo{}, err
	}
	idx, err := strconv.Atoi(raw)
	if err != nil || idx < 1 || idx > len(drives) {
		return basecore.DriveInfo{}, ErrInvalidTargetPath
	}
	return drives[idx-1], nil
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
