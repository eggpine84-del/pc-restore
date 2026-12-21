package core

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildDriverPlanAndArgs(t *testing.T) {
	plan, err := BuildDriverPlan(`C:\Windows`, `E:\backup`)
	if err != nil {
		t.Fatalf("BuildDriverPlan 실패: %v", err)
	}
	wantPlan := DriverPlan{
		PrintBrmExe: filepath.Join(`C:\Windows`, PrintBrmRelPath),
		PrinterFile: filepath.Join(`E:\backup`, ModuleDirName, PrinterBackupFile),
		DriversDir:  filepath.Join(`E:\backup`, ModuleDirName, DriversSubDir),
	}
	if !reflect.DeepEqual(plan, wantPlan) {
		t.Fatalf("DriverPlan 불일치:\ngot:  %+v\nwant: %+v", plan, wantPlan)
	}

	gotBak := BuildPrintBrmBackupArgs(plan)
	wantBak := DriverArgs{Name: plan.PrintBrmExe, Args: []string{"-B", "-F", plan.PrinterFile, "-O", "FORCE"}}
	if !reflect.DeepEqual(gotBak, wantBak) {
		t.Fatalf("PrintBrm 백업 인자 불일치: got=%+v want=%+v", gotBak, wantBak)
	}

	gotRes := BuildPrintBrmRestoreArgs(plan)
	wantRes := DriverArgs{Name: plan.PrintBrmExe, Args: []string{"-R", "-F", plan.PrinterFile, "-O", "FORCE"}}
	if !reflect.DeepEqual(gotRes, wantRes) {
		t.Fatalf("PrintBrm 복원 인자 불일치: got=%+v want=%+v", gotRes, wantRes)
	}

	gotExp := BuildPnpExportArgs(plan)
	wantExp := DriverArgs{Name: PnpUtilExe, Args: []string{"/export-driver", "*", plan.DriversDir}}
	if !reflect.DeepEqual(gotExp, wantExp) {
		t.Fatalf("pnputil 추출 인자 불일치: got=%+v want=%+v", gotExp, wantExp)
	}

	gotImp := BuildPnpImportArgs(plan)
	wantImp := DriverArgs{Name: PnpUtilExe, Args: []string{"/add-driver", filepath.Join(plan.DriversDir, "*.inf"), "/subdirs", "/install"}}
	if !reflect.DeepEqual(gotImp, wantImp) {
		t.Fatalf("pnputil 설치 인자 불일치: got=%+v want=%+v", gotImp, wantImp)
	}

	_, errBad := BuildDriverPlan(" ", `E:\backup`)
	if !errors.Is(errBad, ErrInvalidDriverPath) {
		t.Fatalf("빈 경로 에러 불일치: got=%v want=%v", errBad, ErrInvalidDriverPath)
	}
}

func TestParseInfCount(t *testing.T) {
	sample := "Published Name: oem1.inf\nOriginal Name: hp.inf\nPublished Name: oem2.INF\nTotal driver packages: 2\n"
	if got := ParseInfCount(sample); got != 2 {
		t.Fatalf("INF 개수 불일치: got=%d want=2", got)
	}
	if got := ParseInfCount("no drivers"); got != 0 {
		t.Fatalf("빈 출력 INF 개수 불일치: got=%d want=0", got)
	}
	if !IsPnpRestoreSuccessCode(0) || !IsPnpRestoreSuccessCode(3010) || !IsPnpRestoreSuccessCode(259) || IsPnpRestoreSuccessCode(1) {
		t.Fatalf("pnputil 복원 종료 코드 판정 오류")
	}
}
