package core

import (
	"path/filepath"
	"reflect"
	"testing"

	basecore "pc_restore/internal/engine/base/core"
)

func TestBuildPersonalPlan(t *testing.T) {
	folders := basecore.KnownFolderPaths{
		Desktop:   `C:\Users\me\Desktop`,
		Documents: `D:\MyDocs`,
		Downloads: `C:\Users\me\Downloads`,
		Pictures:  `C:\Users\me\Pictures`,
	}

	got := BuildPersonalPlan(folders, "")
	want := PersonalPlan{
		Sources: []PersonalSource{
			{Category: CategoryDesktop, SourceDir: `C:\Users\me\Desktop`, BackupSubDir: filepath.Join(ModuleDirName, CategoryDesktop)},
			{Category: CategoryDocuments, SourceDir: `D:\MyDocs`, BackupSubDir: filepath.Join(ModuleDirName, CategoryDocuments)},
			{Category: CategoryDownloads, SourceDir: `C:\Users\me\Downloads`, BackupSubDir: filepath.Join(ModuleDirName, CategoryDownloads)},
			{Category: CategoryPictures, SourceDir: `C:\Users\me\Pictures`, BackupSubDir: filepath.Join(ModuleDirName, CategoryPictures)},
			{Category: CategoryKakaoTalk, SourceDir: filepath.Join(`D:\MyDocs`, KakaoTalkDefaultRel), BackupSubDir: filepath.Join(ModuleDirName, CategoryKakaoTalk)},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("기본 플랜 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	custom := BuildPersonalPlan(folders, `E:\KakaoFiles`)
	if custom.Sources[4].SourceDir != `E:\KakaoFiles` {
		t.Fatalf("사용자 지정 카카오톡 경로 불일치: got=%s want=%s", custom.Sources[4].SourceDir, `E:\KakaoFiles`)
	}
}

func TestShouldExcludeRelPath(t *testing.T) {
	tests := []struct {
		name     string
		category string
		relPath  string
		want     bool
	}{
		{name: "문서 내 카카오톡 받은 파일 폴더 제외", category: CategoryDocuments, relPath: "카카오톡 받은 파일", want: true},
		{name: "문서 내 카카오톡 하위 파일 제외", category: CategoryDocuments, relPath: `카카오톡 받은 파일\report.pdf`, want: true},
		{name: "문서 내 My Games 폴더 제외", category: CategoryDocuments, relPath: "My Games/Save1", want: true},
		{name: "문서 내 소문자 my games 폴더 제외", category: CategoryDocuments, relPath: "my games/save.dat", want: true},
		{name: "문서 내 일반 파일 포함", category: CategoryDocuments, relPath: "work/plan.hwp", want: false},
		{name: "바탕화면 내 동일 이름 폴더는 포함", category: CategoryDesktop, relPath: "My Games/note.txt", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ShouldExcludeRelPath(tc.category, tc.relPath)
			if got != tc.want {
				t.Fatalf("제외 판정 불일치(%s/%s): got=%v want=%v", tc.category, tc.relPath, got, tc.want)
			}
		})
	}
}
