package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	basecore "pc_restore/internal/engine/base/core"
	baseshell "pc_restore/internal/engine/base/shell"
)

const (
	backupFolderPrefix = "backup_"
	bytesPerGB         = 1024 * 1024 * 1024
)

var (
	// ErrInvalidMode는 모드 선택이 1 또는 2가 아닐 때 반환된다.
	ErrInvalidMode = errors.New("올바른 모드를 선택해 주십시오 (1: 백업, 2: 복원)")
	// ErrInvalidTargetPath는 드라이브/폴더 선택이 유효하지 않을 때 반환된다.
	ErrInvalidTargetPath = errors.New("올바른 대상 드라이브 또는 폴더 경로를 입력해 주십시오")
	// ErrInsufficientSpace는 대상 드라이브 여유 공간이 부족할 때 반환된다.
	ErrInsufficientSpace = errors.New("대상 드라이브의 가용 용량이 부족합니다")
	// ErrCancelled은 사용자가 경고 확인 단계에서 작업을 취소했을 때 반환된다.
	ErrCancelled = errors.New("사용자가 작업을 취소했습니다")
	// ErrNoAvailableDrive는 연결된 저장 드라이브가 없을 때 반환된다.
	ErrNoAvailableDrive = errors.New("사용 가능한 드라이브를 찾을 수 없습니다")
)

// ExecItemRequest는 단일 항목(1~7번) 실행 요청 DTO이다.
type ExecItemRequest struct {
	ItemID     int
	Mode       string
	BackupRoot string
	Folders    basecore.KnownFolderPaths
	Now        time.Time
	Progress   *baseshell.ItemProgress
}

// AppDeps는 대화형 CLI 조율 계층에 주입되는 외부 의존성 묶음이다.
type AppDeps struct {
	In             io.Reader
	Out            io.Writer
	Now            func() time.Time
	IsAdmin        func() (bool, error)
	ListDrives     func() ([]basecore.DriveInfo, error)
	ResolveFolders func() (basecore.KnownFolderPaths, error)
	HostName       func() (string, error)
	EstimateBytes  func(folders basecore.KnownFolderPaths, itemIDs []int, backupRoot string) (int64, error)
	ExecuteItem    func(ctx context.Context, req ExecItemRequest) (basecore.ItemResult, error)
}

// DefaultDeps는 실제 Windows 환경과 7개 모듈을 연결한 기본 의존성 세트를 반환한다.
func DefaultDeps(in io.Reader, out io.Writer) AppDeps {
	return AppDeps{
		In:             in,
		Out:            out,
		Now:            time.Now,
		IsAdmin:        baseshell.IsAdministrator,
		ListDrives:     baseshell.ListDrives,
		ResolveFolders: baseshell.ResolveKnownFolders,
		HostName:       os.Hostname,
		EstimateBytes: DefaultEstimateBytes,
		ExecuteItem: func(ctx context.Context, req ExecItemRequest) (basecore.ItemResult, error) {
			return DefaultExecuteItemWithWriter(ctx, req, out)
		},
	}
}

