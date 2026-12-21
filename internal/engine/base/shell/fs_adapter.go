package shell

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"pc_restore/internal/engine/base/core"
)

const (
	tmpFileSuffix      = ".tmp"
	defaultFilePerm    = 0o644
	defaultDirPerm     = 0o755
	defaultCopyRetries = 3
	baseBackoffDelay   = 100 * time.Millisecond
)

// ErrInvalidRetryCount는 재시도 횟수가 음수일 때 반환된다.
var ErrInvalidRetryCount = errors.New("재시도 횟수는 음수일 수 없습니다")

// ComputeSHA256은 지정 파일의 SHA-256 해시를 16진 소문자로 반환한다.
func ComputeSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("해시 대상 열기 실패(%s): %w", path, err)
	}
	defer f.Close()

	hasher := sha256.New()
	written, err := io.Copy(hasher, f)
	if err != nil {
		return "", fmt.Errorf("해시 계산 실패(%s): %w", path, err)
	}
	if written < 0 {
		return "", fmt.Errorf("해시 바이트 수 오류(%s): %d", path, written)
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func cleanupTempFile(tmpPath string, committed *bool) {
	if *committed {
		return
	}
	if err := os.Remove(tmpPath); err != nil && !os.IsNotExist(err) {
		slog.Warn("임시 파일 정리 실패", "path", tmpPath, "error", err)
	}
}

// WriteAtomic은 임시 파일(.tmp)에 완전히 기록한 뒤 대상 경로로 원자 교체한다.
func WriteAtomic(destPath string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(destPath), defaultDirPerm); err != nil {
		return fmt.Errorf("상위 폴더 생성 실패(%s): %w", destPath, err)
	}
	tmpPath := destPath + tmpFileSuffix
	committed := false
	defer cleanupTempFile(tmpPath, &committed)

	if err := os.WriteFile(tmpPath, data, defaultFilePerm); err != nil {
		return fmt.Errorf("임시 파일 쓰기 실패(%s): %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("원자 교체 실패(%s): %w", destPath, err)
	}
	committed = true
	return nil
}

func finalizeCopyMeta(tmpPath, destPath string, modTime time.Time) error {
	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("파일 원자 교체 실패(%s): %w", destPath, err)
	}
	if err := os.Chtimes(destPath, modTime, modTime); err != nil {
		return fmt.Errorf("수정시각 보존 실패(%s): %w", destPath, err)
	}
	return nil
}

func copyStreamAtomic(srcPath, destPath string) (core.FileRecord, error) {
	src, err := os.Open(srcPath)
	if err != nil {
		return core.FileRecord{}, fmt.Errorf("원본 파일 열기 실패(%s): %w", srcPath, err)
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return core.FileRecord{}, fmt.Errorf("원본 메타 조회 실패(%s): %w", srcPath, err)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), defaultDirPerm); err != nil {
		return core.FileRecord{}, fmt.Errorf("대상 폴더 생성 실패(%s): %w", destPath, err)
	}
	tmpPath := destPath + tmpFileSuffix
	dst, err := os.Create(tmpPath)
	if err != nil {
		return core.FileRecord{}, fmt.Errorf("임시 파일 생성 실패(%s): %w", tmpPath, err)
	}
	committed := false
	defer cleanupTempFile(tmpPath, &committed)

	hasher := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(dst, hasher), src)
	closeErr := dst.Close()
	if copyErr != nil {
		return core.FileRecord{}, fmt.Errorf("파일 복사 실패(%s): %w", srcPath, copyErr)
	}
	if closeErr != nil {
		return core.FileRecord{}, fmt.Errorf("임시 파일 닫기 실패(%s): %w", tmpPath, closeErr)
	}
	if err := finalizeCopyMeta(tmpPath, destPath, info.ModTime()); err != nil {
		return core.FileRecord{}, err
	}
	committed = true
	return core.FileRecord{
		RelPath: filepath.ToSlash(destPath),
		Size:    written,
		ModUnix: info.ModTime().Unix(),
		SHA256:  hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

// CopyFileWithRetry는 공유 위반/일시 잠금에 대비해 지수 백오프 재시도로 파일을 원자 복사한다.
func CopyFileWithRetry(srcPath, destPath string, maxRetries int) (core.FileRecord, error) {
	if maxRetries < 0 {
		return core.FileRecord{}, ErrInvalidRetryCount
	}
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		rec, err := copyStreamAtomic(srcPath, destPath)
		if err == nil {
			return rec, nil
		}
		lastErr = err
		if attempt < maxRetries {
			time.Sleep(baseBackoffDelay * time.Duration(1<<attempt))
		}
	}
	return core.FileRecord{}, lastErr
}

