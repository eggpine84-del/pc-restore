package core

import (
	"errors"
	"strings"
	"time"
)

const (
	// BackupTimeLayout은 충돌 대피 파일명에 붙는 타임스탬프 형식이다.
	BackupTimeLayout = "20060102_150405"
	// BackupSuffixPrefix는 충돌 대피 파일 접미어이다.
	BackupSuffixPrefix = ".bak_"
	// ActionCopy는 대상 미존재 시 바로 복사 액션이다.
	ActionCopy = "copy"
	// ActionSkip는 동일 파일 건너뛰기 액션이다.
	ActionSkip = "skip"
	// ActionBackupAndCopy는 기존 파일 대피 후 덮어쓰기 액션이다.
	ActionBackupAndCopy = "backup_and_copy"
)

var (
	// ErrEmptyDestPath는 복원 대상 경로가 비어 있을 때 반환된다.
	ErrEmptyDestPath = errors.New("복원 대상 경로가 비어 있습니다")
	// ErrSourceNotFound는 복원/복사할 원본 파일이 존재하지 않을 때 반환된다.
	ErrSourceNotFound = errors.New("원본 파일이 존재하지 않습니다")
)

// FileStamp는 파일의 존재 여부, 크기, 수정시각(Unix 초) 요약이다.
type FileStamp struct {
	Exists  bool
	Size    int64
	ModUnix int64
}

// ConflictRequest는 복원 충돌 판정에 필요한 순수 입력 DTO이다.
type ConflictRequest struct {
	DestPath   string
	Source     FileStamp
	Target     FileStamp
	SkipIfSame bool
	Now        time.Time
}

// ConflictPlan은 복원 충돌 처리 결정 결과이다.
type ConflictPlan struct {
	Action     string
	BackupPath string
}

// PlanRestoreConflict는 대상 파일 상태에 따라 복사/건너뛰기/대피 후 복사를 순수 계산한다.
func PlanRestoreConflict(req ConflictRequest) (ConflictPlan, error) {
	if strings.TrimSpace(req.DestPath) == "" {
		return ConflictPlan{}, ErrEmptyDestPath
	}
	if !req.Source.Exists {
		return ConflictPlan{}, ErrSourceNotFound
	}
	if !req.Target.Exists {
		return ConflictPlan{Action: ActionCopy}, nil
	}
	isSame := req.Source.Size == req.Target.Size && req.Source.ModUnix == req.Target.ModUnix
	if req.SkipIfSame && isSame {
		return ConflictPlan{Action: ActionSkip}, nil
	}
	backupPath := req.DestPath + BackupSuffixPrefix + req.Now.UTC().Format(BackupTimeLayout)
	return ConflictPlan{
		Action:     ActionBackupAndCopy,
		BackupPath: backupPath,
	}, nil
}