func readLine(reader *bufio.Reader, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func selectMode(reader *bufio.Reader, out io.Writer) (string, error) {
	fmt.Fprintln(out, "[1] 포맷 전 백업")
	fmt.Fprintln(out, "[2] 포맷 후 복원")
	raw, err := readLine(reader, out, "실행 모드를 선택하십시오 (1/2): ")
	if err != nil {
		return "", err
	}
	switch raw {
	case "1":
		return basecore.ModeBackup, nil
	case "2":
		return basecore.ModeRestore, nil
	default:
		return "", ErrInvalidMode
	}
}

func selectBackupDrive(reader *bufio.Reader, deps AppDeps) (basecore.DriveInfo, error) {
	drives, err := deps.ListDrives()
	if err != nil {
		return basecore.DriveInfo{}, err
	}
	if len(drives) == 0 {
		return basecore.DriveInfo{}, ErrNoAvailableDrive
	}
	fmt.Fprintln(deps.Out, "=== 백업 저장 드라이브 목록 ===")
	for i, d := range drives {
		tag := ""
		if d.IsSystem {
			tag = " [주의: 시스템 드라이브]"
		}
		freeGB := float64(d.FreeBytes) / float64(bytesPerGB)
		fmt.Fprintf(deps.Out, "[%d] %s (%s) 여유 %.1f GB%s\n", i+1, d.Letter, d.RootPath, freeGB, tag)
	}
	raw, err := readLine(reader, deps.Out, "드라이브 번호를 선택하십시오: ")
	if err != nil {
		return basecore.DriveInfo{}, err
	}
	idx, err := strconv.Atoi(raw)
	if err != nil || idx < 1 || idx > len(drives) {
		return basecore.DriveInfo{}, ErrInvalidTargetPath
	}
	return drives[idx-1], nil
}

func selectItems(reader *bufio.Reader, out io.Writer) (basecore.SelectionPlan, error) {
	fmt.Fprintln(out, "=== 백업·복원 대상 항목 ===")
	for _, item := range basecore.Catalog() {
		note := ""
		if item.PlaintextWarning {
			note = " [평문 저장 주의]"
		}
		fmt.Fprintf(out, "[%d] %s%s\n", item.ID, item.Name, note)
	}
	raw, err := readLine(reader, out, "항목 번호 입력 (예: 1,3,5 또는 전체 A): ")
	if err != nil {
		return basecore.SelectionPlan{}, err
	}
	return basecore.ParseSelection(raw)
}

func confirmBackupPreflight(reader *bufio.Reader, deps AppDeps, drive basecore.DriveInfo, reqBytes int64) error {
	report, err := basecore.EvaluatePreflight(basecore.PreflightInput{
		TargetDrive:   drive,
		RequiredBytes: reqBytes,
	})
	if err != nil {
		return err
	}
	if !report.CanProceed {
		fmt.Fprintln(deps.Out, report.Message)
		return fmt.Errorf("%w: 부족 %d 바이트", ErrInsufficientSpace, report.ShortfallBytes)
	}
	if !report.WarnSystemDrive {
		return nil
	}
	fmt.Fprintln(deps.Out, report.Message)
	ans, err := readLine(reader, deps.Out, "시스템 드라이브(C:)에 백업하시겠습니까? (Y/N): ")
	if err != nil {
		return err
	}
	if !strings.EqualFold(ans, "Y") {
		return ErrCancelled
	}
	return nil
}

func resolveBackupRoot(reader *bufio.Reader, deps AppDeps, mode string, now time.Time) (string, basecore.DriveInfo, error) {
	if mode == basecore.ModeRestore {
		dir, err := readLine(reader, deps.Out, "복원할 백업 폴더 전체 경로를 입력하십시오: ")
		dir = strings.TrimSpace(strings.Trim(dir, "\"'"))
		if err != nil || dir == "" {
			return "", basecore.DriveInfo{}, ErrInvalidTargetPath
		}
		cleanDir := filepath.Clean(dir)
		info, statErr := os.Stat(cleanDir)
		if statErr != nil || !info.IsDir() {
			return "", basecore.DriveInfo{}, fmt.Errorf("%w: %s", ErrInvalidTargetPath, cleanDir)
		}
		manifest, mErr := baseshell.LoadManifest(cleanDir)
		if mErr != nil || manifest.Version != basecore.ManifestSchemaVersion {
			return "", basecore.DriveInfo{}, fmt.Errorf("%w: manifest.json 확인 실패(%v)", ErrInvalidTargetPath, mErr)
		}
		return cleanDir, basecore.DriveInfo{}, nil
	}
	drive, err := selectBackupDrive(reader, deps)
	if err != nil {
		return "", basecore.DriveInfo{}, err
	}
	bakDir := drive.RootPath
	if !strings.HasSuffix(bakDir, `\`) && !strings.HasSuffix(bakDir, `/`) {
		bakDir += `\`
	}
	return bakDir + backupFolderPrefix + now.UTC().Format(basecore.BackupTimeLayout), drive, nil
}

func runSelectedItems(ctx context.Context, deps AppDeps, mode, bakRoot string, ids []int) ([]basecore.ItemResult, error) {
	folders, err := deps.ResolveFolders()
	if err != nil {
		return nil, err
	}
	renderer := baseshell.NewProgressRenderer(deps.Out)
	results := make([]basecore.ItemResult, 0, len(ids))
	for i, id := range ids {
		progress := baseshell.NewItemProgress(renderer, basecore.ProgressScope{
			Index: i + 1,
			Total: len(ids),
			Label: basecore.ItemNameByID(id),
		})
		res, execErr := deps.ExecuteItem(ctx, ExecItemRequest{
			ItemID:     id,
			Mode:       mode,
			BackupRoot: bakRoot,
			Folders:    folders,
			Now:        deps.Now(),
			Progress:   progress,
		})
		progress.Finish()
		if execErr != nil {
			res = basecore.ItemResult{ItemID: id, Code: fmt.Sprintf("item_%d", id), Failed: 1, FailedPaths: []string{execErr.Error()}, Files: []basecore.FileRecord{}}
		}
		printItemOutcome(deps.Out, id, res)
		results = append(results, res)
	}
	return results, nil
}

func finalizeRun(deps AppDeps, mode, bakRoot string, now time.Time, results []basecore.ItemResult) error {
	host, hErr := deps.HostName()
	if hErr != nil {
		host = "unknown"
	}
	totalFailed := 0
	for _, r := range results {
		totalFailed += r.Failed
	}
	manifest := basecore.NewManifest(now, mode, host, results)
	if mode == basecore.ModeBackup {
		if err := baseshell.SaveManifest(bakRoot, manifest); err != nil {
			return err
		}
		fmt.Fprintf(deps.Out, "백업 완료: %s (실패 %d건)\n", bakRoot, totalFailed)
		return nil
	}
	fmt.Fprintf(deps.Out, "복원 작업이 완료되었습니다 (실패 %d건).\n", totalFailed)
	return nil
}

// Run은 대화형 터미널 백업·복원 전체 흐름을 조율 실행한다.
func Run(ctx context.Context, deps AppDeps) error {
	fmt.Fprintln(deps.Out, "=== PC 포맷 백업·복원 도구 (pc_restore) ===")
	if err := checkAdminNotice(deps); err != nil {
		return err
	}
	reader := bufio.NewReader(deps.In)
	now := deps.Now()
	mode, err := selectMode(reader, deps.Out)
	if err != nil {
		return err
	}
	bakRoot, drive, err := resolveBackupRoot(reader, deps, mode, now)
	if err != nil {
		return err
	}
	plan, err := selectItems(reader, deps.Out)
	if err != nil {
		return err
	}
	if mode == basecore.ModeBackup {
		folders, fErr := deps.ResolveFolders()
		if fErr != nil {
			return fErr
		}
		reqBytes, eErr := deps.EstimateBytes(folders, plan.ItemIDs, bakRoot)
		if eErr != nil {
			return eErr
		}
		if pErr := confirmBackupPreflight(reader, deps, drive, reqBytes); pErr != nil {
			return pErr
		}
	}
	results, err := runSelectedItems(ctx, deps, mode, bakRoot, plan.ItemIDs)
	if err != nil {
		return err
	}
	return finalizeRun(deps, mode, bakRoot, now, results)
}
