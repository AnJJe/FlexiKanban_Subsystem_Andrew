package app

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

func TestBoardInternalFuzzyMatchQuery(t *testing.T) {
	t.Parallel()

	if !fuzzyMatchQuery("login", "user login endpoint") {
		t.Fatalf("expected.exact-match=true actual=false")
	}
	if !fuzzyMatchQuery("logni", "user login endpoint") {
		t.Fatalf("expected.levenshtein-match=true actual=false")
	}
	if !fuzzyMatchQuery("task-name", "Task name") {
		t.Fatalf("expected.normalized-token-match=true actual=false")
	}
	if fuzzyMatchQuery("billing", "task about login") {
		t.Fatalf("expected.mismatch=false actual=true")
	}
	if !fuzzyMatchQuery("ghbdtn", "Привет команда") {
		t.Fatalf("expected.keyboard-layout-match=true actual=false")
	}
	if !fuzzyMatchQuery("login рудз", "login help") {
		t.Fatalf("expected.mixed-layout-token-match=true actual=false")
	}
	if !fuzzyMatchQuery("integartion kafak", "integration kafka pipeline") {
		t.Fatalf("expected.typo-match=true actual=false")
	}
}

func TestBoardInternalNormalizeSearchMode(t *testing.T) {
	t.Parallel()

	mode, err := normalizeSearchMode("")
	if err != nil {
		t.Fatalf("input=empty expected.error=nil actual.error=%v", err)
	}
	if mode != SearchModeLevel {
		t.Fatalf("input=empty expected.mode=%s actual.mode=%s", SearchModeLevel, mode)
	}

	mode, err = normalizeSearchMode("TREE")
	if err != nil {
		t.Fatalf("input=TREE expected.error=nil actual.error=%v", err)
	}
	if mode != SearchModeDeep {
		t.Fatalf("input=TREE expected.mode=%s actual.mode=%s", SearchModeDeep, mode)
	}

	if _, err := normalizeSearchMode("invalid"); err == nil {
		t.Fatalf("input=invalid expected.error actual.error=nil")
	}
}

func TestBoardInternalApplyOffsetLimit(t *testing.T) {
	t.Parallel()

	a := new(domain.Task)
	b := new(domain.Task)
	c := new(domain.Task)
	tasks := []*domain.Task{a, b, c}

	offset := new(int)
	*offset = 1
	limit := new(int)
	*limit = 1
	page := applyOffsetLimit(tasks, offset, limit)
	if len(page) != 1 {
		t.Fatalf("expected.page-size=1 actual.page-size=%d", len(page))
	}
	if page[0] != b {
		t.Fatalf("expected.page-item=b actual.page-item=%v", page[0])
	}

	*offset = 99
	page = applyOffsetLimit(tasks, offset, nil)
	if len(page) != 0 {
		t.Fatalf("expected.page-size=0 actual.page-size=%d", len(page))
	}
}

func TestBoardInternalMatchesSprint(t *testing.T) {
	t.Parallel()

	sprint := map[string]interface{}{"id": "S-1"}
	if !matchesSprint(sprint, "S-1") {
		t.Fatalf("expected.match=true actual=false")
	}
	if matchesSprint(sprint, "S-2") {
		t.Fatalf("expected.match=false actual=true")
	}
}

func TestBoardInternalParseTimeValueAndSuggestedSprint(t *testing.T) {
	t.Parallel()

	parsed := parseTimeValue("2026-03-01T10:00:00Z")
	if parsed == nil {
		t.Fatalf("input=rfc3339 expected.non-nil time")
	}

	unixParsed := parseTimeValue(float64(1700000000))
	if unixParsed == nil {
		t.Fatalf("input=unix-seconds expected.non-nil time")
	}

	parentStart := new(time.Time)
	*parentStart = time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	parentEnd := new(time.Time)
	*parentEnd = time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	childStart := new(time.Time)
	*childStart = time.Date(2026, 2, 27, 0, 0, 0, 0, time.UTC)
	childEnd := new(time.Time)
	*childEnd = time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	suggested := buildSuggestedSprint(parentStart, parentEnd, childStart, childEnd)
	if suggested == nil {
		t.Fatalf("expected.suggested-sprint present")
	}
	if suggested["start_date"] == nil {
		t.Fatalf("expected.start_date key")
	}
	if suggested["end_date"] == nil {
		t.Fatalf("expected.end_date key")
	}
}

func TestBoardInternalTaskFilterHelpers(t *testing.T) {
	t.Parallel()

	if !containsString([]string{"a", "b"}, "a") {
		t.Fatalf("expected.contains=true actual=false")
	}

	task := new(domain.Task)
	taskID := uuid.New()
	task.Assignees = []string{taskID.String()}
	input := SearchTasksInput{}
	input.AssigneeID = new(uuid.UUID)
	*input.AssigneeID = taskID
	if !taskMatchesFilters(task, input) {
		t.Fatalf("expected.filter-match=true actual=false")
	}
}

func TestBoardInternalTaskSearchScoreUsesMetadataAndPath(t *testing.T) {
	t.Parallel()

	task := &domain.Task{
		ID:          uuid.New(),
		Title:       "Load data",
		Description: ptrString("Nightly ETL pipeline"),
		Status: map[string]interface{}{
			"phase": "warehouse",
			"tags":  []interface{}{"dwh", "analytics"},
		},
		Sprint: map[string]interface{}{
			"name": "DWH-Q2",
		},
		Path: []domain.TaskPathNode{
			{Kind: "project", ID: uuid.New(), Title: "Data Platform"},
			{Kind: "board", ID: uuid.New(), Title: "Warehouse backlog"},
		},
	}

	if score := taskSearchScore(task, "etl"); score <= 0 {
		t.Fatalf("expected.etl-score>0 actual=%d", score)
	}
	if score := taskSearchScore(task, "dwh"); score <= 0 {
		t.Fatalf("expected.dwh-score>0 actual=%d", score)
	}
	if score := taskSearchScore(task, "warehouse backlog"); score <= 0 {
		t.Fatalf("expected.path-score>0 actual=%d", score)
	}
}

func TestBoardInternalSortTasksByRelevance(t *testing.T) {
	t.Parallel()

	strong := &domain.Task{ID: uuid.New(), Title: "DWH migration"}
	weak := &domain.Task{ID: uuid.New(), Title: "Storage"}
	items := []scoredTask{
		{task: weak, score: 10},
		{task: strong, score: 90},
	}

	sortTasksByRelevance(items)
	ordered := collectScoredTasks(items)
	if len(ordered) != 2 {
		t.Fatalf("expected.len=2 actual=%d", len(ordered))
	}
	if ordered[0] != strong {
		t.Fatalf("expected.first=strong actual=%v", ordered[0])
	}
}

func ptrString(value string) *string {
	return &value
}
