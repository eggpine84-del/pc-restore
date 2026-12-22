package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
)

func TestItemNameByID(t *testing.T) {
	if got := basecore.ItemNameByID(1); got != "개인 파일" {
		t.Fatalf("ItemNameByID(1) = %q, want %q", got, "개인 파일")
	}
	if got := basecore.ItemNameByID(99); got != "항목 99" {
		t.Fatalf("ItemNameByID(99) = %q, want %q", got, "항목 99")
	}
}

func TestDefaultExecutePersonalReportsProgress(t *testing.T) {
	root := t.TempDir()
	desktopDir := filepath.Join(root, "Desktop")
	bakRoot := filepath.Join(root, "backup")
	if err := os.MkdirAll(desktopDir, 0o755); err != nil {
		t.Fatalf("Desktop 폴더 생성 실패: %v", err)
	}
	if err := os.WriteFile(filepath.Join(desktopDir, "a.txt"), []byte("12345"), 0o600); err != nil {
		t.Fatalf("a.txt 생성 실패: %v", err)
	}
	if err := os.WriteFile(filepath.Join(desktopDir, "b.txt"), []byte("1234567"), 0o600); err != nil {
		t.Fatalf("b.txt 생성 실패: %v", err)
	}

	var out bytes.Buffer
	renderer := baseshell.NewProgressRendererWithMode(&out, false)
	prog := baseshell.NewItemProgress(renderer, basecore.ProgressScope{
		Index: 1,
		Total: 1,
		Label: basecore.ItemNameByID(1),
	})
	req := ExecItemRequest{
		ItemID:     1,
		Mode:       basecore.ModeBackup,
		BackupRoot: bakRoot,
		Folders:    basecore.KnownFolderPaths{Desktop: desktopDir},
		Now:        time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC),
		Progress:   prog,
	}

	res, err := DefaultExecuteItemWithWriter(context.Background(), req, &out)
	if err != nil || res.Copied != 2 || res.Failed != 0 {
		t.Fatalf("개인 파일 백업 결과 불일치: res=%+v err=%v", res, err)
	}
	wantSubstr := "[1/1] 개인 파일 [####################] 100% (2/2) 12 B/12 B"
	if !strings.Contains(out.String(), wantSubstr) {
		t.Fatalf("백업 진행률 라인 누락:\nwant substr: %q\ngot out    : %q", wantSubstr, out.String())
	}

	out.Reset()
	restoreReq := req
	restoreReq.Mode = basecore.ModeRestore
	restoreReq.Progress = baseshell.NewItemProgress(renderer, basecore.ProgressScope{
		Index: 1,
		Total: 1,
		Label: basecore.ItemNameByID(1),
	})
	rstRes, rstErr := DefaultExecuteItemWithWriter(context.Background(), restoreReq, &out)
	if rstErr != nil || rstRes.Skipped != 2 || rstRes.Failed != 0 {
		t.Fatalf("개인 파일 복원 결과 불일치: res=%+v err=%v", rstRes, rstErr)
	}
	if !strings.Contains(out.String(), wantSubstr) {
		t.Fatalf("복원 진행률 라인 누락:\nwant substr: %q\ngot out    : %q", wantSubstr, out.String())
	}
}
