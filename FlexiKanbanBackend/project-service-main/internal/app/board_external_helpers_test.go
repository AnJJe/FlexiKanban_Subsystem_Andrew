package app

import (
 "testing"
 "github.com/google/uuid"
 "project-service-main/internal/domain"
)

func TestExternalBoardStatusHelpers(t *testing.T) {
 t.Parallel()

 status := map[string]interface{}{"type": "kanban", "order": 7}
 copied := copyStatusWithoutOrder(status)
 if copied["type"] != "kanban" {
 t.Fatalf("expected.type=kanban actual.type=%v", copied["type"])
 }
 if copied["order"] != nil {
 t.Fatalf("expected.order removed actual.order=%v", copied["order"])
 }

 withType := ensureStatusKey(nil, "type", "timeline")
 if withType["type"] != "timeline" {
 t.Fatalf("expected.type=timeline actual.type=%v", withType["type"])
 }
}

func TestExternalBoardPointerHelpers(t *testing.T) {
 t.Parallel()

 if optionalString(nil) != "" {
 t.Fatalf("input=nil expected.empty-string")
 }

 valuePtr := new(string)
 *valuePtr = "abc"
 if optionalString(valuePtr) != "abc" {
 t.Fatalf("input=abc expected.abc actual=%s", optionalString(valuePtr))
 }

 status := map[string]interface{}{"x": 1}
 statusPtr := new(map[string]interface{})
 *statusPtr = status
 if derefStatus(statusPtr)["x"] != 1 {
 t.Fatalf("expected.status.x=1")
 }

 style := map[string]interface{}{"theme": "light"}
 stylePtr := new(map[string]interface{})
 *stylePtr = style
 if derefStyle(stylePtr)["theme"] != "light" {
 t.Fatalf("expected.style.theme=light")
 }
}

func TestExternalBuildTemplateStructure(t *testing.T) {
 t.Parallel()

 commentPtr := new(string)
 *commentPtr = "board comment"
 parentID := uuid.New()
 parentPtr := new(uuid.UUID)
 *parentPtr = parentID
 board := new(domain.Board)
 board.Title = "Main board"
 board.Comment = commentPtr
 board.ParentID = parentPtr
 board.Status = map[string]interface{}{"type": "kanban", "order": 2}
 board.BoardStyle = map[string]interface{}{"theme": "dark"}
 board.PersonalStyle = map[string]interface{}{"density": "compact"}

 structure := buildTemplateStructure(board)
 if structure == nil {
 t.Fatalf("expected.structure non-nil")
 }
 if structure["title"] != "Main board" {
 t.Fatalf("expected.title=Main board actual.title=%v", structure["title"])
 }
 if structure["board_type"] != "kanban" {
 t.Fatalf("expected.board_type=kanban actual.board_type=%v", structure["board_type"])
 }
 if structure["parent_id"] != parentID.String() {
 t.Fatalf("expected.parent_id=%s actual.parent_id=%v", parentID.String(), structure["parent_id"])
 }
 statusRaw, ok := structure["status"].(map[string]interface{})
 if !ok {
 t.Fatalf("expected.status map type")
 }
 if statusRaw["order"] != nil {
 t.Fatalf("expected.status.order removed actual=%v", statusRaw["order"])
 }
}
