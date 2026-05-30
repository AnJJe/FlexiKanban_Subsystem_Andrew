package app

import (
 "encoding/json"
 "testing"
 "time"
 "github.com/google/uuid"
 "project-service-main/internal/domain"
)

func TestBoardInternalMergeTaskStatus(t *testing.T) {
 t.Parallel()

 favorite := new(bool)
 *favorite = true
 done := new(bool)
 *done = true
 fields := taskStatusFields{}
 fields.Favorite = favorite
 fields.Done = done
 fields.Assignees = []string{"u1"}
 fields.Links = []string{"https://example.com"}
 fields.Style = map[string]interface{}{"color": "green"}

 merged := mergeTaskStatus(nil, fields)
 if merged["favorite"] != true {
 t.Fatalf("expected.favorite=true actual=%v", merged["favorite"])
 }
 if merged["done"] != true {
 t.Fatalf("expected.done=true actual=%v", merged["done"])
 }
 if merged["style"] == nil {
 t.Fatalf("expected.style key")
 }
}

func TestBoardInternalBuildStatusPatch(t *testing.T) {
 t.Parallel()

 base := map[string]interface{}{"done": false}
 basePtr := new(map[string]interface{})
 *basePtr = base
 done := new(bool)
 *done = true
 fields := taskStatusFields{}
 fields.Done = done
 fields.Override = true

 patch, err := buildStatusPatch(basePtr, fields)
 if err != nil {
 t.Fatalf("expected.error=nil actual.error=%v", err)
 }
 if patch == nil {
 t.Fatalf("expected.patch non-nil")
 }
 if (*patch)["done"] != true {
 t.Fatalf("expected.done=true actual=%v", (*patch)["done"])
 }

 invalid := map[string]interface{}{"blob": make(chan int)}
 invalidPtr := new(map[string]interface{})
 *invalidPtr = invalid
 if _, err := buildStatusPatch(invalidPtr, taskStatusFields{}); err == nil {
 t.Fatalf("input.invalid-json expected.error actual.error=nil")
 }
}

func TestBoardInternalUUIDAndDoneHelpers(t *testing.T) {
 t.Parallel()

 id1 := uuid.New()
 id2 := uuid.New()
 values := []uuid.UUID{id1, id1, id2}
 normalized, err := normalizeUUIDList(values)
 if err != nil {
 t.Fatalf("input.values expected.error=nil actual.error=%v", err)
 }
 if len(normalized) != 2 {
 t.Fatalf("input.values expected.unique=2 actual.unique=%d", len(normalized))
 }
 if !containsUUID(normalized, id1) {
 t.Fatalf("expected.contains id1")
 }

 status := map[string]interface{}{"done": true}
 if !statusBool(status, "done") {
 t.Fatalf("expected.statusBool=true actual=false")
 }

 statusPtr := new(map[string]interface{})
 *statusPtr = status
 resolved := resolveDoneInput(nil, statusPtr)
 if resolved == nil {
 t.Fatalf("expected.done pointer from status")
 }
 if !*resolved {
 t.Fatalf("expected.done=true actual=false")
 }
}

func TestExternalNotifyParsers(t *testing.T) {
 t.Parallel()

 duration, ok := parseNotifyDuration("45")
 if !ok {
 t.Fatalf("input=45 expected.ok=true actual.ok=false")
 }
 if duration != 45*time.Minute {
 t.Fatalf("input=45 expected.duration=45m actual.duration=%v", duration)
 }

 raw := map[string]interface{}{"notify_before": json.Number("30")}
 value, ok := parseNotifyFromStatus(raw)
 if !ok {
 t.Fatalf("input.notify_before expected.ok=true actual.ok=false")
 }
 if value != 30*time.Minute {
 t.Fatalf("expected.duration=30m actual.duration=%v", value)
 }

 project := new(domain.Project)
 reminder := "1h"
 project.TaskReminderFrequency = new(string)
 *project.TaskReminderFrequency = reminder
 parsed := parseProjectNotifyDuration(project.TaskReminderFrequency)
 if parsed != time.Hour {
 t.Fatalf("input=1h expected.duration=1h actual.duration=%v", parsed)
 }
}
