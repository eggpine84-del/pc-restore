package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	basecore "pc_restore/internal/engine/base/core"
	"pc_restore/internal/engine/modules/misc/core"
)

const (
	userFontsRegPath       = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`
	hwndBroadcast          = 0xffff
	wmFontChange           = 0x001D
	smtoAbortIfHung        = 0x0002
	fontBroadcastTimeoutMs = 2000
)

func fontDisplayName(fontPath string) string {
	base := filepath.Base(fontPath)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext) + " (TrueType)"
}

// RegisterUserFont는 복원된 사용자 글꼴 파일을 HKCU 레지스트리에 등록하고 시스템에 알린다.
func RegisterUserFont(fontPath string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, userFontsRegPath, registry.SET_VALUE)
	if err != nil {
		key, _, err = registry.CreateKey(registry.CURRENT_USER, userFontsRegPath, registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("사용자 폰트 레지스트리 열기 실패: %w", err)
		}
	}
	defer key.Close()

	if err := key.SetStringValue(fontDisplayName(fontPath), fontPath); err != nil {
		return fmt.Errorf("폰트 레지스트리 등록 실패(%s): %w", fontPath, err)
	}
	pathPtr, err := windows.UTF16PtrFromString(fontPath)
	if err != nil {
		return fmt.Errorf("폰트 경로 변환 실패(%s): %w", fontPath, err)
	}
	addFont := windows.NewLazySystemDLL("gdi32.dll").NewProc("AddFontResourceW")
	ret, _, callErr := addFont.Call(uintptr(unsafe.Pointer(pathPtr)))
	if ret == 0 {
		return fmt.Errorf("AddFontResourceW 실패(%s): %w", fontPath, callErr)
	}
	return nil
}

func broadcastFontChange() {
	sendMsg := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")
	var result uintptr
	ret, _, err := sendMsg.Call(
		uintptr(hwndBroadcast),
		uintptr(wmFontChange),
		0,
		0,
		uintptr(smtoAbortIfHung),
		uintptr(fontBroadcastTimeoutMs),
		uintptr(unsafe.Pointer(&result)),
	)
	if ret == 0 && err != nil {
		return
	}
}

func registerRestoredFonts(fontsDir string, res *basecore.ItemResult) {
	entries, err := os.ReadDir(fontsDir)
	if err != nil {
		return
	}
	registered := 0
	for _, entry := range entries {
		if entry.IsDir() || !core.IsFontFile(entry.Name()) {
			continue
		}
		full := filepath.Join(fontsDir, entry.Name())
		if regErr := RegisterUserFont(full); regErr != nil {
			res.Failed++
			res.FailedPaths = append(res.FailedPaths, full)
			continue
		}
		registered++
	}
	if registered > 0 {
		broadcastFontChange()
	}
}
