package core

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	// NPKIItemID는 2번 공동인증서 항목 번호이다.
	NPKIItemID = 2
	// NPKICode는 2번 공동인증서 항목 코드이다.
	NPKICode = "npki"
	// ModuleDirName은 백업 루트 내 공동인증서 저장 폴더명이다.
	ModuleDirName = "02_npki"
	// NPKIFolderName은 공동인증서 표준 폴더명이다.
	NPKIFolderName = "NPKI"
	// PlaintextWarningMsg는 평문 저장 시 사용자에게 표시할 주의 문구이다.
	PlaintextWarningMsg = "주의: 공동인증서(NPKI) 개인키가 평문으로 저장되므로 USB·외장하드 분실에 각별히 주의하십시오."
)

// ErrInvalidNPKIPath는 NPKI 원본 또는 백업 루트 경로가 비어 있을 때 반환된다.
var ErrInvalidNPKIPath = errors.New("유효하지 않은 NPKI 경로입니다")

// NPKIPlan은 2번 공동인증서 백업·복원 대상 매핑 및 주의 안내이다.
type NPKIPlan struct {
	SourceDir string
	BackupDir string
	Warning   string
}

// BuildNPKIPlan은 AppData\LocalLow 경로와 백업 루트로부터 NPKI 백업·복원 플랜을 생성한다.
func BuildNPKIPlan(localAppDataLow, backupRoot string) (NPKIPlan, error) {
	trimmedSrc := strings.TrimSpace(localAppDataLow)
	trimmedBak := strings.TrimSpace(backupRoot)
	if trimmedSrc == "" || trimmedBak == "" {
		return NPKIPlan{}, ErrInvalidNPKIPath
	}
	return NPKIPlan{
		SourceDir: filepath.Join(trimmedSrc, NPKIFolderName),
		BackupDir: filepath.Join(trimmedBak, ModuleDirName, NPKIFolderName),
		Warning:   PlaintextWarningMsg,
	}, nil
}