func readFileStamp(path string) (core.FileStamp, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return core.FileStamp{Exists: false}, nil
	}
	if err != nil {
		return core.FileStamp{}, fmt.Errorf("파일 상태 조회 실패(%s): %w", path, err)
	}
	return core.FileStamp{
		Exists:  true,
		Size:    info.Size(),
		ModUnix: info.ModTime().Unix(),
	}, nil
}

func rollbackBackupRename(backupPath, destPath string) {
	if rbErr := os.Rename(backupPath, destPath); rbErr != nil {
		slog.Error("기존 파일 원복 실패", "backup", backupPath, "dest", destPath, "error", rbErr)
	}
}

// BackupAndCopyFile은 충돌 판정에 따라 건너뛰기 또는 .bak 대피 후 원자 복사를 수행한다.
func BackupAndCopyFile(srcPath, destPath string, skipIfSame bool, now time.Time) (string, error) {
	srcStamp, err := readFileStamp(srcPath)
	if err != nil {
		return "", err
	}
	dstStamp, err := readFileStamp(destPath)
	if err != nil {
		return "", err
	}
	plan, err := core.PlanRestoreConflict(core.ConflictRequest{
		DestPath:   destPath,
		Source:     srcStamp,
		Target:     dstStamp,
		SkipIfSame: skipIfSame,
		Now:        now,
	})
	if err != nil {
		return "", err
	}
	if plan.Action == core.ActionSkip {
		return core.ActionSkip, nil
	}
	if plan.Action == core.ActionBackupAndCopy {
		if err := os.Rename(destPath, plan.BackupPath); err != nil {
			return "", fmt.Errorf("기존 파일 대피 실패(%s): %w", plan.BackupPath, err)
		}
	}
	rec, err := CopyFileWithRetry(srcPath, destPath, defaultCopyRetries)
	if err != nil {
		if plan.Action == core.ActionBackupAndCopy {
			rollbackBackupRename(plan.BackupPath, destPath)
		}
		return "", err
	}
	if rec.Size < 0 {
		return "", fmt.Errorf("비정상 복사 바이트 수(%s): %d", destPath, rec.Size)
	}
	return plan.Action, nil
}

// SaveManifest는 매니페스트를 검증한 뒤 manifest.json으로 원자 저장한다.
func SaveManifest(dir string, m core.BackupManifest) error {
	if err := core.ValidateManifest(m); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("매니페스트 직렬화 실패: %w", err)
	}
	return WriteAtomic(filepath.Join(dir, core.ManifestFileName), raw)
}

// LoadManifest는 manifest.json을 읽어 스키마 검증 후 반환한다.
func LoadManifest(dir string) (core.BackupManifest, error) {
	path := filepath.Join(dir, core.ManifestFileName)
	raw, err := os.ReadFile(path)
	if err != nil {
		return core.BackupManifest{}, fmt.Errorf("매니페스트 읽기 실패(%s): %w", path, err)
	}
	var m core.BackupManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return core.BackupManifest{}, fmt.Errorf("매니페스트 파싱 실패(%s): %w", path, err)
	}
	if err := core.ValidateManifest(m); err != nil {
		return core.BackupManifest{}, err
	}
	return m, nil
}
