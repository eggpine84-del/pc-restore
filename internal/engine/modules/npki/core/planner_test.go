package core

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildNPKIPlan(t *testing.T) {
	got, err := BuildNPKIPlan(`C:\Users\me\AppData\LocalLow`, `E:\backup`)
	if err != nil {
		t.Fatalf("BuildNPKIPlan 실패: %v", err)
	}
	want := NPKIPlan{
		SourceDir: filepath.Join(`C:\Users\me\AppData\LocalLow`, NPKIFolderName),
		BackupDir: filepath.Join(`E:\backup`, ModuleDirName, NPKIFolderName),
		Warning:   PlaintextWarningMsg,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NPKI 플랜 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	_, errEmptySrc := BuildNPKIPlan("  ", `E:\backup`)
	if !errors.Is(errEmptySrc, ErrInvalidNPKIPath) {
		t.Fatalf("빈 원본 경로 에러 불일치: got=%v want=%v", errEmptySrc, ErrInvalidNPKIPath)
	}
	_, errEmptyBak := BuildNPKIPlan(`C:\Users\me\AppData\LocalLow`, "")
	if !errors.Is(errEmptyBak, ErrInvalidNPKIPath) {
		t.Fatalf("빈 백업 경로 에러 불일치: got=%v want=%v", errEmptyBak, ErrInvalidNPKIPath)
	}
}
