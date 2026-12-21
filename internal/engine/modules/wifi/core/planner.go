package core

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	// WifiItemID는 6번 Wi-Fi 프로필 항목 번호이다.
	WifiItemID = 6
	// WifiCode는 6번 Wi-Fi 프로필 항목 코드이다.
	WifiCode = "wifi"
	// ModuleDirName은 백업 루트 내 Wi-Fi 프로필 저장 폴더명이다.
	ModuleDirName = "06_wifi"
	// NetshExe는 Windows 네트워크 설정 CLI 이름이다.
	NetshExe = "netsh.exe"
	// WifiWarningMsg는 평문 Wi-Fi 비밀번호 저장 시 표시할 주의 안내이다.
	WifiWarningMsg = "주의: Wi-Fi 비밀번호가 XML 파일에 평문으로 저장되므로 USB·외장하드 분실에 주의하십시오."
	xmlExtension      = ".xml"
	folderArgPrefix   = "folder="
	filenameArgPrefix = "filename="
)

// ErrInvalidWifiPath는 백업 루트 경로가 비어 있을 때 반환된다.
var ErrInvalidWifiPath = errors.New("유효하지 않은 Wi-Fi 백업 경로입니다")

// WifiPlan은 6번 Wi-Fi 프로필 백업·복원 대상 및 주의 문구이다.
type WifiPlan struct {
	BackupDir string
	Warning   string
}

// BuildWifiPlan은 백업 루트로부터 6번 Wi-Fi 플랜을 생성한다.
func BuildWifiPlan(backupRoot string) (WifiPlan, error) {
	trimmed := strings.TrimSpace(backupRoot)
	if trimmed == "" {
		return WifiPlan{}, ErrInvalidWifiPath
	}
	return WifiPlan{
		BackupDir: filepath.Join(trimmed, ModuleDirName),
		Warning:   WifiWarningMsg,
	}, nil
}

// BuildExportArgs는 netsh wlan export profile 명령 인자를 반환한다.
func BuildExportArgs(backupDir string) []string {
	return []string{"wlan", "export", "profile", "key=clear", folderArgPrefix + backupDir}
}

// BuildImportArgs는 netsh wlan add profile 명령 인자를 반환한다.
func BuildImportArgs(xmlPath string) []string {
	return []string{"wlan", "add", "profile", filenameArgPrefix + xmlPath}
}

// IsProfileXML은 파일명이 Wi-Fi 프로필 XML 확장자인지 판별한다.
func IsProfileXML(name string) bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(name)), xmlExtension)
}
