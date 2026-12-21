package app

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
)

func TestRunBackupAll(t *testing.T) {
	bakRootParent := t.TempDir()
	var out bytes.Buffer
	var executed []int
	fixedNow := time.Date(2026, 12, 21, 19, 50, 0, 0, time.UTC)

	deps := AppDeps{
		In:             strings.NewReader("1\n1\nA\n"),
		Out:            &out,
		Now:            func() time.Time { return fixedNow },
		IsAdmin:        func() (bool, error) { return true, nil },
		ListDrives:     func() ([]basecore.DriveInfo, error) { return []basecore.DriveInfo{{Letter: "E:", RootPath: bakRootParent, FreeBytes: 500000000, IsSystem: false}}, nil },
		ResolveFolders: func() (basecore.KnownFolderPaths, error) { return basecore.KnownFolderPaths{}, nil },
		HostName:       func() (string, error) { return "MY-PC", nil },
		EstimateBytes:  func(_ basecore.KnownFolderPaths, _ []int, _ string) (int64, error) { return 1024, nil },
		ExecuteItem: func(_ context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
			executed = append(executed, req.ItemID)
			return basecore.ItemResult{ItemID: req.ItemID, Code: "ok", Copied: 1, FailedPaths: []string{}, Files: []basecore.FileRecord{}}, nil
		},
	}

	if err := Run(context.Background(), deps); err != nil {
		t.Fatalf("백업 전체 실행 실패: %v\nout=%s", err, out.String())
	}
	wantIDs := []int{1, 2, 3, 4, 5, 6, 7}
	if !reflect.DeepEqual(executed, wantIDs) {
		t.Fatalf("실행 항목 불일치: got=%v want=%v", executed, wantIDs)
	}
	expectedDir := filepath.Join(bakRootParent, "backup_20261221_195000")
	m, err := baseshell.LoadManifest(expectedDir)
	if err != nil {
		t.Fatalf("manifest.json 검증 실패(%s): %v", expectedDir, err)
	}
	if m.Mode != basecore.ModeBackup || len(m.Items) != 7 || m.SourceHost != "MY-PC" {
		t.Fatalf("매니페스트 내용 불일치: %+v", m)
	}
}

func TestRunRestoreSelected(t *testing.T) {
	bakDir := t.TempDir()
	var out bytes.Buffer
	var executed []int
	fixedNow := time.Date(2026, 12, 21, 19, 51, 0, 0, time.UTC)

	seedManifest := basecore.NewManifest(fixedNow, basecore.ModeBackup, "OLD-PC", []basecore.ItemResult{})
	if err := baseshell.SaveManifest(bakDir, seedManifest); err != nil {
		t.Fatalf("사전 manifest.json 생성 실패: %v", err)
	}

	deps := AppDeps{
		In:             strings.NewReader("2\n\"" + bakDir + "\"\n3,1\n"),
		Out:            &out,
		Now:            func() time.Time { return fixedNow },
		IsAdmin:        func() (bool, error) { return true, nil },
		ListDrives:     func() ([]basecore.DriveInfo, error) { return []basecore.DriveInfo{}, nil },
		ResolveFolders: func() (basecore.KnownFolderPaths, error) { return basecore.KnownFolderPaths{}, nil },
		HostName:       func() (string, error) { return "NEW-PC", nil },
		EstimateBytes:  func(_ basecore.KnownFolderPaths, _ []int, _ string) (int64, error) { return 0, nil },
		ExecuteItem: func(_ context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
			executed = append(executed, req.ItemID)
			if req.Mode != basecore.ModeRestore {
				t.Fatalf("복원 모드 불일치: got=%s want=%s", req.Mode, basecore.ModeRestore)
			}
			return basecore.ItemResult{ItemID: req.ItemID, Code: "ok", Copied: 1, FailedPaths: []string{}, Files: []basecore.FileRecord{}}, nil
		},
	}

	if err := Run(context.Background(), deps); err != nil {
		t.Fatalf("선택 복원 실패: %v\nout=%s", err, out.String())
	}
	wantIDs := []int{1, 3}
	if !reflect.DeepEqual(executed, wantIDs) {
		t.Fatalf("복원 실행 항목 불일치: got=%v want=%v", executed, wantIDs)
	}
}

