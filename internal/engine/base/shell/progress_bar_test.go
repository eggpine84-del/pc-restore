package shell

import (
	"bytes"
	"strings"
	"testing"

	"pc_restore/internal/engine/base/core"
)

func TestProgressRendererInteractivePadding(t *testing.T) {
	var buf bytes.Buffer
	renderer := NewProgressRendererWithMode(&buf, true)

	longSnap := core.ProgressSnapshot{
		Scope:       core.ProgressScope{Index: 1, Total: 2, Label: "A"},
		Determinate: true,
		DoneFiles:   1,
		TotalFiles:  2,
		DoneBytes:   512,
		TotalBytes:  1024,
		Detail:      "long_file_name.txt",
	}
	shortSnap := core.ProgressSnapshot{
		Scope:       core.ProgressScope{Index: 1, Total: 2, Label: "A"},
		Determinate: true,
		DoneFiles:   2,
		TotalFiles:  2,
		DoneBytes:   1024,
		TotalBytes:  1024,
		Detail:      "ok",
	}

	renderer.Render(longSnap)
	renderer.Render(shortSnap)
	renderer.Finish()

	wantLong := "[1/2] A [##########----------]  50% (1/2) 512 B/1.0 KB long_file_name.txt"
	wantShort := "[1/2] A [####################] 100% (2/2) 1.0 KB/1.0 KB ok"
	wantPad := strings.Repeat(" ", len(wantLong)-len(wantShort))
	want := "\r" + wantLong + "\r" + wantShort + wantPad + "\n"
	if buf.String() != want {
		t.Fatalf("대화형 출력 불일치:\ngot : %q\nwant: %q", buf.String(), want)
	}
}

func TestProgressRendererNonInteractiveDedup(t *testing.T) {
	var buf bytes.Buffer
	renderer := NewProgressRendererWithMode(&buf, false)

	snap1 := core.ProgressSnapshot{
		Scope:       core.ProgressScope{Index: 1, Total: 1, Label: "NPKI"},
		Determinate: true,
		DoneFiles:   1,
		TotalFiles:  2,
		DoneBytes:   100,
		TotalBytes:  200,
		Detail:      "a.der",
	}
	snap2 := core.ProgressSnapshot{
		Scope:       core.ProgressScope{Index: 1, Total: 1, Label: "NPKI"},
		Determinate: true,
		DoneFiles:   2,
		TotalFiles:  2,
		DoneBytes:   200,
		TotalBytes:  200,
		Detail:      "b.der",
	}

	renderer.Render(snap1)
	renderer.Render(snap1)
	renderer.Render(snap2)
	renderer.Finish()

	want := "[1/1] NPKI [##########----------]  50% (1/2) 100 B/200 B a.der\n" +
		"[1/1] NPKI [####################] 100% (2/2) 200 B/200 B b.der\n"
	if buf.String() != want {
		t.Fatalf("비대화형 출력 불일치:\ngot : %q\nwant: %q", buf.String(), want)
	}
}

func TestProgressRendererInteractiveHangulPadding(t *testing.T) {
	var buf bytes.Buffer
	renderer := NewProgressRendererWithMode(&buf, true)

	longHangul := core.ProgressSnapshot{
		Scope:       core.ProgressScope{Index: 1, Total: 2, Label: "개인 파일"},
		Determinate: true,
		DoneFiles:   1,
		TotalFiles:  2,
		DoneBytes:   512,
		TotalBytes:  1024,
		Detail:      "한글파일명가나다라마바사.txt",
	}
	shortASCII := core.ProgressSnapshot{
		Scope:       core.ProgressScope{Index: 1, Total: 2, Label: "개인 파일"},
		Determinate: true,
		DoneFiles:   2,
		TotalFiles:  2,
		DoneBytes:   1024,
		TotalBytes:  1024,
		Detail:      "a.txt",
	}

	renderer.Render(longHangul)
	renderer.Render(shortASCII)
	renderer.Finish()

	wantLong := core.FormatProgressLine(longHangul, 0)
	wantShort := core.FormatProgressLine(shortASCII, 1)
	wantPad := strings.Repeat(" ", core.DisplayWidth(wantLong)-core.DisplayWidth(wantShort))
	want := "\r" + wantLong + "\r" + wantShort + wantPad + "\n"
	if buf.String() != want {
		t.Fatalf("한글 전각 패딩 불일치:\ngot : %q\nwant: %q", buf.String(), want)
	}
}
