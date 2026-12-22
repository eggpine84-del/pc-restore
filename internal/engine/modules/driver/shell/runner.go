package shell

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/driver/core"
)

const (
	driverCmdTimeout = 10 * time.Minute
	reportFileName   = "driver_report.txt"
	dirPerm          = 0o755
	driverStoreRel   = `System32\DriverStore\FileRepository`
)

// CommandExec는 테스트 시 외부 명령 실행기를 교체할 수 있는 함수 시그니처이다.
type CommandExec func(context.Context, baseshell.CommandRequest) (baseshell.CommandResult, error)

func newDriverResult() basecore.ItemResult {
	return basecore.ItemResult{
		ItemID:      core.DriverItemID,
		Code:        core.DriverCode,
		FailedPaths: []string{},
		Files:       []basecore.FileRecord{},
	}
}

func runSingleStep(ctx context.Context, cmd core.DriverArgs, stepLabel string, progress *baseshell.ItemProgress, execFn CommandExec) (baseshell.CommandResult, error) {
	return execFn(ctx, baseshell.CommandRequest{
		Name:    cmd.Name,
		Args:    cmd.Args,
		Timeout: driverCmdTimeout,
		OnTick:  progress.TickFunc(stepLabel),
	})
}

func countInfFiles(dir string) int {
	count := 0
	walkErr := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(d.Name()), ".inf") {
			count++
		}
		return nil
	})
	if walkErr != nil {
		return count
	}
	return count
}

type driverPipelineReq struct {
	plan      core.DriverPlan
	pbmCmd    core.DriverArgs
	pnpCmd    core.DriverArgs
	isRestore bool
	progress  *baseshell.ItemProgress
}

func driverStepLabels(isRestore bool) (string, string) {
	if isRestore {
		return "PrintBrm 프린터 복원 (1/2)", "pnputil 드라이버 설치 (2/2)"
	}
	return "PrintBrm 프린터 백업 (1/2)", "pnputil 드라이버 추출 (2/2)"
}

func runPnpStep(ctx context.Context, req driverPipelineReq, pnpLabel string, execFn CommandExec) (int, bool, string) {
	pnpRes, pnpErr := runSingleStep(ctx, req.pnpCmd, pnpLabel, req.progress, execFn)
	if req.isRestore {
		if pnpErr != nil || !core.IsPnpRestoreSuccessCode(pnpRes.ExitCode) {
			return 0, false, fmt.Sprintf("[실패] pnputil exit=%d err=%v stderr=%s", pnpRes.ExitCode, pnpErr, strings.TrimSpace(pnpRes.Stderr))
		}
		infCount := core.ParseInfCount(pnpRes.Stdout)
		if pnpRes.ExitCode == core.PnpExitRebootRequired {
			return infCount, true, fmt.Sprintf("[성공/재부팅 필요] pnputil 처리 건수=%d", infCount)
		}
		return infCount, true, fmt.Sprintf("[성공] pnputil 처리 건수=%d", infCount)
	}
	if pnpErr != nil || pnpRes.ExitCode != 0 {
		return 0, false, fmt.Sprintf("[실패] pnputil exit=%d err=%v stderr=%s", pnpRes.ExitCode, pnpErr, strings.TrimSpace(pnpRes.Stderr))
	}
	infCount := countInfFiles(req.plan.DriversDir)
	return infCount, true, fmt.Sprintf("[성공] pnputil 추출 INF=%d", infCount)
}

