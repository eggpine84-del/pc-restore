package core

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	// BrowserItemID는 3번 브라우저 항목 번호이다.
	BrowserItemID = 3
	// BrowserCode는 3번 브라우저 항목 코드이다.
	BrowserCode = "browser"
	// ModuleDirName은 백업 루트 내 브라우저 데이터 폴더명이다.
	ModuleDirName = "03_browser"
	// BookmarksFileName은 크로미움 계열 즐겨찾기 파일명이다.
	BookmarksFileName = "Bookmarks"
	// PasswordsDirName은 비밀번호 CSV 저장 하위 폴더명이다.
	PasswordsDirName = "passwords"
	// BrowserChrome은 크롬 식별자이다.
	BrowserChrome = "chrome"
	// BrowserEdge는 엣지 식별자이다.
	BrowserEdge = "edge"
	// BrowserWhale은 웨일 식별자이다.
	BrowserWhale = "whale"
	csvExtension = ".csv"
)

// ErrInvalidBrowserPath는 LocalAppData 또는 백업 루트 경로가 비어 있을 때 반환된다.
var ErrInvalidBrowserPath = errors.New("유효하지 않은 브라우저 경로입니다")

// BrowserSpec은 단일 크로미움 브라우저의 경로 및 프로세스 정보이다.
type BrowserSpec struct {
	ID          string
	Name        string
	ProcessName string
	UserDataDir string
	PasswordURL string
}

// BrowserPlan은 3번 브라우저 즐겨찾기·비밀번호 CSV 작업 플랜이다.
type BrowserPlan struct {
	Specs             []BrowserSpec
	BackupDir         string
	PasswordBackupDir string
}

// BuildBrowserPlan은 LocalAppData 경로와 백업 루트로부터 3대 브라우저 플랜을 생성한다.
func BuildBrowserPlan(localAppData, backupRoot string) (BrowserPlan, error) {
	trimmedLocal := strings.TrimSpace(localAppData)
	trimmedBak := strings.TrimSpace(backupRoot)
	if trimmedLocal == "" || trimmedBak == "" {
		return BrowserPlan{}, ErrInvalidBrowserPath
	}
	bakDir := filepath.Join(trimmedBak, ModuleDirName)
	return BrowserPlan{
		Specs: []BrowserSpec{
			{ID: BrowserChrome, Name: "Chrome", ProcessName: "chrome.exe", UserDataDir: filepath.Join(trimmedLocal, `Google\Chrome\User Data`), PasswordURL: "chrome://password-manager/settings"},
			{ID: BrowserEdge, Name: "Edge", ProcessName: "msedge.exe", UserDataDir: filepath.Join(trimmedLocal, `Microsoft\Edge\User Data`), PasswordURL: "edge://wallet/passwords"},
			{ID: BrowserWhale, Name: "Whale", ProcessName: "whale.exe", UserDataDir: filepath.Join(trimmedLocal, `Naver\Naver Whale\User Data`), PasswordURL: "whale://password-manager/settings"},
		},
		BackupDir:         bakDir,
		PasswordBackupDir: filepath.Join(bakDir, PasswordsDirName),
	}, nil
}

// IsCSVPasswordFile은 파일명이 비밀번호 내보내기 CSV 확장자인지 판별한다.
func IsCSVPasswordFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(name)), csvExtension)
}
