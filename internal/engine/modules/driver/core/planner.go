package core

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	// DriverItemID는 4번 프린터·드라이버 항목 번호이다.
	DriverItemID = 4
	// DriverCode는 4번 프린터·드라이버 항목 코드이다.
	DriverCode = "driver"
	// ModuleDirName은 백업 루트 내 드라이버 저장 폴더명이다.
	ModuleDirName = "04_driver"
	// PrinterBackupFile은 PrintBrm 백업 파일명이다.
	PrinterBackupFile = "printers.printerExport"
	// DriversSubDir는 pnputil 추출 드라이버 하위 폴더명이다.
	DriversSubDir = "drivers"
	// PrintBrmRelPath는 Windows 폴더 기준 PrintBrm.exe 상대경로이다.
	PrintBrmRelPath = `System32\spool\tools\PrintBrm.exe`
	// PnpUtilExe는 Windows 기본 드라이버 관리 CLI 이름이다.
	PnpUtilExe = "pnputil.exe"
	// PnpExitRebootRequired는 드라이버 설치 성공 후 재부팅이 필요한 표준 종료 코드이다.
	PnpExitRebootRequired = 3010
	// PnpExitNoMoreItems는 이미 최신 드라이버이거나 일치 장치가 없는 표준 종료 코드이다.
	PnpExitNoMoreItems = 259
	publishedMark      = "published name"
	infExtension       = ".inf"
)

// ErrInvalidDriverPath는 Windows 또는 백업 루트 경로가 비어 있을 때 반환된다.
var ErrInvalidDriverPath = errors.New("유효하지 않은 드라이버 경로입니다")

// DriverPlan은 PrintBrm과 pnputil 작업 경로 묶음이다.
type DriverPlan struct {
	PrintBrmExe string
	PrinterFile string
	DriversDir  string
}

// DriverArgs는 외부 CLI 실행 파일과 인자 목록 DTO이다.
type DriverArgs struct {
	Name string
	Args []string
}

// BuildDriverPlan은 Windows 폴더와 백업 루트로부터 4번 드라이버 플랜을 생성한다.
func BuildDriverPlan(windir, backupRoot string) (DriverPlan, error) {
	trimmedWin := strings.TrimSpace(windir)
	trimmedBak := strings.TrimSpace(backupRoot)
	if trimmedWin == "" || trimmedBak == "" {
		return DriverPlan{}, ErrInvalidDriverPath
	}
	baseDir := filepath.Join(trimmedBak, ModuleDirName)
	return DriverPlan{
		PrintBrmExe: filepath.Join(trimmedWin, PrintBrmRelPath),
		PrinterFile: filepath.Join(baseDir, PrinterBackupFile),
		DriversDir:  filepath.Join(baseDir, DriversSubDir),
	}, nil
}

// BuildPrintBrmBackupArgs는 PrintBrm 프린터 백업 인자를 반환한다.
func BuildPrintBrmBackupArgs(plan DriverPlan) DriverArgs {
	return DriverArgs{Name: plan.PrintBrmExe, Args: []string{"-B", "-F", plan.PrinterFile, "-O", "FORCE"}}
}

// BuildPrintBrmRestoreArgs는 PrintBrm 프린터 복원 인자를 반환한다.
func BuildPrintBrmRestoreArgs(plan DriverPlan) DriverArgs {
	return DriverArgs{Name: plan.PrintBrmExe, Args: []string{"-R", "-F", plan.PrinterFile, "-O", "FORCE"}}
}

// BuildPnpExportArgs는 pnputil 전체 드라이버 추출 인자를 반환한다.
func BuildPnpExportArgs(plan DriverPlan) DriverArgs {
	return DriverArgs{Name: PnpUtilExe, Args: []string{"/export-driver", "*", plan.DriversDir}}
}

// BuildPnpImportArgs는 pnputil 드라이버 일괄 설치 인자를 반환한다.
func BuildPnpImportArgs(plan DriverPlan) DriverArgs {
	return DriverArgs{Name: PnpUtilExe, Args: []string{"/add-driver", filepath.Join(plan.DriversDir, "*.inf"), "/subdirs", "/install"}}
}

// IsPnpRestoreSuccessCode는 pnputil 복원 종료 코드가 성공/무해(0, 3010, 259) 범위인지 판정한다.
func IsPnpRestoreSuccessCode(code int) bool {
	return code == 0 || code == PnpExitRebootRequired || code == PnpExitNoMoreItems
}

// ParseInfCount는 pnputil 출력에서 게시된 .inf 드라이버 패키지 건수를 집계한다.
func ParseInfCount(stdout string) int {
	count := 0
	for _, line := range strings.Split(stdout, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		if strings.Contains(lower, publishedMark) && strings.Contains(lower, infExtension) {
			count++
		}
	}
	return count
}
