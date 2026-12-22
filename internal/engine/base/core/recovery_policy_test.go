package core

import "testing"

func TestCanOfferRecoveryAfterBackup(t *testing.T) {
	cases := []struct {
		name        string
		drive       DriveInfo
		totalFailed int
		want        bool
	}{
		{
			name:        "외장 드라이브 실패 0건 허용",
			drive:       DriveInfo{Letter: "E:", RootPath: `E:\`, IsSystem: false},
			totalFailed: 0,
			want:        true,
		},
		{
			name:        "시스템 드라이브 플래그 차단",
			drive:       DriveInfo{Letter: "C:", RootPath: `C:\`, IsSystem: true},
			totalFailed: 0,
			want:        false,
		},
		{
			name:        "소문자 C 드라이브 문자 차단",
			drive:       DriveInfo{Letter: "c:", RootPath: `c:\`, IsSystem: false},
			totalFailed: 0,
			want:        false,
		},
		{
			name:        "외장 드라이브 실패 1건 차단",
			drive:       DriveInfo{Letter: "E:", RootPath: `E:\`, IsSystem: false},
			totalFailed: 1,
			want:        false,
		},
		{
			name:        "음수 실패 건수 차단",
			drive:       DriveInfo{Letter: "E:", RootPath: `E:\`, IsSystem: false},
			totalFailed: -1,
			want:        false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CanOfferRecoveryAfterBackup(tc.drive, tc.totalFailed)
			if got != tc.want {
				t.Fatalf("CanOfferRecoveryAfterBackup(%+v, %d) = %v, want %v", tc.drive, tc.totalFailed, got, tc.want)
			}
		})
	}
}
