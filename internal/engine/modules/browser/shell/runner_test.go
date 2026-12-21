package shell

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
	"pc_restore/internal/engine/modules/browser/core"
)

func TestBrowserBackupRestoreAndDetect(t *testing.T) {
	root := t.TempDir()
	localApp := filepath.Join(root, "Local")
	bakRoot := filepath.Join(root, "backup")
	plan, err := core.BuildBrowserPlan(localApp, bakRoot)
	if err != nil {
		t.Fatalf("BuildBrowserPlan 실패: %v", err)
	}

	chromeBM := filepath.Join(plan.Specs[0].UserDataDir, "Default", core.BookmarksFileName)
	edgeBM := filepath.Join(plan.Specs[1].UserDataDir, "Profile 1", core.BookmarksFileName)
	if err := baseshell.WriteAtomic(chromeBM, []byte(`{"roots":{}}`)); err != nil {
		t.Fatalf("크롬 북마크 생성 실패: %v", err)
	}
	if err := baseshell.WriteAtomic(edgeBM, []byte(`{"roots":{"a":1}}`)); err != nil {
		t.Fatalf("엣지 북마크 생성 실패: %v", err)
	}
	csvPath := filepath.Join(plan.PasswordBackupDir, "chrome_passwords.csv")
	if err := baseshell.WriteAtomic(csvPath, []byte("name,url,username,password\n")); err != nil {
		t.Fatalf("CSV 모의 파일 생성 실패: %v", err)
	}

	size, err := EstimateSize(plan)
	if err != nil {
		t.Fatalf("EstimateSize 실패: %v", err)
	}
	if size != 29 {
		t.Fatalf("예상 용량 불일치: got=%d want=29", size)
	}

	bakRes, err := Backup(plan)
	if err != nil {
		t.Fatalf("Backup 실패: %v", err)
	}
	// 북마크 2건 + 감지된 CSV 1건 = 3건 레코드
	if bakRes.Copied != 2 || bakRes.Failed != 0 || len(bakRes.Files) != 3 {
		t.Fatalf("백업 통계 불일치: %+v", bakRes)
	}

	now := time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC)
	res, err := Restore(plan, now)
	if err != nil {
		t.Fatalf("Restore 실패: %v", err)
	}
	if res.Copied != 2 || res.Failed != 0 {
		t.Fatalf("복원 통계 불일치: %+v", res)
	}
	bakFile := chromeBM + basecore.BackupSuffixPrefix + "20261221_160000"
	if _, err := os.Stat(bakFile); err != nil {
		t.Fatalf("기존 북마크 대피 파일 누락(%s): %v", bakFile, err)
	}

	mockExec := func(_ context.Context, _ baseshell.CommandRequest) (baseshell.CommandResult, error) {
		return baseshell.CommandResult{
			ExitCode: 0,
			Stdout:   `"chrome.exe","1234","Console","1","100,000 K"` + "\n" + `"notepad.exe","2345","Console","1","10,000 K"` + "\n",
		}, nil
	}
	running, err := detectRunningWithExec(context.Background(), plan.Specs, mockExec)
	if err != nil {
		t.Fatalf("실행 감지 오류: %v", err)
	}
	wantRunning := []string{"Chrome"}
	if !reflect.DeepEqual(running, wantRunning) {
		t.Fatalf("실행 감지 불일치: got=%v want=%v", running, wantRunning)
	}

	// tasklist 비-0 종료 코드 시 무음 통과 대신 에러 반환
	failExec := func(_ context.Context, _ baseshell.CommandRequest) (baseshell.CommandResult, error) {
		return baseshell.CommandResult{ExitCode: 1, Stderr: "access denied"}, nil
	}
	if _, err := detectRunningWithExec(context.Background(), plan.Specs, failExec); err == nil {
		t.Fatalf("tasklist 실패 시 에러가 반환되지 않음")
	}

	// 빈 프로필 폴더 복원 시 기존 Bookmarks 미증발 검증
	emptyProfile := filepath.Join(plan.BackupDir, core.BrowserChrome, "Profile 2")
	if err := os.MkdirAll(emptyProfile, 0o755); err != nil {
		t.Fatalf("빈 백업 프로필 생성 실패: %v", err)
	}
	targetP2BM := filepath.Join(plan.Specs[0].UserDataDir, "Profile 2", core.BookmarksFileName)
	if err := baseshell.WriteAtomic(targetP2BM, []byte(`{"keep":true}`)); err != nil {
		t.Fatalf("기존 Profile 2 북마크 생성 실패: %v", err)
	}
	resEmpty, err := Restore(plan, now)
	if err != nil {
		t.Fatalf("빈 프로필 포함 복원 오류: %v", err)
	}
	gotKeep, readErr := os.ReadFile(targetP2BM)
	if readErr != nil || string(gotKeep) != `{"keep":true}` || resEmpty.Failed != 0 {
		t.Fatalf("빈 백업 프로필 때문에 기존 북마크 훼손: data=%q err=%v res=%+v", gotKeep, readErr, resEmpty)
	}
}
