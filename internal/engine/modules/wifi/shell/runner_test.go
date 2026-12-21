package shell

import (
	"context"
	"path/filepath"
	"testing"

	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/wifi/core"
)

func TestWifiBackupAndRestoreWithExec(t *testing.T) {
	root := t.TempDir()
	plan, err := core.BuildWifiPlan(root)
	if err != nil {
		t.Fatalf("BuildWifiPlan 실패: %v", err)
	}

	mockExport := func(_ context.Context, _ baseshell.CommandRequest) (baseshell.CommandResult, error) {
		if err := baseshell.WriteAtomic(filepath.Join(plan.BackupDir, "Wi-Fi-우리집 5G.xml"), []byte("<WLANProfile/>")); err != nil {
			return baseshell.CommandResult{}, err
		}
		if err := baseshell.WriteAtomic(filepath.Join(plan.BackupDir, "Wi-Fi-FailNet.xml"), []byte("<WLANProfile/>")); err != nil {
			return baseshell.CommandResult{}, err
		}
		return baseshell.CommandResult{ExitCode: 0, Stdout: "exported"}, nil
	}

	bakRes, err := BackupWithExec(context.Background(), plan, mockExport)
	if err != nil {
		t.Fatalf("BackupWithExec 실패: %v", err)
	}
	if bakRes.Copied != 2 || bakRes.Failed != 0 || len(bakRes.Files) != 2 {
		t.Fatalf("백업 통계 불일치: %+v", bakRes)
	}
	if bakRes.Files[0].SHA256 == "" {
		t.Fatalf("SHA-256 해시 누락: %+v", bakRes.Files[0])
	}

	mockImport := func(_ context.Context, req baseshell.CommandRequest) (baseshell.CommandResult, error) {
		if len(req.Args) > 3 && req.Args[3] == "filename="+filepath.Join(plan.BackupDir, "Wi-Fi-FailNet.xml") {
			return baseshell.CommandResult{ExitCode: 1, Stderr: "invalid profile"}, nil
		}
		return baseshell.CommandResult{ExitCode: 0, Stdout: "added"}, nil
	}

	res, err := RestoreWithExec(context.Background(), plan, mockImport)
	if err != nil {
		t.Fatalf("RestoreWithExec 실패: %v", err)
	}
	if res.Copied != 1 || res.Failed != 1 || len(res.FailedPaths) != 1 {
		t.Fatalf("복원 통계 불일치: %+v", res)
	}
}
