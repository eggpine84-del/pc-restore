package core

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildAppsPlan(t *testing.T) {
	got, err := BuildAppsPlan(`E:\backup`)
	if err != nil {
		t.Fatalf("BuildAppsPlan 실패: %v", err)
	}
	want := AppsPlan{
		BackupDir:  filepath.Join(`E:\backup`, ModuleDirName),
		WingetFile: filepath.Join(`E:\backup`, ModuleDirName, WingetFileName),
		ReportFile: filepath.Join(`E:\backup`, ModuleDirName, ManualReportFileName),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AppsPlan 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	_, errBad := BuildAppsPlan("  ")
	if !errors.Is(errBad, ErrInvalidAppsPath) {
		t.Fatalf("빈 경로 에러 불일치: got=%v want=%v", errBad, ErrInvalidAppsPath)
	}
}

func TestFilterManualAppsAndFormat(t *testing.T) {
	installed := []InstalledApp{
		{Name: "Google Chrome", Version: "130.0", Publisher: "Google LLC"},
		{Name: "한글 2024", Version: "13.0", Publisher: "Hancom"},
		{Name: "한글 2024", Version: "13.0", Publisher: "Hancom"},
		{Name: "  ", Version: "1.0"},
		{Name: "---", Version: "1.0", Publisher: "Symbol"},
		{Name: "Adobe Acrobat", Version: "24.0", Publisher: "Adobe"},
		{Name: "Adobe Photoshop", Version: "2025", Publisher: "Adobe"},
	}
	wingetJSON := `{"Sources":[{"Packages":[{"PackageIdentifier":"Google.Chrome"},{"PackageIdentifier":"Adobe.Acrobat.Reader.64-bit"}]}]}`

	got := FilterManualApps(installed, wingetJSON)
	want := []InstalledApp{
		{Name: "---", Version: "1.0", Publisher: "Symbol"},
		{Name: "Adobe Acrobat", Version: "24.0", Publisher: "Adobe"},
		{Name: "Adobe Photoshop", Version: "2025", Publisher: "Adobe"},
		{Name: "한글 2024", Version: "13.0", Publisher: "Hancom"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("필터링 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	report := FormatManualReport(got)
	if !strings.Contains(report, "Adobe Photoshop") || !strings.Contains(report, "한글 2024") {
		t.Fatalf("리포트 내용 누락: %q", report)
	}
	if strings.Contains(report, "Google Chrome") {
		t.Fatalf("winget 포함 앱이 리포트에 혼입됨: %q", report)
	}
}
