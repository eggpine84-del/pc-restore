package core

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestPlanRestoreConflict(t *testing.T) {
	fixedNow := time.Date(2026, 12, 21, 19, 40, 5, 0, time.UTC)

	tests := []struct {
		name    string
		req     ConflictRequest
		want    ConflictPlan
		wantErr error
	}{
		{
			name: "대상 미존재 시 즉시 복사",
			req: ConflictRequest{
				DestPath: `C:\work\a.txt`,
				Source:   FileStamp{Exists: true, Size: 10, ModUnix: 100},
				Target:   FileStamp{Exists: false},
				Now:      fixedNow,
			},
			want: ConflictPlan{Action: ActionCopy, BackupPath: ""},
		},
		{
			name: "개인 파일 동일 크기 수정시각 시 건너뛰기",
			req: ConflictRequest{
				DestPath:   `C:\work\a.txt`,
				Source:     FileStamp{Exists: true, Size: 10, ModUnix: 100},
				Target:     FileStamp{Exists: true, Size: 10, ModUnix: 100},
				SkipIfSame: true,
				Now:        fixedNow,
			},
			want: ConflictPlan{Action: ActionSkip, BackupPath: ""},
		},
		{
			name: "설정 파일 동일하더라도 대피 후 덮어쓰기",
			req: ConflictRequest{
				DestPath:   `C:\work\Bookmarks`,
				Source:     FileStamp{Exists: true, Size: 10, ModUnix: 100},
				Target:     FileStamp{Exists: true, Size: 10, ModUnix: 100},
				SkipIfSame: false,
				Now:        fixedNow,
			},
			want: ConflictPlan{Action: ActionBackupAndCopy, BackupPath: `C:\work\Bookmarks.bak_20261221_194005`},
		},
		{
			name: "개인 파일 내용 불일치 시 대피 후 덮어쓰기",
			req: ConflictRequest{
				DestPath:   `C:\work\doc.hwp`,
				Source:     FileStamp{Exists: true, Size: 20, ModUnix: 200},
				Target:     FileStamp{Exists: true, Size: 10, ModUnix: 100},
				SkipIfSame: true,
				Now:        fixedNow,
			},
			want: ConflictPlan{Action: ActionBackupAndCopy, BackupPath: `C:\work\doc.hwp.bak_20261221_194005`},
		},
		{
			name: "빈 대상 경로 오류",
			req: ConflictRequest{
				DestPath: "  ",
				Source:   FileStamp{Exists: true},
				Now:      fixedNow,
			},
			wantErr: ErrEmptyDestPath,
		},
		{
			name: "원본 미존재 오류",
			req: ConflictRequest{
				DestPath: `C:\work\doc.hwp`,
				Source:   FileStamp{Exists: false},
				Target:   FileStamp{Exists: true, Size: 10, ModUnix: 100},
				Now:      fixedNow,
			},
			wantErr: ErrSourceNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PlanRestoreConflict(tc.req)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("에러 불일치: got=%v want=%v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("결과 불일치: got=%+v want=%+v", got, tc.want)
			}
		})
	}
}
