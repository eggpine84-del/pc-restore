package shell

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRunCommand(t *testing.T) {
	req := CommandRequest{
		Name:    "cmd.exe",
		Args:    []string{"/C", "echo ok-restore"},
		Timeout: 5 * time.Second,
	}
	res, err := RunCommand(context.Background(), req)
	if err != nil {
		t.Fatalf("RunCommand 실패: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("종료 코드 불일치: got=%d want=0 stderr=%q", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "ok-restore") {
		t.Fatalf("출력 불일치: got=%q", res.Stdout)
	}
}

func TestRunCommandTimeoutValidation(t *testing.T) {
	req := CommandRequest{
		Name:    "cmd.exe",
		Args:    []string{"/C", "echo nope"},
		Timeout: 0,
	}
	_, err := RunCommand(context.Background(), req)
	if !errors.Is(err, ErrInvalidCommandTimeout) {
		t.Fatalf("타임아웃 0 이하 에러 불일치: got=%v want=%v", err, ErrInvalidCommandTimeout)
	}
}

func TestRunCommandDeadlineExceeded(t *testing.T) {
	req := CommandRequest{
		Name:    "cmd.exe",
		Args:    []string{"/C", "ping -n 5 127.0.0.1 >nul"},
		Timeout: 100 * time.Millisecond,
	}
	_, err := RunCommand(context.Background(), req)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("타임아웃 에러 불일치: got=%v want=%v", err, context.DeadlineExceeded)
	}
}
