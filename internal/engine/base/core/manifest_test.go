package core

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestNewAndValidateManifest(t *testing.T) {
	fixedNow := time.Date(2026, 12, 21, 19, 41, 0, 0, time.UTC)
	items := []ItemResult{
		{
			ItemID:      2,
			Code:        "npki",
			Copied:      1,
			Skipped:     0,
			Failed:      0,
			FailedPaths: []string{},
			Files: []FileRecord{
				{RelPath: "NPKI/yessign/cert.der", Size: 123, ModUnix: 1700000000, SHA256: "abc"},
			},
		},
	}

	got := NewManifest(fixedNow, ModeBackup, "TEST-PC", items)
	want := BackupManifest{
		Version:    ManifestSchemaVersion,
		CreatedAt:  "2026-12-21T19:41:00Z",
		Mode:       ModeBackup,
		SourceHost: "TEST-PC",
		Items:      items,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NewManifest 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}
	if err := ValidateManifest(got); err != nil {
		t.Fatalf("정상 매니페스트 검증 실패: %v", err)
	}

	badVersion := got
	badVersion.Version = 99
	if err := ValidateManifest(badVersion); !errors.Is(err, ErrInvalidManifest) {
		t.Fatalf("버전 오류 미검출: got=%v want=%v", err, ErrInvalidManifest)
	}

	badMode := got
	badMode.Mode = "unknown"
	if err := ValidateManifest(badMode); !errors.Is(err, ErrInvalidManifest) {
		t.Fatalf("모드 오류 미검출: got=%v want=%v", err, ErrInvalidManifest)
	}

	emptyTime := got
	emptyTime.CreatedAt = " "
	if err := ValidateManifest(emptyTime); !errors.Is(err, ErrInvalidManifest) {
		t.Fatalf("시각 누락 미검출: got=%v want=%v", err, ErrInvalidManifest)
	}
}
