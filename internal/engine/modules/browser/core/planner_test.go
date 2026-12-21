package core

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildBrowserPlan(t *testing.T) {
	localApp := `C:\Users\me\AppData\Local`
	bakRoot := `E:\backup`
	got, err := BuildBrowserPlan(localApp, bakRoot)
	if err != nil {
		t.Fatalf("BuildBrowserPlan 실패: %v", err)
	}
	want := BrowserPlan{
		Specs: []BrowserSpec{
			{ID: BrowserChrome, Name: "Chrome", ProcessName: "chrome.exe", UserDataDir: filepath.Join(localApp, `Google\Chrome\User Data`), PasswordURL: "chrome://password-manager/settings"},
			{ID: BrowserEdge, Name: "Edge", ProcessName: "msedge.exe", UserDataDir: filepath.Join(localApp, `Microsoft\Edge\User Data`), PasswordURL: "edge://wallet/passwords"},
			{ID: BrowserWhale, Name: "Whale", ProcessName: "whale.exe", UserDataDir: filepath.Join(localApp, `Naver\Naver Whale\User Data`), PasswordURL: "whale://password-manager/settings"},
		},
		BackupDir:         filepath.Join(bakRoot, ModuleDirName),
		PasswordBackupDir: filepath.Join(bakRoot, ModuleDirName, PasswordsDirName),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BrowserPlan 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	_, errSrc := BuildBrowserPlan(" ", bakRoot)
	if !errors.Is(errSrc, ErrInvalidBrowserPath) {
		t.Fatalf("빈 경로 에러 불일치: got=%v want=%v", errSrc, ErrInvalidBrowserPath)
	}
}

func TestIsCSVPasswordFile(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "소문자 csv", in: "Chrome Passwords.csv", want: true},
		{name: "대문자 CSV", in: "EDGE.CSV", want: true},
		{name: "비 csv 파일", in: "Bookmarks", want: false},
		{name: "빈 문자열", in: "", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsCSVPasswordFile(tc.in); got != tc.want {
				t.Fatalf("CSV 판정 불일치(%s): got=%v want=%v", tc.in, got, tc.want)
			}
		})
	}
}