func TestRunRestoreRejectsInvalidDir(t *testing.T) {
	emptyDir := t.TempDir()
	var out bytes.Buffer
	deps := AppDeps{
		In:             strings.NewReader("2\n" + emptyDir + "\n1\n"),
		Out:            &out,
		Now:            func() time.Time { return time.Date(2026, 12, 21, 19, 53, 0, 0, time.UTC) },
		IsAdmin:        func() (bool, error) { return true, nil },
		ListDrives:     func() ([]basecore.DriveInfo, error) { return []basecore.DriveInfo{}, nil },
		ResolveFolders: func() (basecore.KnownFolderPaths, error) { return basecore.KnownFolderPaths{}, nil },
		HostName:       func() (string, error) { return "NEW-PC", nil },
		EstimateBytes:  func(_ basecore.KnownFolderPaths, _ []int, _ string) (int64, error) { return 0, nil },
		ExecuteItem: func(_ context.Context, _ ExecItemRequest) (basecore.ItemResult, error) {
			return basecore.ItemResult{}, nil
		},
	}
	if err := Run(context.Background(), deps); !errors.Is(err, ErrInvalidTargetPath) {
		t.Fatalf("manifest 누락 폴더 차단 실패: got=%v want=%v", err, ErrInvalidTargetPath)
	}
}

func TestRunBackupNoDrivesAndFailedPaths(t *testing.T) {
	var outNoDrive bytes.Buffer
	depsNoDrive := AppDeps{
		In:             strings.NewReader("1\n"),
		Out:            &outNoDrive,
		Now:            func() time.Time { return time.Date(2026, 12, 21, 19, 54, 0, 0, time.UTC) },
		IsAdmin:        func() (bool, error) { return false, nil },
		ListDrives:     func() ([]basecore.DriveInfo, error) { return []basecore.DriveInfo{}, nil },
		ResolveFolders: func() (basecore.KnownFolderPaths, error) { return basecore.KnownFolderPaths{}, nil },
		HostName:       func() (string, error) { return "MY-PC", nil },
		EstimateBytes:  func(_ basecore.KnownFolderPaths, _ []int, _ string) (int64, error) { return 0, nil },
		ExecuteItem:    func(_ context.Context, _ ExecItemRequest) (basecore.ItemResult, error) { return basecore.ItemResult{}, nil },
	}
	if err := Run(context.Background(), depsNoDrive); !errors.Is(err, ErrNoAvailableDrive) {
		t.Fatalf("드라이브 0개 에러 불일치: got=%v want=%v", err, ErrNoAvailableDrive)
	}
	if !strings.Contains(outNoDrive.String(), "5") {
		t.Fatalf("관리자 안내에 5번 항목 누락: %s", outNoDrive.String())
	}

	bakParent := t.TempDir()
	var outFail bytes.Buffer
	depsFail := depsNoDrive
	depsFail.In = strings.NewReader("1\n1\n2\n")
	depsFail.Out = &outFail
	depsFail.ListDrives = func() ([]basecore.DriveInfo, error) {
		return []basecore.DriveInfo{{Letter: "E:", RootPath: bakParent, FreeBytes: 500000000}}, nil
	}
	depsFail.ExecuteItem = func(_ context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
		return basecore.ItemResult{ItemID: req.ItemID, Code: "npki", Failed: 1, FailedPaths: []string{`C:\locked\signPri.key`}, Files: []basecore.FileRecord{}}, nil
	}
	if err := Run(context.Background(), depsFail); err != nil {
		t.Fatalf("부분 실패 실행 오류 반환: %v", err)
	}
	if !strings.Contains(outFail.String(), `C:\locked\signPri.key`) {
		t.Fatalf("실패 경로가 출력되지 않음: %s", outFail.String())
	}
}

func TestRunBackupBlocksLowDiskSpace(t *testing.T) {
	bakRootParent := t.TempDir()
	var out bytes.Buffer
	callCount := 0

	deps := AppDeps{
		In:             strings.NewReader("1\n1\n1\n"),
		Out:            &out,
		Now:            func() time.Time { return time.Date(2026, 12, 21, 19, 52, 0, 0, time.UTC) },
		IsAdmin:        func() (bool, error) { return true, nil },
		ListDrives:     func() ([]basecore.DriveInfo, error) { return []basecore.DriveInfo{{Letter: "E:", RootPath: bakRootParent, FreeBytes: 1000, IsSystem: false}}, nil },
		ResolveFolders: func() (basecore.KnownFolderPaths, error) { return basecore.KnownFolderPaths{}, nil },
		HostName:       func() (string, error) { return "MY-PC", nil },
		EstimateBytes:  func(_ basecore.KnownFolderPaths, _ []int, _ string) (int64, error) { return 500000, nil },
		ExecuteItem: func(_ context.Context, _ ExecItemRequest) (basecore.ItemResult, error) {
			callCount++
			return basecore.ItemResult{}, nil
		},
	}

	err := Run(context.Background(), deps)
	if !errors.Is(err, ErrInsufficientSpace) {
		t.Fatalf("용량 부족 에러 불일치: got=%v want=%v", err, ErrInsufficientSpace)
	}
	if callCount != 0 {
		t.Fatalf("용량 부족 시 실행이 차단되지 않음: callCount=%d", callCount)
	}
}
