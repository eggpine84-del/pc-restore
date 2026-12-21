package core

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildWifiPlanAndArgs(t *testing.T) {
	got, err := BuildWifiPlan(`E:\backup`)
	if err != nil {
		t.Fatalf("BuildWifiPlan 실패: %v", err)
	}
	want := WifiPlan{
		BackupDir: filepath.Join(`E:\backup`, ModuleDirName),
		Warning:   WifiWarningMsg,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WifiPlan 불일치:\ngot:  %+v\nwant: %+v", got, want)
	}

	gotExp := BuildExportArgs(got.BackupDir)
	wantExp := []string{"wlan", "export", "profile", "key=clear", "folder=" + got.BackupDir}
	if !reflect.DeepEqual(gotExp, wantExp) {
		t.Fatalf("Export 인자 불일치: got=%v want=%v", gotExp, wantExp)
	}

	xmlPath := filepath.Join(got.BackupDir, "Wi-Fi-우리집 5G.xml")
	gotImp := BuildImportArgs(xmlPath)
	wantImp := []string{"wlan", "add", "profile", "filename=" + xmlPath}
	if !reflect.DeepEqual(gotImp, wantImp) {
		t.Fatalf("Import 인자 불일치: got=%v want=%v", gotImp, wantImp)
	}

	_, errBad := BuildWifiPlan(" ")
	if !errors.Is(errBad, ErrInvalidWifiPath) {
		t.Fatalf("빈 경로 에러 불일치: got=%v want=%v", errBad, ErrInvalidWifiPath)
	}
}

func TestIsProfileXML(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "소문자 xml", in: "Wi-Fi-Home.xml", want: true},
		{name: "대문자 XML", in: "OFFICE.XML", want: true},
		{name: "비 xml", in: "notes.txt", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsProfileXML(tc.in); got != tc.want {
				t.Fatalf("XML 판별 불일치(%s): got=%v want=%v", tc.in, got, tc.want)
			}
		})
	}
}
