package core

import (
	"fmt"
	"strings"
	"time"
)

const (
	// DefaultBarWidth는 ASCII 게이지 바의 기본 폭(칸 수)이다.
	DefaultBarWidth = 20
	percentMin      = 0
	percentMax      = 100
	zeroVal         = 0
	byteUnitKB      = 1024
	byteUnitMB      = 1024 * 1024
	byteUnitGB      = 1024 * 1024 * 1024
	secondsPerMin   = 60
	maxDetailRunes  = 32
	ellipsisLen     = 3
	ellipsisText    = "..."
	barOpenChar      = "["
	barCloseChar     = "]"
	barFillChar      = "#"
	barEmptyChar     = "-"
	spinnerChars     = `-\|/`
	narrowRuneWidth  = 1
	wideRuneWidth    = 2
	hangulJamoLo     = 0x1100
	hangulJamoHi     = 0x115F
	cjkBaseLo        = 0x2E80
	cjkBaseHi        = 0xA4CF
	hangulSyllableLo = 0xAC00
	hangulSyllableHi = 0xD7A3
	cjkCompatLo      = 0xF900
	cjkCompatHi      = 0xFAFF
	fullwidthLo      = 0xFF01
	fullwidthHi      = 0xFF60
)

func inRuneRange(r, lo, hi rune) bool {
	return r >= lo && r <= hi
}

func isWideRune(r rune) bool {
	if inRuneRange(r, hangulSyllableLo, hangulSyllableHi) || inRuneRange(r, hangulJamoLo, hangulJamoHi) {
		return true
	}
	return inRuneRange(r, cjkBaseLo, cjkBaseHi) || inRuneRange(r, cjkCompatLo, cjkCompatHi) || inRuneRange(r, fullwidthLo, fullwidthHi)
}

// DisplayWidth는 터미널 고정폭 폰트 기준 문자열 표시 컬럼 폭(한글·CJK 전각=2, 영문/숫자=1)을 계산한다.
func DisplayWidth(s string) int {
	width := zeroVal
	for _, r := range s {
		if isWideRune(r) {
			width += wideRuneWidth
			continue
		}
		width += narrowRuneWidth
	}
	return width
}

// DirStats는 디렉터리 사전 스캔으로 집계된 파일 수와 총 바이트 합계이다.
type DirStats struct {
	FileCount  int
	TotalBytes int64
}

// ProgressScope는 전체 선택 작업 내 현재 항목의 위치와 표시 이름이다.
type ProgressScope struct {
	Index int
	Total int
	Label string
}

// ProgressSnapshot은 단일 시점의 진행률 렌더링에 필요한 순수 상태 스냅샷이다.
type ProgressSnapshot struct {
	Scope       ProgressScope
	Determinate bool
	DoneFiles   int
	TotalFiles  int
	DoneBytes   int64
	TotalBytes  int64
	Detail      string
	Elapsed     time.Duration
}

func clampPercent(pct int) int {
	if pct < percentMin {
		return percentMin
	}
	if pct > percentMax {
		return percentMax
	}
	return pct
}

// CalcPercent는 바이트(우선) 또는 파일 수 기준으로 0~100 정수 퍼센트를 계산한다.
func CalcPercent(doneFiles, totalFiles int, doneBytes, totalBytes int64) int {
	if totalBytes > zeroVal {
		return clampPercent(int((doneBytes * percentMax) / totalBytes))
	}
	if totalFiles > zeroVal {
		return clampPercent((doneFiles * percentMax) / totalFiles)
	}
	return percentMin
}

// RenderBar는 퍼센트와 폭으로 순수 ASCII 게이지 바 문자열을 생성한다.
func RenderBar(percent, width int) string {
	if width <= zeroVal {
		width = DefaultBarWidth
	}
	pct := clampPercent(percent)
	filled := (pct * width) / percentMax
	empty := width - filled
	return barOpenChar + strings.Repeat(barFillChar, filled) + strings.Repeat(barEmptyChar, empty) + barCloseChar
}

