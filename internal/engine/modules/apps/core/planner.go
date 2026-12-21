package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// AppsItemID는 5번 기본 프로그램 항목 번호이다.
	AppsItemID = 5
	// AppsCode는 5번 기본 프로그램 항목 코드이다.
	AppsCode = "apps"
	// ModuleDirName은 백업 루트 내 프로그램 목록 저장 폴더명이다.
	ModuleDirName = "05_apps"
	// WingetFileName은 winget export JSON 파일명이다.
	WingetFileName = "winget-packages.json"
	// ManualReportFileName은 수동 설치 필요 앱 텍스트 리포트 파일명이다.
	ManualReportFileName = "manual-install-report.txt"
	// WingetExe는 Windows 패키지 관리자 실행 파일명이다.
	WingetExe    = "winget.exe"
	keySeparator = "|"
)

// ErrInvalidAppsPath는 백업 루트 경로가 비어 있을 때 반환된다.
var ErrInvalidAppsPath = errors.New("유효하지 않은 프로그램 백업 경로입니다")

// InstalledApp은 레지스트리에서 조회한 설치 프로그램 요약 정보이다.
type InstalledApp struct {
	Name      string
	Version   string
	Publisher string
}

// AppsPlan은 5번 winget 및 수동 설치 리포트 작업 경로 묶음이다.
type AppsPlan struct {
	BackupDir  string
	WingetFile string
	ReportFile string
}

type wingetPkg struct {
	PackageIdentifier string `json:"PackageIdentifier"`
}

type wingetSource struct {
	Packages []wingetPkg `json:"Packages"`
}

type wingetExportDoc struct {
	Sources []wingetSource `json:"Sources"`
}

// BuildAppsPlan은 백업 루트로부터 5번 프로그램 플랜을 생성한다.
func BuildAppsPlan(backupRoot string) (AppsPlan, error) {
	trimmed := strings.TrimSpace(backupRoot)
	if trimmed == "" {
		return AppsPlan{}, ErrInvalidAppsPath
	}
	dir := filepath.Join(trimmed, ModuleDirName)
	return AppsPlan{
		BackupDir:  dir,
		WingetFile: filepath.Join(dir, WingetFileName),
		ReportFile: filepath.Join(dir, ManualReportFileName),
	}, nil
}

func normalizeKey(s string) string {
	replacer := strings.NewReplacer(" ", "", ".", "", "-", "", "_", "")
	return replacer.Replace(strings.ToLower(strings.TrimSpace(s)))
}

func extractWingetKeys(wingetJSON string) []string {
	var doc wingetExportDoc
	if err := json.Unmarshal([]byte(wingetJSON), &doc); err != nil {
		return []string{}
	}
	var keys []string
	for _, src := range doc.Sources {
		for _, pkg := range src.Packages {
			keys = append(keys, strings.ToLower(strings.TrimSpace(pkg.PackageIdentifier)))
		}
	}
	return keys
}

func matchesAnyWingetKey(appName string, wingetKeys []string) bool {
	normName := normalizeKey(appName)
	if normName == "" {
		return false
	}
	for _, key := range wingetKeys {
		fullKey := normalizeKey(key)
		parts := strings.Split(key, ".")
		productKey := normalizeKey(parts[len(parts)-1])
		if fullKey != "" && (normName == fullKey || (productKey != "" && normName == productKey)) {
			return true
		}
	}
	return false
}

// FilterManualApps는 winget 목록에 없는 중복 제거·정렬된 수동 설치 대상 앱 목록을 반환한다.
func FilterManualApps(installed []InstalledApp, wingetJSON string) []InstalledApp {
	wingetKeys := extractWingetKeys(wingetJSON)
	seen := make(map[string]bool, len(installed))
	var out []InstalledApp
	for _, app := range installed {
		name := strings.TrimSpace(app.Name)
		dedupKey := strings.ToLower(name) + keySeparator + strings.TrimSpace(app.Version)
		if name == "" || seen[dedupKey] || matchesAnyWingetKey(name, wingetKeys) {
			continue
		}
		seen[dedupKey] = true
		out = append(out, InstalledApp{Name: name, Version: strings.TrimSpace(app.Version), Publisher: strings.TrimSpace(app.Publisher)})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// FormatManualReport는 수동 설치가 필요한 앱 목록을 텍스트 리포트로 생성한다.
func FormatManualReport(apps []InstalledApp) string {
	var b strings.Builder
	b.WriteString("=== winget 미지원 / 수동 설치 필요 프로그램 목록 ===\n")
	if len(apps) == 0 {
		b.WriteString("(해당 항목 없음)\n")
		return b.String()
	}
	for idx, app := range apps {
		line := fmt.Sprintf("%d. %s | 버전: %s | 제조사: %s\n", idx+1, app.Name, app.Version, app.Publisher)
		b.WriteString(line)
	}
	return b.String()
}
