package shell

import (
	"bytes"
	"testing"
	"time"

	"pc_restore/internal/engine/base/core"
)

func TestItemProgressDeterminate(t *testing.T) {
	var buf bytes.Buffer
	renderer := NewProgressRendererWithMode(&buf, false)
	prog := NewItemProgress(renderer, core.ProgressScope{Index: 1, Total: 2, Label: "개인 파일"})

	prog.SetTotals(core.DirStats{FileCount: 2, TotalBytes: 200})
	prog.AdvanceFile("a.txt", 100)
	prog.AdvanceFile("b.txt", 100)
	prog.Finish()

	want := "[1/2] 개인 파일 [--------------------]   0% (0/2) 0 B/200 B\n" +
		"[1/2] 개인 파일 [##########----------]  50% (1/2) 100 B/200 B a.txt\n" +
		"[1/2] 개인 파일 [####################] 100% (2/2) 200 B/200 B b.txt\n"
	if buf.String() != want {
		t.Fatalf("ItemProgress 정량 출력 불일치:\ngot : %q\nwant: %q", buf.String(), want)
	}
}

func TestItemProgressIndeterminateTick(t *testing.T) {
	var buf bytes.Buffer
	renderer := NewProgressRendererWithMode(&buf, false)
	prog := NewItemProgress(renderer, core.ProgressScope{Index: 1, Total: 1, Label: "드라이버"})

	tickFn := prog.TickFunc("PrintBrm (1/2)")
	tickFn(65 * time.Second)
	prog.Finish()

	want := "[1/1] 드라이버 [-] PrintBrm (1/2) (00:00)\n" +
		"[1/1] 드라이버 [\\] PrintBrm (1/2) (01:05)\n"
	if buf.String() != want {
		t.Fatalf("ItemProgress 비정량 출력 불일치:\ngot : %q\nwant: %q", buf.String(), want)
	}
}

func TestItemProgressNilSafe(t *testing.T) {
	var prog *ItemProgress
	var buf bytes.Buffer
	zeroRenderer := NewProgressRendererWithMode(&buf, false)
	if prog.FileCallback() != nil {
		t.Fatalf("nil ItemProgress의 FileCallback은 nil이어야 함")
	}
	if prog.TickFunc("step") != nil {
		t.Fatalf("nil ItemProgress의 TickFunc은 nil이어야 함")
	}
	prog.SetTotals(core.DirStats{FileCount: 1, TotalBytes: 10})
	prog.AdvanceFile("a.txt", 10)
	prog.UpdateStep("step", time.Second)
	prog.Finish()
	if got := NewItemProgress(nil, core.ProgressScope{}); got != nil {
		t.Fatalf("nil 렌더러의 NewItemProgress = %+v, want nil", got)
	}
	zeroRenderer.Finish()
	if got := buf.String(); got != "" {
		t.Fatalf("출력 없어야 함: got=%q", got)
	}
}