func runDriverPipeline(ctx context.Context, req driverPipelineReq, execFn CommandExec) (basecore.ItemResult, error) {
	if err := os.MkdirAll(req.plan.DriversDir, dirPerm); err != nil {
		return newDriverResult(), fmt.Errorf("드라이버 폴더 생성 실패(%s): %w", req.plan.DriversDir, err)
	}
	pbmLabel, pnpLabel := driverStepLabels(req.isRestore)
	res := newDriverResult()
	var logs []string

	pbmRes, pbmErr := runSingleStep(ctx, req.pbmCmd, pbmLabel, req.progress, execFn)
	if pbmErr != nil || pbmRes.ExitCode != 0 {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, req.pbmCmd.Name)
		logs = append(logs, fmt.Sprintf("[실패] PrintBrm exit=%d err=%v stderr=%s", pbmRes.ExitCode, pbmErr, strings.TrimSpace(pbmRes.Stderr)))
	} else {
		res.Copied++
		logs = append(logs, "[성공] PrintBrm 완료")
	}

	infCount, ok, pnpLog := runPnpStep(ctx, req, pnpLabel, execFn)
	if !ok {
		res.Failed++
		res.FailedPaths = append(res.FailedPaths, req.pnpCmd.Name)
	} else {
		res.Copied += infCount
	}
	logs = append(logs, pnpLog)

	reportPath := filepath.Join(filepath.Dir(req.plan.PrinterFile), reportFileName)
	if err := baseshell.WriteAtomic(reportPath, []byte(strings.Join(logs, "\n")+"\n")); err != nil {
		return res, err
	}
	return res, nil
}

// EstimateSize는 DriverStore/FileRepository 폴더의 예상 용량(바이트)을 계산한다.
func EstimateSize(windir string) (int64, error) {
	if strings.TrimSpace(windir) == "" {
		return 0, nil
	}
	return baseshell.CalcDirSize(filepath.Join(windir, driverStoreRel), nil)
}

// BackupWithExec는 주입된 실행기로 PrintBrm과 pnputil 백업을 수행한다.
func BackupWithExec(ctx context.Context, plan core.DriverPlan, execFn CommandExec) (basecore.ItemResult, error) {
	return runDriverPipeline(ctx, driverPipelineReq{
		plan:      plan,
		pbmCmd:    core.BuildPrintBrmBackupArgs(plan),
		pnpCmd:    core.BuildPnpExportArgs(plan),
		isRestore: false,
	}, execFn)
}

// RestoreWithExec는 주입된 실행기로 PrintBrm과 pnputil 복원을 수행한다.
func RestoreWithExec(ctx context.Context, plan core.DriverPlan, execFn CommandExec) (basecore.ItemResult, error) {
	return runDriverPipeline(ctx, driverPipelineReq{
		plan:      plan,
		pbmCmd:    core.BuildPrintBrmRestoreArgs(plan),
		pnpCmd:    core.BuildPnpImportArgs(plan),
		isRestore: true,
	}, execFn)
}

// BackupWithProgress는 진행률 추적기와 함께 4번 프린터·드라이버 백업을 수행한다.
func BackupWithProgress(ctx context.Context, plan core.DriverPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return runDriverPipeline(ctx, driverPipelineReq{
		plan:      plan,
		pbmCmd:    core.BuildPrintBrmBackupArgs(plan),
		pnpCmd:    core.BuildPnpExportArgs(plan),
		isRestore: false,
		progress:  progress,
	}, baseshell.RunCommand)
}

// RestoreWithProgress는 진행률 추적기와 함께 4번 프린터·드라이버 복원을 수행한다.
func RestoreWithProgress(ctx context.Context, plan core.DriverPlan, progress *baseshell.ItemProgress) (basecore.ItemResult, error) {
	return runDriverPipeline(ctx, driverPipelineReq{
		plan:      plan,
		pbmCmd:    core.BuildPrintBrmRestoreArgs(plan),
		pnpCmd:    core.BuildPnpImportArgs(plan),
		isRestore: true,
		progress:  progress,
	}, baseshell.RunCommand)
}

// Backup은 시스템 기본 실행기로 4번 프린터·드라이버 백업을 수행한다.
func Backup(ctx context.Context, plan core.DriverPlan) (basecore.ItemResult, error) {
	return BackupWithProgress(ctx, plan, nil)
}

// Restore는 시스템 기본 실행기로 4번 프린터·드라이버 복원을 수행한다.
func Restore(ctx context.Context, plan core.DriverPlan) (basecore.ItemResult, error) {
	return RestoreWithProgress(ctx, plan, nil)
}
