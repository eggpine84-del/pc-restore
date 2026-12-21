package shell

import (
	"context"
	"os"
	"strings"
	"testing"

	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/apps/core"
)

func TestAppsBackupAndRestoreWithExec(t *testing.T) {
	root := t.TempDir()
	plan, err := core.BuildAppsPlan(root)
	if err != nil {
		t.Fatalf("BuildAppsPlan 실패: %v", err)
	}

	mockExec := func(_ context.Context, req baseshell.CommandRequest) (baseshell.CommandResult, error) {
		if len(req.Args) > 0 && req.Args[0] == "export" {
			data := []byte(`{"Sources":[{"Packages":[{"PackageIdentifier":"Bandisoft.Bandizip"}]}]}`)
			if err := baseshell.WriteAtomic(plan.WingetFile, data); err != nil {
				return baseshell.CommandResult{}, err
			}
			return baseshell.CommandResult{ExitCode: 0, Stdout: "exported"}, nil
		}
		return baseshell.CommandResult{ExitCode: 0, Stdout: "imported"}, nil
	}
	mockList := func() ([]core.InstalledApp, error) {
		return []core.InstalledApp{
			{Name: "Bandizip", Version: "7.35", Publisher: "Bandisoft"},
			{Name: "한컴오피스 2024", Version: "13.0", Publisher: "Hancom"},
		}, nil
	}

	bakRes, err := BackupWithExec(context.Background(), plan, mockExec, mockList)
	if err != nil {
		t.Fatalf("BackupWithExec 실패: %v", err)
	}
	if bakRes.Copied != 2 || bakRes.Failed != 0 || len(bakRes.Files) != 2 {
		t.Fatalf("백업 통계 불일치: %+v", bakRes)
	}
	reportBytes, err := os.ReadFile(plan.ReportFile)
	if err != nil {
		t.Fatalf("수동 리포트 읽기 실패: %v", err)
	}
	if !strings.Contains(string(reportBytes), "한컴오피스 2024") {
		t.Fatalf("리포트 내용 불일치: %q", string(reportBytes))
	}

	restoreRes, err := RestoreWithExec(context.Background(), plan, mockExec)
	if err != nil {
		t.Fatalf("RestoreWithExec 실패: %v", err)
	}
	if restoreRes.Copied != 1 || restoreRes.Failed != 0 {
		t.Fatalf("복원 통계 불일치: %+v", restoreRes)
	}
}
