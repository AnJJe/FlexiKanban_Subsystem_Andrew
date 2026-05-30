package app

import (
 "strings"
 "testing"
)

func TestExternalValidateBoardType(t *testing.T) {
 t.Parallel()

 valid, err := validateBoardType("kanban")
 if err != nil {
 t.Fatalf("input=kanban expected.error=nil actual.error=%v", err)
 }
 if valid != "kanban" {
 t.Fatalf("input=kanban expected.value=kanban actual.value=%s", valid)
 }

 if _, err := validateBoardType(" "); err == nil {
 t.Fatalf("input=spaces expected.error actual.error=nil")
 }

 oversized := strings.Repeat("x", maxBoardTypeLen+1)
 if _, err := validateBoardType(oversized); err == nil {
 t.Fatalf("input.len=%d expected.error actual.error=nil", len(oversized))
 }

 if _, err := validateBoardType("<script>"); err == nil {
 t.Fatalf("input=html expected.error actual.error=nil")
 }
}

func TestExternalValidateStatus(t *testing.T) {
 t.Parallel()

 status := map[string]interface{}{"type": "kanban", "notify_before": "30m"}
 got, err := validateStatus(status)
 if err != nil {
 t.Fatalf("expected.error=nil actual.error=%v", err)
 }
 if got["type"] != "kanban" {
 t.Fatalf("expected.type=kanban actual.type=%v", got["type"])
 }

 oversized := map[string]interface{}{"blob": strings.Repeat("x", maxStatusBytes+64)}
 if _, err := validateStatus(oversized); err == nil {
 t.Fatalf("input.payload>maxStatusBytes expected.error actual.error=nil")
 }
}

func TestExternalValidateTemplateFields(t *testing.T) {
 t.Parallel()

 name, err := validateTemplateName(" Weekly template ")
 if err != nil {
 t.Fatalf("expected.error=nil actual.error=%v", err)
 }
 if name != "Weekly template" {
 t.Fatalf("expected.name=Weekly template actual.name=%s", name)
 }

 commentPtr := new(string)
 *commentPtr = " useful text "
 normalized, err := validateTemplateOptionalText(commentPtr, maxTemplateCommentLen)
 if err != nil {
 t.Fatalf("expected.error=nil actual.error=%v", err)
 }
 if normalized == nil {
 t.Fatalf("expected.comment pointer")
 }
 if *normalized != "useful text" {
 t.Fatalf("expected.comment=useful text actual.comment=%s", *normalized)
 }
}
