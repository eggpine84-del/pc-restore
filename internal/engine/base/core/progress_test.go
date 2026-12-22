package core

import (
	"testing"
	"time"
)

func TestCalcPercent(t *testing.T) {
	cases := []struct {
		name       string
		doneFiles  int
		totalFiles int
		doneBytes  int64
		totalBytes int64
		want       int
	}{
		{name: "바이트 기준 절반", doneFiles: 1, totalFiles: 4, doneBytes: 500, totalBytes: 1000, want: 50},
		{name: "파일 수 기준 절반", doneFiles: 2, totalFiles: 4, doneBytes: 0, totalBytes: 0, want: 50},
		{name: "분모 모두 0", doneFiles: 0, totalFiles: 0, doneBytes: 0, totalBytes: 0, want: 0},
		{name: "초과 상한 클램프", doneFiles: 5, totalFiles: 4, doneBytes: 1500, totalBytes: 1000, want: 100},
		{name: "음수 하한 클램프", doneFiles: -1, totalFiles: 4, doneBytes: -10, totalBytes: 1000, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CalcPercent(tc.doneFiles, tc.totalFiles, tc.doneBytes, tc.totalBytes)
			if got != tc.want {
				t.Fatalf("CalcPercent() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRenderBar(t *testing.T) {
	cases := []struct {
		name    string
		percent int
		width   int
		want    string
	}{
		{name: "0퍼센트", percent: 0, width: 10, want: "[----------]"},
		{name: "50퍼센트", percent: 50, width: 10, want: "[#####-----]"},
		{name: "100퍼센트", percent: 100, width: 10, want: "[##########]"},
		{name: "음수 폭 기본값 20 적용", percent: 50, width: 0, want: "[##########----------]"},
		{name: "범위 초과 클램프", percent: 140, width: 10, want: "[##########]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RenderBar(tc.percent, tc.width)
			if got != tc.want {
				t.Fatalf("RenderBar(%d, %d) = %q, want %q", tc.percent, tc.width, got, tc.want)
			}
		})
	}
}

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{bytes: -5, want: "0 B"},
		{bytes: 512, want: "512 B"},
		{bytes: 1536, want: "1.5 KB"},
		{bytes: 2 * 1024 * 1024, want: "2.0 MB"},
		{bytes: 1536 * 1024 * 1024, want: "1.5 GB"},
	}
	for _, tc := range cases {
		got := FormatBytes(tc.bytes)
		if got != tc.want {
			t.Fatalf("FormatBytes(%d) = %q, want %q", tc.bytes, got, tc.want)
		}
	}
}

func TestFormatElapsed(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{d: -2 * time.Second, want: "00:00"},
		{d: 0, want: "00:00"},
		{d: 65 * time.Second, want: "01:05"},
		{d: 3723 * time.Second, want: "62:03"},
	}
	for _, tc := range cases {
		got := FormatElapsed(tc.d)
		if got != tc.want {
			t.Fatalf("FormatElapsed(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestSpinnerFrame(t *testing.T) {
	cases := []struct {
		tick int
		want string
	}{
		{tick: 0, want: "-"},
		{tick: 1, want: `\`},
		{tick: 2, want: "|"},
		{tick: 3, want: "/"},
		{tick: 4, want: "-"},
		{tick: -1, want: "/"},
	}
	for _, tc := range cases {
		got := SpinnerFrame(tc.tick)
		if got != tc.want {
			t.Fatalf("SpinnerFrame(%d) = %q, want %q", tc.tick, got, tc.want)
		}
	}
}

func TestSanitizeDetail(t *testing.T) {
	got := SanitizeDetail("  alpha\r\nbeta\tgamma  ", 32)
	want := "alpha  beta gamma"
	if got != want {
		t.Fatalf("SanitizeDetail 제어문자 = %q, want %q", got, want)
	}
	gotTrunc := SanitizeDetail("abcdefghij", 8)
	wantTrunc := "abcde..."
	if gotTrunc != wantTrunc {
		t.Fatalf("SanitizeDetail 절단 = %q, want %q", gotTrunc, wantTrunc)
	}
}

func TestFormatProgressLine(t *testing.T) {
	detSnap := ProgressSnapshot{
		Scope:       ProgressScope{Index: 1, Total: 3, Label: "개인 파일"},
		Determinate: true,
		DoneFiles:   2,
		TotalFiles:  4,
		DoneBytes:   1536,
		TotalBytes:  3072,
		Detail:      "docs/report.txt",
	}
	gotDet := FormatProgressLine(detSnap, 0)
	wantDet := "[1/3] 개인 파일 [##########----------]  50% (2/4) 1.5 KB/3.0 KB docs/report.txt"
	if gotDet != wantDet {
		t.Fatalf("정량 라인 불일치:\ngot : %q\nwant: %q", gotDet, wantDet)
	}

	indSnap := ProgressSnapshot{
		Scope:       ProgressScope{Index: 2, Total: 3, Label: "드라이버"},
		Determinate: false,
		Detail:      "PrintBrm (1/2)",
		Elapsed:     65 * time.Second,
	}
	gotInd := FormatProgressLine(indSnap, 1)
	wantInd := `[2/3] 드라이버 [\] PrintBrm (1/2) (01:05)`
	if gotInd != wantInd {
		t.Fatalf("비정량 라인 불일치:\ngot : %q\nwant: %q", gotInd, wantInd)
	}
}

func TestDisplayWidth(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{text: "abc", want: 3},
		{text: "개인 파일", want: 9},
		{text: "한글.txt", want: 8},
		{text: "", want: 0},
	}
	for _, tc := range cases {
		if got := DisplayWidth(tc.text); got != tc.want {
			t.Fatalf("DisplayWidth(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}
