package shell

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/driver/core"
)

func TestDriverBackupAndRestoreWithExec(t *testing.T) {
	root := t.TempDir()
	plan, err := core.BuildDriverPlan(`C:\Windows`, root)
	if err != nil {
		t.Fatalf("BuildDriverPlan 실패: %v", err)
	}

	var calls []string
	okExec := func(_ context.Context, req baseshell.CommandRequest) (baseshell.CommandResult, error) {
		calls = append(calls, req.Name)
		if req.Name == core.PnpUtilExe {
			if err := baseshell.WriteAtomic(filepath.Join(plan.DriversDir, "pkg1", "a.inf"), []byte("[Version]")); err != nil {
				return baseshell.CommandResult{}, err
			}
			if err := baseshell.WriteAtomic(filepath.Join(plan.DriversDir, "pkg2", "b.inf"), []byte("[Version]")); err != nil {
				return baseshell.CommandResult{}, err
			}
			return baseshell.CommandResult{ExitCode: 0, Stdout: "내보내는 중: oem1.inf\n"}, nil
		}
		return baseshell.CommandResult{ExitCode: 0, Stdout: "printbrm ok\n"}, nil
	}

	bakRes, err := BackupWithExec(context.Background(), plan, okExec)
	if err != nil {
		t.Fatalf("BackupWithExec 실패: %v", err)
	}
	if bakRes.Copied != 3 || bakRes.Failed != 0 || len(calls) != 2 {
		t.Fatalf("백업 통계 불일치: res=%+v calls=%v", bakRes, calls)
	}
	reportPath := filepath.Join(filepath.Dir(plan.PrinterFile), reportFileName)
	if _, err := os.Stat(reportPath); err != nil {
		t.Fatalf("드라이버 리포트 누락: %v", err)
	}

	// 부분 실패 및 pnputil 재부팅 필요(3010) 정상 판정 검증
	partialExec := func(_ context.Context, req baseshell.CommandRequest) (baseshell.CommandResult, error) {
		if req.Name == plan.PrintBrmExe {
			return baseshell.CommandResult{ExitCode: 1, Stderr: "spooler error"}, nil
		}
		return baseshell.CommandResult{ExitCode: core.PnpExitRebootRequired, Stdout: "Published Name: oem1.inf\n"}, nil
	}
	restoreRes, err := RestoreWithExec(context.Background(), plan, partialExec)
	if err != nil {
		t.Fatalf("RestoreWithExec 부분 실패 오류 반환됨: %v", err)
	}
	if restoreRes.Copied != 1 || restoreRes.Failed != 1 || len(restoreRes.FailedPaths) != 1 {
		t.Fatalf("부분 실패 통계 불일치: %+v", restoreRes)
	}
}
