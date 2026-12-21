package core

import (
	"errors"
	"reflect"
	"testing"
)

func TestEvaluatePreflight(t *testing.T) {
	tests := []struct {
		name    string
		in      PreflightInput
		want    PreflightReport
		wantErr error
	}{
		{
			name: "일반 외장 드라이브 여유 충분",
			in: PreflightInput{
				TargetDrive:   DriveInfo{Letter: "E:", RootPath: `E:\`, FreeBytes: 500000000, IsSystem: false},
				RequiredBytes: 100000000,
			},
			want: PreflightReport{
				CanProceed:      true,
				WarnSystemDrive: false,
				ShortfallBytes:  0,
				Message:         "사전 용량 및 드라이브 점검 통과",
			},
		},
		{
			name: "시스템 드라이브 경고 및 통과",
			in: PreflightInput{
				TargetDrive:   DriveInfo{Letter: "c:", RootPath: `C:\`, FreeBytes: 500000000, IsSystem: false},
				RequiredBytes: 100000000,
			},
			want: PreflightReport{
				CanProceed:      true,
				WarnSystemDrive: true,
				ShortfallBytes:  0,
				Message:         "경고: 포맷 대상 시스템 드라이브(C:)가 선택되었습니다",
			},
		},
		{
			name: "여유 마진 포함 용량 부족 차단",
			in: PreflightInput{
				TargetDrive:   DriveInfo{Letter: "D:", RootPath: `D:\`, FreeBytes: 150000000, IsSystem: false},
				RequiredBytes: 100000000,
			},
			want: PreflightReport{
				CanProceed:      false,
				WarnSystemDrive: false,
				ShortfallBytes:  54857600,
				Message:         "오류: 대상 드라이브의 가용 용량이 안전 마진(100MB) 포함 필요 용량보다 부족합니다",
			},
		},
		{
			name: "빈 드라이브 오류",
			in: PreflightInput{
				TargetDrive:   DriveInfo{Letter: " ", RootPath: ""},
				RequiredBytes: 0,
			},
			wantErr: ErrInvalidDrive,
		},
		{
			name: "음수 필요 바이트 오류",
			in: PreflightInput{
				TargetDrive:   DriveInfo{Letter: "D:", RootPath: `D:\`, FreeBytes: 1000},
				RequiredBytes: -1,
			},
			wantErr: ErrNegativeByteSize,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EvaluatePreflight(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("에러 불일치: got=%v want=%v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("결과 불일치: got=%+v want=%+v", got, tc.want)
			}
		})
	}
}
