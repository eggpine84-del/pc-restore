package shell

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestResolveKnownFolders(t *testing.T) {
	got, err := ResolveKnownFolders()
	if err != nil {
		t.Fatalf("ResolveKnownFolders 실패: %v", err)
	}
	if got.Desktop == "" || got.Documents == "" || got.Downloads == "" || got.Pictures == "" {
		t.Fatalf("필수 KnownFolder 경로 누락: %+v", got)
	}
	if got.LocalAppData == "" || got.LocalAppDataLow == "" || got.UserProfile == "" {
		t.Fatalf("AppData/Profile 경로 누락: %+v", got)
	}
}

func TestListDrives(t *testing.T) {
	drives, err := ListDrives()
	if err != nil {
		t.Fatalf("ListDrives 실패: %v", err)
	}
	if len(drives) == 0 {
		t.Fatalf("연결된 드라이브가 0건으로 조회됨")
	}
	foundSystem := false
	for _, d := range drives {
		if d.IsSystem {
			foundSystem = true
		}
		if d.Letter == "" || d.RootPath == "" {
			t.Fatalf("잘못된 드라이브 정보: %+v", d)
		}
	}
	if !foundSystem {
		t.Fatalf("시스템 드라이브 미탐지: %+v", drives)
	}
}

func TestIsAdministrator(t *testing.T) {
	got, err := IsAdministrator()
	if err != nil {
		t.Fatalf("IsAdministrator 호출 오류: %v", err)
	}
	want := windows.GetCurrentProcessToken().IsElevated()
	if got != want {
		t.Fatalf("관리자 권한 판정 불일치: got=%v want=%v", got, want)
	}
}