// FormatBytes는 바이트 수치를 B/KB/MB/GB 단위 문자열로 변환한다.
func FormatBytes(bytes int64) string {
	if bytes <= zeroVal {
		return "0 B"
	}
	if bytes >= byteUnitGB {
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(byteUnitGB))
	}
	if bytes >= byteUnitMB {
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(byteUnitMB))
	}
	if bytes >= byteUnitKB {
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(byteUnitKB))
	}
	return fmt.Sprintf("%d B", bytes)
}

// FormatElapsed는 경과 시간을 MM:SS 형식 문자열로 변환한다.
func FormatElapsed(d time.Duration) string {
	if d <= zeroVal {
		return "00:00"
	}
	totalSec := int64(d / time.Second)
	mins := totalSec / secondsPerMin
	secs := totalSec % secondsPerMin
	return fmt.Sprintf("%02d:%02d", mins, secs)
}

// SpinnerFrame은 틱 인덱스에 대응하는 순수 ASCII 회전 스피너 문자를 반환한다.
func SpinnerFrame(tick int) string {
	n := len(spinnerChars)
	idx := tick % n
	if idx < zeroVal {
		idx += n
	}
	return spinnerChars[idx : idx+1]
}

// SanitizeDetail은 제어문자를 공백으로 치환하고 지정된 룬 길이를 초과하면 말줄임 처리한다.
func SanitizeDetail(raw string, maxRunes int) string {
	cleaned := strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(raw)
	cleaned = strings.TrimSpace(cleaned)
	runes := []rune(cleaned)
	if maxRunes <= zeroVal || len(runes) <= maxRunes {
		return cleaned
	}
	if maxRunes <= ellipsisLen {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-ellipsisLen]) + ellipsisText
}

func formatScopePrefix(scope ProgressScope) string {
	label := SanitizeDetail(scope.Label, maxDetailRunes)
	if scope.Total > zeroVal && label != "" {
		return fmt.Sprintf("[%d/%d] %s", scope.Index, scope.Total, label)
	}
	if scope.Total > zeroVal {
		return fmt.Sprintf("[%d/%d]", scope.Index, scope.Total)
	}
	return label
}

func joinNonEmpty(prefix, body string) string {
	if prefix == "" {
		return body
	}
	return prefix + " " + body
}

func formatDeterminateLine(prefix string, snap ProgressSnapshot) string {
	pct := CalcPercent(snap.DoneFiles, snap.TotalFiles, snap.DoneBytes, snap.TotalBytes)
	bar := RenderBar(pct, DefaultBarWidth)
	sizeText := FormatBytes(snap.DoneBytes) + "/" + FormatBytes(snap.TotalBytes)
	body := fmt.Sprintf("%s %3d%% (%d/%d) %s", bar, pct, snap.DoneFiles, snap.TotalFiles, sizeText)
	if detail := SanitizeDetail(snap.Detail, maxDetailRunes); detail != "" {
		body += " " + detail
	}
	return joinNonEmpty(prefix, body)
}

func formatIndeterminateLine(prefix string, snap ProgressSnapshot, tick int) string {
	frame := SpinnerFrame(tick)
	elapsed := FormatElapsed(snap.Elapsed)
	detail := SanitizeDetail(snap.Detail, maxDetailRunes)
	body := fmt.Sprintf("[%s] (%s)", frame, elapsed)
	if detail != "" {
		body = fmt.Sprintf("[%s] %s (%s)", frame, detail, elapsed)
	}
	return joinNonEmpty(prefix, body)
}

// FormatProgressLine은 스냅샷과 틱으로 단일 라인 진행률 문자열을 조립한다.
func FormatProgressLine(snap ProgressSnapshot, tick int) string {
	prefix := formatScopePrefix(snap.Scope)
	if snap.Determinate {
		return formatDeterminateLine(prefix, snap)
	}
	return formatIndeterminateLine(prefix, snap, tick)
}
