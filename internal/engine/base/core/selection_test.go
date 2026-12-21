package core

import (
	"errors"
	"reflect"
	"testing"
)

func TestCatalog(t *testing.T) {
	got := Catalog()
	want := []ItemMeta{
		{ID: 1, Code: "personal", Name: "개인 파일", DirName: "01_personal", RequiresAdmin: false, PlaintextWarning: false},
		{ID: 2, Code: "npki", Name: "공동인증서(NPKI)", DirName: "02_npki", RequiresAdmin: false, PlaintextWarning: true},
		{ID: 3, Code: "browser", Name: "브라우저 즐겨찾기·비밀번호", DirName: "03_browser", RequiresAdmin: false, PlaintextWarning: true},
		{ID: 4, Code: "driver", Name: "프린터·하드웨어 드라이버", DirName: "04_driver", RequiresAdmin: true, PlaintextWarning: false},
		{ID: 5, Code: "apps", Name: "기본 프로그램·설치 목록", DirName: "05_apps", RequiresAdmin: true, PlaintextWarning: false},
		{ID: 6, Code: "wifi", Name: "Wi-Fi 프로필", DirName: "06_wifi", RequiresAdmin: true, PlaintextWarning: true},
		{ID: 7, Code: "misc", Name: "글꼴·스티커 메모·게임 세이브", DirName: "07_misc", RequiresAdmin: true, PlaintextWarning: false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Catalog 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestParseSelection(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    SelectionPlan
		wantErr error
	}{
		{name: "개별 다중 및 중복 제거 정렬", raw: "5, 1,3, 1", want: SelectionPlan{ItemIDs: []int{1, 3, 5}, AllSelected: false}},
		{name: "공백 구분 입력", raw: "2 7 4", want: SelectionPlan{ItemIDs: []int{2, 4, 7}, AllSelected: false}},
		{name: "전체 선택 소문자 a", raw: " a ", want: SelectionPlan{ItemIDs: []int{1, 2, 3, 4, 5, 6, 7}, AllSelected: true}},
		{name: "전체 선택 ALL", raw: "ALL", want: SelectionPlan{ItemIDs: []int{1, 2, 3, 4, 5, 6, 7}, AllSelected: true}},
		{name: "모든 번호 직접 입력 시 AllSelected 참", raw: "7,6,5,4,3,2,1", want: SelectionPlan{ItemIDs: []int{1, 2, 3, 4, 5, 6, 7}, AllSelected: true}},
		{name: "빈 입력 오류", raw: "   ", wantErr: ErrEmptySelection},
		{name: "쉼표만 입력 오류", raw: " , , ", wantErr: ErrEmptySelection},
		{name: "범위 미만 오류", raw: "0,1", wantErr: ErrInvalidSelectionToken},
		{name: "범위 초과 오류", raw: "1,8", wantErr: ErrInvalidSelectionToken},
		{name: "음수 오류", raw: "-1", wantErr: ErrInvalidSelectionToken},
		{name: "문자 오염 오류", raw: "1,abc", wantErr: ErrInvalidSelectionToken},
		{name: "A와 번호 혼합 오류", raw: "A,1", wantErr: ErrInvalidSelectionToken},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSelection(tc.raw)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("에러 불일치: got=%v want=%v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("결과 불일치: got=%+v want=%+v", got, tc.want)
			}
		})
	}
}
