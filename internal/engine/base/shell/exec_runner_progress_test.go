package shell

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunCommandOnTickStopsAfterReturn(t *testing.T) {
	var ticks atomic.Int64
	res, err := RunCommand(context.Background(), CommandRequest{
		Name:         "powershell",
		Args:         []string{"-NoProfile", "-Command", "Start-Sleep -Milliseconds 150"},
		Timeout:      5 * time.Second,
		TickInterval: 20 * time.Millisecond,
		OnTick: func(_ time.Duration) {
			ticks.Add(1)
		},
	})
	if err != nil {
		t.Fatalf("RunCommand 실패: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, want 0", res.ExitCode)
	}
	countAtReturn := ticks.Load()
	if countAtReturn < 1 {
		t.Fatalf("OnTick 호출 횟수 = %d, want >= 1", countAtReturn)
	}
	time.Sleep(80 * time.Millisecond)
	countAfterWait := ticks.Load()
	if countAfterWait != countAtReturn {
		t.Fatalf("반환 후 지연 틱 발생: 반환시=%d, 대기후=%d", countAtReturn, countAfterWait)
	}
}
