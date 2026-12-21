package core

import (
	"path/filepath"
	"strings"

	basecore "pc_restore/internal/engine/base/core"
)

const (
	// PersonalItemID는 1번 개인 파일 항목 번호이다.
	PersonalItemID = 1
	// PersonalCode는 1번 개인 파일 항목 코드이다.
	PersonalCode = "personal"
	// ModuleDirName은 백업 루트 내 개인 파일 저장 폴더명이다.
	ModuleDirName = "01_personal"
	// CategoryDesktop은 바탕화면 카테고리명이다.
	CategoryDesktop = "desktop"
	// CategoryDocuments는 문서 카테고리명이다.
	CategoryDocuments = "documents"
	// CategoryDownloads는 다운로드 카테고리명이다.
	CategoryDownloads = "downloads"
	// CategoryPictures는 사진 카테고리명이다.
	CategoryPictures = "pictures"
	// CategoryKakaoTalk은 카카오톡 받은 파일 카테고리명이다.
	CategoryKakaoTalk = "kakaotalk"
	// KakaoTalkDefaultRel은 문서 폴더 내 기본 카카오톡 받은 파일 폴더명이다.
	KakaoTalkDefaultRel = "카카오톡 받은 파일"
	myGamesFolderName   = "My Games"
)

// PersonalSource는 단일 개인 파일 카테고리의 원본·백업 매핑 정보이다.
type PersonalSource struct {
	Category     string
	SourceDir    string
	BackupSubDir string
}

// PersonalPlan은 1번 개인 파일 전체 백업·복원 대상 목록이다.
type PersonalPlan struct {
	Sources []PersonalSource
}

// BuildPersonalPlan은 KnownFolder 경로와 선택적 카카오톡 폴더로 개인 파일 플랜을 생성한다.
func BuildPersonalPlan(folders basecore.KnownFolderPaths, kakaoCustomDir string) PersonalPlan {
	kakaoDir := strings.TrimSpace(kakaoCustomDir)
	if kakaoDir == "" && folders.Documents != "" {
		kakaoDir = filepath.Join(folders.Documents, KakaoTalkDefaultRel)
	}
	return PersonalPlan{
		Sources: []PersonalSource{
			{Category: CategoryDesktop, SourceDir: folders.Desktop, BackupSubDir: filepath.Join(ModuleDirName, CategoryDesktop)},
			{Category: CategoryDocuments, SourceDir: folders.Documents, BackupSubDir: filepath.Join(ModuleDirName, CategoryDocuments)},
			{Category: CategoryDownloads, SourceDir: folders.Downloads, BackupSubDir: filepath.Join(ModuleDirName, CategoryDownloads)},
			{Category: CategoryPictures, SourceDir: folders.Pictures, BackupSubDir: filepath.Join(ModuleDirName, CategoryPictures)},
			{Category: CategoryKakaoTalk, SourceDir: kakaoDir, BackupSubDir: filepath.Join(ModuleDirName, CategoryKakaoTalk)},
		},
	}
}

func hasRootDirPrefix(normRel, rootName string) bool {
	lowerRel := strings.ToLower(normRel)
	lowerRoot := strings.ToLower(rootName)
	return lowerRel == lowerRoot || strings.HasPrefix(lowerRel, lowerRoot+"/")
}

// ShouldExcludeRelPath는 문서 폴더 중복 복사 방지를 위한 상대경로 제외 여부를 판정한다.
func ShouldExcludeRelPath(category, relPath string) bool {
	if category != CategoryDocuments {
		return false
	}
	norm := strings.ReplaceAll(relPath, "\\", "/")
	return hasRootDirPrefix(norm, KakaoTalkDefaultRel) || hasRootDirPrefix(norm, myGamesFolderName)
}
