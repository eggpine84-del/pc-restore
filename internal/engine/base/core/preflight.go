package core

import (
	"errors"
	"strings"
)

const (
	// SystemDrivePrefix는 포맷 대상 기본 OS 드라이브 접두어이다.
	SystemDrivePrefix = "C:"
	// SafetyMarginBytes는 디스크 가득 참 방지를 위한 여유 안전 마진(100MB)이다.
	SafetyMarginBytes int64 = 104857600
	msgPreflightOK          = "사전 용량 및 드라이브 점검 통과"
	msgSystemDriveWarn      = "경고: 포맷 대상 시스템 드라이브(C:)가 선택되었습니다"
	msgInsufficientSpace    = "오류: 대상 드라이브의 가용 용량이 안전 마진(100MB) 포함 필요 용량보다 부족합니다"
)

var (
	// ErrInvalidDrive는 대상 드라이브 정보가 비어 있을 때 반환된다.
	ErrInvalidDrive = errors.New("유효하지 않은 대상 드라이브입니다")
	// ErrNegativeByteSize는 바이트 크기가 음수일 때 반환된다.
	ErrNegativeByteSize = errors.New("바이트 크기는 음수일 수 없습니다")
)

// DriveInfo는 연결된 드라이브의 가용 용량과 시스템 여부 DTO이다.
type DriveInfo struct {
	Letter    string
	RootPath  string
	FreeBytes int64
	IsSystem  bool
}

// PreflightInput은 백업·복원 시작 전 점검 입력 DTO이다.
type PreflightInput struct {
	TargetDrive   DriveInfo
	RequiredBytes int64
}

// PreflightReport는 사전 안전 점검 결과 DTO이다.
type PreflightReport struct {
	CanProceed      bool
	WarnSystemDrive bool
	ShortfallBytes  int64
	Message         string
}

// EvaluatePreflight는 대상 드라이브의 시스템 여부와 가용 용량 충족 여부를 순수 판정한다.
func EvaluatePreflight(in PreflightInput) (PreflightReport, error) {
	letter := strings.ToUpper(strings.TrimSpace(in.TargetDrive.Letter))
	if letter == "" || strings.TrimSpace(in.TargetDrive.RootPath) == "" {
		return PreflightReport{}, ErrInvalidDrive
	}
	if in.RequiredBytes < 0 || in.TargetDrive.FreeBytes < 0 {
		return PreflightReport{}, ErrNegativeByteSize
	}
	warnSys := in.TargetDrive.IsSystem || strings.HasPrefix(letter, SystemDrivePrefix)
	needed := in.RequiredBytes + SafetyMarginBytes
	if in.TargetDrive.FreeBytes < needed {
		return PreflightReport{
			CanProceed:      false,
			WarnSystemDrive: warnSys,
			ShortfallBytes:  needed - in.TargetDrive.FreeBytes,
			Message:         msgInsufficientSpace,
		}, nil
	}
	msg := msgPreflightOK
	if warnSys {
		msg = msgSystemDriveWarn
	}
	return PreflightReport{
		CanProceed:      true,
		WarnSystemDrive: warnSys,
		ShortfallBytes:  0,
		Message:         msg,
	}, nil
}

// CanOfferRecoveryAfterBackup은 타 드라이브 백업이 실패 0건으로 끝났을 때만 초기화 화면 연계를 허용한다.
func CanOfferRecoveryAfterBackup(drive DriveInfo, totalFailed int) bool {
	letter := strings.ToUpper(strings.TrimSpace(drive.Letter))
	if drive.IsSystem || strings.HasPrefix(letter, SystemDrivePrefix) {
		return false
	}
	return totalFailed == zeroVal
}
