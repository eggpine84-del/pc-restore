package shell

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"

	"pc_restore/internal/engine/base/core"
)

const (
	driveLetterCount    = 26
	driveLetterBase     = 'A'
	driveRootSuffix     = `:\`
	recoveryExplorerExe = "explorer.exe"
	recoverySettingsURI = "ms-settings:recovery"
)

func knownFolderPath(id *windows.KNOWNFOLDERID, label string) (string, error) {
	path, err := windows.KnownFolderPath(id, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", fmt.Errorf("KnownFolder 조회 실패(%s): %w", label, err)
	}
	return path, nil
}

// ResolveKnownFolders는 Windows Known Folders API로 실제 사용자 폴더 경로를 조회한다.
func ResolveKnownFolders() (core.KnownFolderPaths, error) {
	desktop, err := knownFolderPath(windows.FOLDERID_Desktop, "Desktop")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	documents, err := knownFolderPath(windows.FOLDERID_Documents, "Documents")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	downloads, err := knownFolderPath(windows.FOLDERID_Downloads, "Downloads")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	pictures, err := knownFolderPath(windows.FOLDERID_Pictures, "Pictures")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	localAppData, err := knownFolderPath(windows.FOLDERID_LocalAppData, "LocalAppData")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	localAppDataLow, err := knownFolderPath(windows.FOLDERID_LocalAppDataLow, "LocalAppDataLow")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	userProfile, err := knownFolderPath(windows.FOLDERID_Profile, "Profile")
	if err != nil {
		return core.KnownFolderPaths{}, err
	}
	return core.KnownFolderPaths{
		Desktop:         desktop,
		Documents:       documents,
		Downloads:       downloads,
		Pictures:        pictures,
		LocalAppData:    localAppData,
		LocalAppDataLow: localAppDataLow,
		UserProfile:     userProfile,
	}, nil
}

func probeSingleDrive(letter, sysDrive string) (core.DriveInfo, bool) {
	root := letter + driveRootSuffix
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return core.DriveInfo{}, false
	}
	dtype := windows.GetDriveType(rootPtr)
	if dtype != windows.DRIVE_FIXED && dtype != windows.DRIVE_REMOVABLE {
		return core.DriveInfo{}, false
	}
	var freeBytes uint64
	if err := windows.GetDiskFreeSpaceEx(rootPtr, &freeBytes, nil, nil); err != nil {
		return core.DriveInfo{}, false
	}
	driveTag := letter + ":"
	return core.DriveInfo{
		Letter:    driveTag,
		RootPath:  root,
		FreeBytes: int64(freeBytes),
		IsSystem:  strings.EqualFold(driveTag, sysDrive),
	}, true
}

// ListDrives는 연결된 고정·이동식 드라이브 목록과 가용 용량을 반환한다.
func ListDrives() ([]core.DriveInfo, error) {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil, fmt.Errorf("논리 드라이브 조회 실패: %w", err)
	}
	sysDrive := strings.TrimSpace(os.Getenv("SYSTEMDRIVE"))
	if sysDrive == "" {
		sysDrive = core.SystemDrivePrefix
	}
	drives := make([]core.DriveInfo, 0, driveLetterCount)
	for i := 0; i < driveLetterCount; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		info, ok := probeSingleDrive(string(rune(driveLetterBase+i)), sysDrive)
		if ok {
			drives = append(drives, info)
		}
	}
	return drives, nil
}

// IsAdministrator는 현재 프로세스가 관리자 권한(UAC 상승)으로 실행 중인지 반환한다.
func IsAdministrator() (bool, error) {
	token := windows.GetCurrentProcessToken()
	return token.IsElevated(), nil
}

// OpenRecoverySettings는 Windows 공식 복구(초기화) 설정 화면을 기본 Explorer 위임으로 연다.
func OpenRecoverySettings(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, recoveryExplorerExe, recoverySettingsURI)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("Windows 복구 설정 화면 열기 실패: %w", err)
	}
	return nil
}
