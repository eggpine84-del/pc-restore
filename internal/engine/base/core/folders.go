package core

// KnownFolderPaths는 Windows Known Folders API로 조회된 사용자 실제 폴더 경로 묶음이다.
type KnownFolderPaths struct {
	Desktop         string
	Documents       string
	Downloads       string
	Pictures        string
	LocalAppData    string
	LocalAppDataLow string
	UserProfile     string
}
