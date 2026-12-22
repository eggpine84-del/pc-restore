package shell

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	cmdWaitDelay        = 5 * time.Second
	defaultTickInterval = 200 * time.Millisecond
)

var (
	// ErrEmptyCommandName은 실행 파일 이름이 비어 있을 때 반환된다.
	ErrEmptyCommandName = errors.New("실행할 명령 이름이 비어 있습니다")
	// ErrInvalidCommandTimeout은 타임아웃이 0 이하일 때 반환된다.
	ErrInvalidCommandTimeout = errors.New("외부 명령 타임아웃은 0보다 커야 합니다")
)

// CommandRequest는 외부 Windows CLI 실행 요청 DTO이다.
type CommandRequest struct {
	Name         string
	Args         []string
	WorkDir      string
	Timeout      time.Duration
	OnTick       func(elapsed time.Duration)
	TickInterval time.Duration
}

// CommandResult는 외부 Windows CLI 실행 결과 DTO이다.
type CommandResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

func startCommandTicker(onTick func(time.Duration), interval time.Duration) func() {
	if onTick == nil {
		return func() {}
	}
	if interval <= 0 {
		interval = defaultTickInterval
	}
	start := time.Now()
	done := make(chan struct{})
	exited := make(chan struct{})
	ticker := time.NewTicker(interval)
	go func() {
		defer close(exited)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				onTick(time.Since(start))
			}
		}
	}()
	return func() {
		close(done)
		<-exited
	}
}

// RunCommand는 반드시 타임아웃 컨텍스트와 함께 외부 CLI를 실행해 결과를 반환한다.
func RunCommand(ctx context.Context, req CommandRequest) (CommandResult, error) {
	if strings.TrimSpace(req.Name) == "" {
		return CommandResult{}, ErrEmptyCommandName
	}
	if req.Timeout <= 0 {
		return CommandResult{}, ErrInvalidCommandTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, req.Name, req.Args...)
	cmd.WaitDelay = cmdWaitDelay
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	stopTick := startCommandTicker(req.OnTick, req.TickInterval)
	err := cmd.Run()
	stopTick()
	if err == nil {
		return CommandResult{ExitCode: 0, Stdout: stdout.String(), Stderr: stderr.String()}, nil
	}
	if ctxErr := runCtx.Err(); ctxErr != nil {
		return CommandResult{}, fmt.Errorf("외부 명령 타임아웃/취소(%s): %w", req.Name, ctxErr)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return CommandResult{
			ExitCode: exitErr.ExitCode(),
			Stdout:   stdout.String(),
			Stderr:   stderr.String(),
		}, nil
	}
	return CommandResult{}, fmt.Errorf("외부 명령 실행 실패(%s): %w", req.Name, err)
}
