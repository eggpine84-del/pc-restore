package app

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
)

func newRecoveryTestDeps(in string, out *bytes.Buffer, drive basecore.DriveInfo, failed int, calls *int) AppDeps {
	return AppDeps{
		In:             strings.NewReader(in),
		Out:            out,
		Now:            func() time.Time { return time.Date(2026, 12, 22, 11, 0, 0, 0, time.UTC) },
		IsAdmin:        func() (bool, error) { return true, nil },
		ListDrives:     func() ([]basecore.DriveInfo, error) { return []basecore.DriveInfo{drive}, nil },
		ResolveFolders: func() (basecore.KnownFolderPaths, error) { return basecore.KnownFolderPaths{}, nil },
		HostName:       func() (string, error) { return "QA-PC", nil },
		EstimateBytes:  func(_ basecore.KnownFolderPaths, _ []int, _ string) (int64, error) { return 1024, nil },
		ExecuteItem: func(_ context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
			return basecore.ItemResult{ItemID: req.ItemID, Code: "ok", Copied: 1, Failed: failed, FailedPaths: []string{}, Files: []basecore.FileRecord{}}, nil
		},
		OpenRecovery: func(_ context.Context) error {
			*calls++
			return nil
		},
	}
}

func TestRunRecoveryModeConfirmAndCancel(t *testing.T) {
	var outOK bytes.Buffer
	callsOK := 0
	extDrive := basecore.DriveInfo{Letter: "E:", RootPath: t.TempDir(), FreeBytes: 500000000}
	depsOK := newRecoveryTestDeps("3\nY\n", &outOK, extDrive, 0, &callsOK)
	if err := Run(context.Background(), depsOK); err != nil {
		t.Fatalf("단독 실행 Y 실패: %v", err)
	}
	if callsOK != 1 {
		t.Fatalf("OpenRecovery 호출 횟수 = %d, want 1", callsOK)
	}
	if !strings.Contains(outOK.String(), "Windows 초기화(복구) 설정 화면을 열었습니다.") {
		t.Fatalf("안내 문구 누락: %s", outOK.String())
	}

	var outNo bytes.Buffer
	callsNo := 0
	depsNo := newRecoveryTestDeps("3\nN\n", &outNo, extDrive, 0, &callsNo)
	if err := Run(context.Background(), depsNo); !errors.Is(err, ErrCancelled) {
		t.Fatalf("단독 실행 N 에러 불일치: got=%v want=%v", err, ErrCancelled)
	}
	if callsNo != 0 {
		t.Fatalf("취소 시 OpenRecovery 호출됨: %d", callsNo)
	}
}

func TestRunPostBackupRecoveryOfferAndGuard(t *testing.T) {
	var outOK bytes.Buffer
	callsOK := 0
	extDrive := basecore.DriveInfo{Letter: "E:", RootPath: t.TempDir(), FreeBytes: 500000000, IsSystem: false}
	depsOK := newRecoveryTestDeps("1\n1\n1\nY\n", &outOK, extDrive, 0, &callsOK)
	if err := Run(context.Background(), depsOK); err != nil {
		t.Fatalf("외장 백업 후 연계 Y 실패: %v", err)
	}
	if callsOK != 1 {
		t.Fatalf("외장 백업 성공 시 OpenRecovery 호출 = %d, want 1", callsOK)
	}

	var outSys bytes.Buffer
	callsSys := 0
	sysDrive := basecore.DriveInfo{Letter: "C:", RootPath: t.TempDir(), FreeBytes: 500000000, IsSystem: true}
	depsSys := newRecoveryTestDeps("1\n1\n1\nY\nY\n", &outSys, sysDrive, 0, &callsSys)
	if err := Run(context.Background(), depsSys); err != nil {
		t.Fatalf("시스템 드라이브 백업 실행 실패: %v", err)
	}
	if callsSys != 0 {
		t.Fatalf("C: 백업 시 초기화 연계가 차단되지 않음: calls=%d", callsSys)
	}

	var outFail bytes.Buffer
	callsFail := 0
	extDrive2 := basecore.DriveInfo{Letter: "E:", RootPath: t.TempDir(), FreeBytes: 500000000, IsSystem: false}
	depsFail := newRecoveryTestDeps("1\n1\n1\nY\n", &outFail, extDrive2, 1, &callsFail)
	if err := Run(context.Background(), depsFail); err != nil {
		t.Fatalf("부분 실패 백업 실행 오류: %v", err)
	}
	if callsFail != 0 {
		t.Fatalf("실패 1건 이상 시 초기화 연계가 차단되지 않음: calls=%d", callsFail)
	}
}
