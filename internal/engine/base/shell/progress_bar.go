package shell

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"pc_restore/internal/engine/base/core"
)

// ProgressRenderer는 TTY 여부에 따라 \r 덮어쓰기 또는 안전 줄바꿈으로 진행률을 출력한다.
type ProgressRenderer struct {
	mu          sync.Mutex
	out         io.Writer
	interactive bool
	lastWidth   int
	tick        int
	lastLine    string
}

// IsInteractiveWriter는 출력 대상이 대화형 터미널(CharDevice)인지 판별한다.
func IsInteractiveWriter(out io.Writer) bool {
	file, ok := out.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// NewProgressRenderer는 출력 대상의 TTY 여부를 자동 감지해 렌더러를 생성한다.
func NewProgressRenderer(out io.Writer) *ProgressRenderer {
	return NewProgressRendererWithMode(out, IsInteractiveWriter(out))
}

// NewProgressRendererWithMode는 대화형 모드를 명시 지정해 렌더러를 생성한다.
func NewProgressRendererWithMode(out io.Writer, interactive bool) *ProgressRenderer {
	return &ProgressRenderer{
		out:         out,
		interactive: interactive,
	}
}

// Render는 진행률 스냅샷을 단일 라인으로 동시성 안전하게 출력한다.
func (r *ProgressRenderer) Render(snap core.ProgressSnapshot) {
	if r == nil || r.out == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	line := core.FormatProgressLine(snap, r.tick)
	r.tick++
	if !r.interactive {
		if line == r.lastLine {
			return
		}
		r.lastLine = line
		fmt.Fprintln(r.out, line)
		return
	}
	width := core.DisplayWidth(line)
	pad := ""
	if r.lastWidth > width {
		pad = strings.Repeat(" ", r.lastWidth-width)
	}
	r.lastWidth = width
	fmt.Fprintf(r.out, "\r%s%s", line, pad)
}

// Finish는 대화형 모드에서 현재 진행률 줄을 개행으로 마무리하고 폭 상태를 초기화한다.
func (r *ProgressRenderer) Finish() {
	if r == nil || r.out == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.interactive && r.lastWidth > 0 {
		fmt.Fprint(r.out, "\n")
	}
	r.lastWidth = 0
	r.lastLine = ""
}

// ItemProgress는 단일 백업·복원 항목의 정량/비정량 진행 상태를 안전하게 추적해 렌더러에 전달한다.
type ItemProgress struct {
	mu         sync.Mutex
	renderer   *ProgressRenderer
	scope      core.ProgressScope
	totalFiles int
	totalBytes int64
	doneFiles  int
	doneBytes  int64
}

// NewItemProgress는 항목 단위 진행률 추적기를 생성한다.
func NewItemProgress(renderer *ProgressRenderer, scope core.ProgressScope) *ItemProgress {
	if renderer == nil {
		return nil
	}
	return &ItemProgress{
		renderer: renderer,
		scope:    scope,
	}
}

// SetTotals는 사전 집계된 총 파일 수와 총 바이트를 설정하고 0% 초기 줄을 출력한다.
func (p *ItemProgress) SetTotals(stats core.DirStats) {
	if p == nil || p.renderer == nil {
		return
	}
	p.mu.Lock()
	p.totalFiles = stats.FileCount
	p.totalBytes = stats.TotalBytes
	p.doneFiles = 0
	p.doneBytes = 0
	snap := core.ProgressSnapshot{
		Scope:       p.scope,
		Determinate: true,
		DoneFiles:   0,
		TotalFiles:  p.totalFiles,
		DoneBytes:   0,
		TotalBytes:  p.totalBytes,
	}
	p.mu.Unlock()
	p.renderer.Render(snap)
}

// AdvanceFile은 파일 1건 처리 완료를 누적하고 정량 진행률 게이지를 갱신한다.
func (p *ItemProgress) AdvanceFile(relPath string, sizeBytes int64) {
	if p == nil || p.renderer == nil {
		return
	}
	p.mu.Lock()
	p.doneFiles++
	p.doneBytes += sizeBytes
	snap := core.ProgressSnapshot{
		Scope:       p.scope,
		Determinate: true,
		DoneFiles:   p.doneFiles,
		TotalFiles:  p.totalFiles,
		DoneBytes:   p.doneBytes,
		TotalBytes:  p.totalBytes,
		Detail:      relPath,
	}
	p.mu.Unlock()
	p.renderer.Render(snap)
}

// FileCallback은 DirSyncRequest.OnProgress에 그대로 주입 가능한 콜백을 반환한다.
func (p *ItemProgress) FileCallback() func(string, int64) {
	if p == nil {
		return nil
	}
	return p.AdvanceFile
}

// UpdateStep은 외부 CLI 등 비정량 작업의 현재 단계와 경과 시간을 출력한다.
func (p *ItemProgress) UpdateStep(detail string, elapsed time.Duration) {
	if p == nil || p.renderer == nil {
		return
	}
	p.mu.Lock()
	scope := p.scope
	p.mu.Unlock()
	p.renderer.Render(core.ProgressSnapshot{
		Scope:       scope,
		Determinate: false,
		Detail:      detail,
		Elapsed:     elapsed,
	})
}

// TickFunc은 즉시 00:00 초기 단계를 출력하고 CommandRequest.OnTick에 주입할 콜백을 반환한다.
func (p *ItemProgress) TickFunc(detail string) func(time.Duration) {
	if p == nil {
		return nil
	}
	p.UpdateStep(detail, 0)
	return func(elapsed time.Duration) {
		p.UpdateStep(detail, elapsed)
	}
}

// Finish는 현재 항목의 진행률 줄을 마무리한다.
func (p *ItemProgress) Finish() {
	if p == nil || p.renderer == nil {
		return
	}
	p.renderer.Finish()
}
