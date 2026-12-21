package core

import (
	"errors"
	"path"
	"strings"
	"time"
)

const (
	// ManifestSchemaVersion은 manifest.json 스키마 버전이다.
	ManifestSchemaVersion = 1
	// ManifestFileName은 백업 루트에 저장되는 매니페스트 파일명이다.
	ManifestFileName = "manifest.json"
	// ModeBackup은 백업 실행 모드 문자열이다.
	ModeBackup = "backup"
	// ModeRestore는 복원 실행 모드 문자열이다.
	ModeRestore = "restore"
)

// ErrInvalidManifest는 매니페스트 스키마 또는 필수 필드가 손상되었을 때 반환된다.
var ErrInvalidManifest = errors.New("유효하지 않은 매니페스트 데이터입니다")

// FileRecord는 백업·복원된 개별 파일의 메타데이터와 SHA-256 체크섬이다.
type FileRecord struct {
	RelPath string `json:"rel_path"`
	Size    int64  `json:"size"`
	ModUnix int64  `json:"mod_unix"`
	SHA256  string `json:"sha256"`
}

// ItemResult는 단일 항목(1~7번)의 백업·복원 처리 통계이다.
type ItemResult struct {
	ItemID      int          `json:"item_id"`
	Code        string       `json:"code"`
	Copied      int          `json:"copied"`
	Skipped     int          `json:"skipped"`
	Failed      int          `json:"failed"`
	FailedPaths []string     `json:"failed_paths"`
	Files       []FileRecord `json:"files"`
}

// BackupManifest는 백업 루트 폴더의 전체 결과 및 무결성 원장이다.
type BackupManifest struct {
	Version    int          `json:"version"`
	CreatedAt  string       `json:"created_at"`
	Mode       string       `json:"mode"`
	SourceHost string       `json:"source_host"`
	Items      []ItemResult `json:"items"`
}

// NewManifest는 주입된 시각과 항목 결과로부터 표준 BackupManifest를 생성한다.
func NewManifest(now time.Time, mode, host string, items []ItemResult) BackupManifest {
	return BackupManifest{
		Version:    ManifestSchemaVersion,
		CreatedAt:  now.UTC().Format(time.RFC3339),
		Mode:       mode,
		SourceHost: host,
		Items:      items,
	}
}

// MergeItemResult는 부분 작업 결과를 접두 경로와 함께 대상 ItemResult에 누적 병합한다.
func MergeItemResult(dst *ItemResult, part ItemResult, prefix string) {
	dst.Copied += part.Copied
	dst.Skipped += part.Skipped
	dst.Failed += part.Failed
	dst.FailedPaths = append(dst.FailedPaths, part.FailedPaths...)
	for _, f := range part.Files {
		f.RelPath = path.Join(prefix, strings.ReplaceAll(f.RelPath, "\\", "/"))
		dst.Files = append(dst.Files, f)
	}
}

// ValidateManifest는 매니페스트 버전, 시각, 모드 유효성을 검증한다.
func ValidateManifest(m BackupManifest) error {
	if m.Version != ManifestSchemaVersion {
		return ErrInvalidManifest
	}
	if strings.TrimSpace(m.CreatedAt) == "" {
		return ErrInvalidManifest
	}
	if m.Mode != ModeBackup && m.Mode != ModeRestore {
		return ErrInvalidManifest
	}
	return nil
}
