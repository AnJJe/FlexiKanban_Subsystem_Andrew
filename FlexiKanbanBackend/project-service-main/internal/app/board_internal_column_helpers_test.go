package app

import (
 "strings"
 "testing"
 "project-service-main/internal/domain"
)

func TestBoardInternalBuildColumnCopyTitle(t *testing.T) {
 t.Parallel()

 overridePtr := new(string)
 *overridePtr = " Explicit copy "
 if buildColumnCopyTitle("Original", overridePtr) != " Explicit copy " {
 t.Fatalf("input.override expected.explicit-title actual=%s", buildColumnCopyTitle("Original", overridePtr))
 }

 copied := buildColumnCopyTitle(" Backlog ", nil)
 if copied != "Backlog (copy)" {
 t.Fatalf("input.original=Backlog expected=Backlog (copy) actual=%s", copied)
 }

 veryLong := strings.Repeat("x", maxTitleLen+30)
 truncated := buildColumnCopyTitle(veryLong, nil)
 if len([]rune(truncated)) == 0 {
 t.Fatalf("expected.truncated-title non-empty")
 }
 if !strings.Contains(truncated, "(copy)") {
 t.Fatalf("expected.truncated-title contains suffix actual=%s", truncated)
 }
}

func TestBoardInternalCoerceRoleList(t *testing.T) {
 t.Parallel()

 raw := []interface{}{"admin", 100, "viewer"}
 roles := coerceRoleList(raw)
 if len(roles) != 2 {
 t.Fatalf("input.raw expected.roles=2 actual.roles=%d", len(roles))
 }
 if roles[0] != "admin" {
 t.Fatalf("expected.roles[0]=admin actual=%s", roles[0])
 }
 if roles[1] != "viewer" {
 t.Fatalf("expected.roles[1]=viewer actual=%s", roles[1])
 }
}

func TestBoardInternalBuildColumnTemplateStructure(t *testing.T) {
 t.Parallel()

 commentPtr := new(string)
 *commentPtr = "comment"
 column := new(domain.Column)
 column.Title = "Todo"
 column.Comment = commentPtr
 column.Color = map[string]interface{}{"bg": "#fff"}
 column.Status = map[string]interface{}{"wip_limit": 3}
 column.VisibleForRoles = []string{"admin", "viewer"}

 structure := buildColumnTemplateStructure(column)
 if structure["title"] != "Todo" {
 t.Fatalf("expected.title=Todo actual=%v", structure["title"])
 }
 if structure["comment"] != "comment" {
 t.Fatalf("expected.comment=comment actual=%v", structure["comment"])
 }
 if structure["visible_for_roles"] == nil {
 t.Fatalf("expected.visible_for_roles key")
 }
}
