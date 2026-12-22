package core

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	// MinItemID는 백업·복원 항목 최소 번호이다.
	MinItemID = 1
	// MaxItemID는 백업·복원 항목 최대 번호이다.
	MaxItemID = 7
	// SelectAllShort는 전체 선택 단축 토큰이다.
	SelectAllShort = "A"
	// SelectAllWord는 전체 선택 단어 토큰이다.
	SelectAllWord = "ALL"
)

var (
	// ErrEmptySelection은 선택 입력이 비어 있을 때 반환된다.
	ErrEmptySelection = errors.New("선택 항목이 비어 있습니다")
	// ErrInvalidSelectionToken은 허용되지 않은 항목 토큰이 포함되었을 때 반환된다.
	ErrInvalidSelectionToken = errors.New("유효하지 않은 선택 항목 토큰입니다")
)

// ItemMeta는 백업·복원 대상 1~7번 항목의 고정 메타 정보이다.
type ItemMeta struct {
	ID               int
	Code             string
	Name             string
	DirName          string
	RequiresAdmin    bool
	PlaintextWarning bool
}

// SelectionPlan은 파싱·정규화된 사용자 선택 결과이다.
type SelectionPlan struct {
	ItemIDs     []int
	AllSelected bool
}

// Catalog는 1~7번 표준 백업·복원 항목 테이블을 반환한다.
func Catalog() []ItemMeta {
	return []ItemMeta{
		{ID: 1, Code: "personal", Name: "개인 파일", DirName: "01_personal", RequiresAdmin: false, PlaintextWarning: false},
		{ID: 2, Code: "npki", Name: "공동인증서(NPKI)", DirName: "02_npki", RequiresAdmin: false, PlaintextWarning: true},
		{ID: 3, Code: "browser", Name: "브라우저 즐겨찾기·비밀번호", DirName: "03_browser", RequiresAdmin: false, PlaintextWarning: true},
		{ID: 4, Code: "driver", Name: "프린터·하드웨어 드라이버", DirName: "04_driver", RequiresAdmin: true, PlaintextWarning: false},
		{ID: 5, Code: "apps", Name: "기본 프로그램·설치 목록", DirName: "05_apps", RequiresAdmin: true, PlaintextWarning: false},
		{ID: 6, Code: "wifi", Name: "Wi-Fi 프로필", DirName: "06_wifi", RequiresAdmin: true, PlaintextWarning: true},
		{ID: 7, Code: "misc", Name: "글꼴·스티커 메모·게임 세이브", DirName: "07_misc", RequiresAdmin: true, PlaintextWarning: false},
	}
}

// ItemNameByID는 항목 ID에 대응하는 표시 이름을 반환하며 미등록 ID는 "항목 N"을 반환한다.
func ItemNameByID(id int) string {
	for _, meta := range Catalog() {
		if meta.ID == id {
			return meta.Name
		}
	}
	return fmt.Sprintf("항목 %d", id)
}

func allItemIDs() []int {
	ids := make([]int, 0, MaxItemID-MinItemID+1)
	for id := MinItemID; id <= MaxItemID; id++ {
		ids = append(ids, id)
	}
	return ids
}

func tokenizeSelection(raw string) []string {
	normalized := strings.ReplaceAll(raw, ",", " ")
	return strings.Fields(normalized)
}

func parseItemIDToken(tok string) (int, error) {
	id, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("%w: %s", ErrInvalidSelectionToken, tok)
	}
	if id < MinItemID || id > MaxItemID {
		return 0, fmt.Errorf("%w: %d", ErrInvalidSelectionToken, id)
	}
	return id, nil
}

func collectUniqueIDs(tokens []string) ([]int, error) {
	seen := make(map[int]bool, len(tokens))
	ids := make([]int, 0, len(tokens))
	for _, tok := range tokens {
		id, err := parseItemIDToken(tok)
		if err != nil {
			return nil, err
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	return ids, nil
}

// ParseSelection은 사용자 입력 문자열을 중복 제거·정렬된 SelectionPlan으로 변환한다.
func ParseSelection(raw string) (SelectionPlan, error) {
	tokens := tokenizeSelection(raw)
	if len(tokens) == 0 {
		return SelectionPlan{}, ErrEmptySelection
	}
	firstUpper := strings.ToUpper(tokens[0])
	isAllToken := firstUpper == SelectAllShort || firstUpper == SelectAllWord
	if isAllToken && len(tokens) == 1 {
		return SelectionPlan{ItemIDs: allItemIDs(), AllSelected: true}, nil
	}
	ids, err := collectUniqueIDs(tokens)
	if err != nil {
		return SelectionPlan{}, err
	}
	return SelectionPlan{
		ItemIDs:     ids,
		AllSelected: len(ids) == MaxItemID,
	}, nil
}
