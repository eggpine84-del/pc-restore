package core

import (
	"errors"
	"path/filepath"
	"strings"

	basecore "pc_restore/internal/engine/base/core"
)

const (
	// MiscItemID는 7번 기타 항목 번호이다.
	MiscItemID = 7
	// MiscCode는 7번 기타 항목 코드이다.
	MiscCode = "misc"
	// ModuleDirName은 백업 루트 내 기타 항목 저장 폴더명이다.
	ModuleDirName = "07_misc"
	// FontsSubDir는 사용자 추가 글꼴 저장 하위 폴더명이다.
	FontsSubDir = "fonts"
	// StickySubDir는 스티커 메모 DB 저장 하위 폴더명이다.
	StickySubDir = "sticky_notes"
	// GamesSubDir는 게임 세이브 저장 하위 폴더명이다.
	GamesSubDir = "game_saves"
	// StickyPkgRel은 LocalAppData 기준 스티커 메모 LocalState 상대경로이다.
	StickyPkgRel = `Packages\Microsoft.MicrosoftStickyNotes_8wekyb3d8bbwe\LocalState`
	// MyGamesRel은 Documents 기준 My Games 폴더명이다.
	MyGamesRel = "My Games"
	// SavedGamesRel은 UserProfile 기준 Saved Games 폴더명이다.
	SavedGamesRel = "Saved Games"
	userFontsRel  = `Microsoft\Windows\Fonts`
)

// ErrInvalidMiscPath는 백업 루트 경로가 비어 있을 때 반환된다.
var ErrInvalidMiscPath = errors.New("유효하지 않은 기타 항목 백업 경로입니다")

// MiscPlan은 7번 추가 글꼴·스티커 메모·게임 세이브 경로 묶음이다.
type MiscPlan struct {
	UserFontsDir  string
	StickyDir     string
	MyGamesDir    string
	SavedGamesDir string
	BackupDir     string
}

// BuildMiscPlan은 KnownFolder 경로와 백업 루트로부터 7번 플랜을 생성한다.
func BuildMiscPlan(folders basecore.KnownFolderPaths, backupRoot string) (MiscPlan, error) {
	trimmedBak := strings.TrimSpace(backupRoot)
	if trimmedBak == "" {
		return MiscPlan{}, ErrInvalidMiscPath
	}
	return MiscPlan{
		UserFontsDir:  filepath.Join(folders.LocalAppData, userFontsRel),
		StickyDir:     filepath.Join(folders.LocalAppData, StickyPkgRel),
		MyGamesDir:    filepath.Join(folders.Documents, MyGamesRel),
		SavedGamesDir: filepath.Join(folders.UserProfile, SavedGamesRel),
		BackupDir:     filepath.Join(trimmedBak, ModuleDirName),
	}, nil
}

// IsFontFile은 파일명이 지원되는 글꼴 확장자인지 판별한다.
func IsFontFile(name string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(name))) {
	case ".ttf", ".otf", ".ttc", ".fon":
		return true
	default:
		return false
	}
}

// IsStickyDBFile은 파일명이 Windows 스티커 메모 SQLite 구성 파일인지 판별한다.
func IsStickyDBFile(name string) bool {
	switch strings.ToLower(filepath.Base(strings.TrimSpace(name))) {
	case "plum.sqlite", "plum.sqlite-wal", "plum.sqlite-shm":
		return true
	default:
		return false
	}
}
