package app

import (
 "strings"
 "testing"
 "github.com/google/uuid"
)

func TestBoardInternalValidateTaskSimpleFields(t *testing.T) {
 t.Parallel()

 priorityPtr := new(string)
 *priorityPtr = " high "
 priority, err := validateTaskPriority(priorityPtr)
 if err != nil {
 t.Fatalf("input.priority expected.error=nil actual.error=%v", err)
 }
 if priority == nil {
 t.Fatalf("expected.priority pointer")
 }
 if *priority != "high" {
 t.Fatalf("expected.priority=high actual.priority=%s", *priority)
 }

 colorPtr := new(string)
 *colorPtr = strings.Repeat("x", maxColorLen+1)
 if _, err := validateTaskColor(colorPtr); err == nil {
 t.Fatalf("input.color.len>%d expected.error actual.error=nil", maxColorLen)
 }
}

func TestBoardInternalValidateUUIDStringList(t *testing.T) {
 t.Parallel()

 id := uuid.New().String()
 values := []string{id, " " + id + " ", id}
 got, err := validateUUIDStringList(values, 5)
 if err != nil {
 t.Fatalf("input.values=%v expected.error=nil actual.error=%v", values, err)
 }
 if len(got) != 1 {
 t.Fatalf("input.values=%v expected.unique=1 actual.unique=%d", values, len(got))
 }

 invalid := []string{"broken-uuid"}
 if _, err := validateUUIDStringList(invalid, 5); err == nil {
 t.Fatalf("input.invalid expected.error actual.error=nil")
 }
}

func TestBoardInternalValidateLinkList(t *testing.T) {
 t.Parallel()

 links := []string{"https://example.com/a", " https://example.com/a "}
 got, err := validateLinkList(links)
 if err != nil {
 t.Fatalf("input.links=%v expected.error=nil actual.error=%v", links, err)
 }
 if len(got) != 1 {
 t.Fatalf("input.links=%v expected.unique=1 actual.unique=%d", links, len(got))
 }

 bad := []string{"notaurl"}
 if _, err := validateLinkList(bad); err == nil {
 t.Fatalf("input.bad-link expected.error actual.error=nil")
 }

 many := make([]string, maxTaskLinks+1)
 for i := range many {
 many[i] = "https://example.com/" + uuid.NewString()
 }
 if _, err := validateLinkList(many); err == nil {
 t.Fatalf("input.links.count-exceeded expected.error actual.error=nil")
 }
}

func TestBoardInternalValidateTaskStatusAndSprint(t *testing.T) {
 t.Parallel()

 status := map[string]interface{}{"done": true, "favorite": false}
 if _, err := validateTaskStatus(status); err != nil {
 t.Fatalf("input.status expected.error=nil actual.error=%v", err)
 }

 sprint := map[string]interface{}{"id": "S-1", "start_date": "2026-01-01T00:00:00Z"}
 if _, err := validateTaskSprint(sprint); err != nil {
 t.Fatalf("input.sprint expected.error=nil actual.error=%v", err)
 }

 oversized := map[string]interface{}{"blob": strings.Repeat("x", maxTaskStatusBytes+32)}
 if _, err := validateTaskStatus(oversized); err == nil {
 t.Fatalf("input.status.oversized expected.error actual.error=nil")
 }
}
