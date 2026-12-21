package core

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	basecore "pc_restore/internal/engine/base/core"
)

func TestBuildMiscPlan(t *testing.T) {
	folders := basecore.KnownFolderPaths{
		Documents:    `C:\Users\me\Documents`,
		LocalAppData: `C:\Users\me\AppData\Local`,
		UserProfile:  `C:\Users\me`,
	}
	got, err := BuildMiscPlan(folders, `E:\backup`)
	if err != nil {
		t.Fatalf("BuildMiscPlan 실패: %v", err)
	}
	want := MiscPlan{
		UserFontsDir:  filepath.Join(folders.LocalAppData, `Microsoft\Windows\Fonts`),
		StickyDir:     filepath.Join(folders.LocalAppData, StickyPkgRel),
		MyGamesDir:    filepath.Join(folders.Documents, MyGamesRel),
		SavedGamesDir: filepath.Join(folders.UserProfile, SavedGamesRel),
		BackupDir:     filepath.Join(`E:\backup`, ModuleDirName),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MiscPlan 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	_, errBad := BuildMiscPlan(folders, " ")
	if !errors.Is(errBad, ErrInvalidMiscPath) {
		t.Fatalf("빈 경로 에러 불일치: got=%v want=%v", errBad, ErrInvalidMiscPath)
	}
}

func TestFontAndStickyPredicates(t *testing.T) {
	fontCases := []struct {
		name string
		want bool
	}{
		{"Pretendard.ttf", true},
		{"Nanum.OTF", true},
		{"Malgun.ttc", true},
		{"Old.fon", true},
		{"readme.txt", false},
	}
	for _, tc := range fontCases {
		if got := IsFontFile(tc.name); got != tc.want {
			t.Fatalf("IsFontFile(%s) 불일치: got=%v want=%v", tc.name, got, tc.want)
		}
	}

	stickyCases := []struct {
		name string
		want bool
	}{
		{"plum.sqlite", true},
		{"plum.sqlite-wal", true},
		{"plum.sqlite-shm", true},
		{"PLUM.SQLITE", true},
		{"other.db", false},
	}
	for _, tc := range stickyCases {
		if got := IsStickyDBFile(tc.name); got != tc.want {
			t.Fatalf("IsStickyDBFile(%s) 불일치: got=%v want=%v", tc.name, got, tc.want)
		}
	}
}
