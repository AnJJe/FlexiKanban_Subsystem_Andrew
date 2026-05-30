package cassandra

import (
	"strings"
	"testing"
)

func TestSelectMessageByChatAndIDStatement_PlacesLimitBeforeAllowFiltering(t *testing.T) {
	t.Parallel()

	stmt := selectMessageByChatAndIDStatement("flexikanban.message_project")

	limitIndex := strings.Index(stmt, "LIMIT 1")
	allowFilteringIndex := strings.Index(stmt, "ALLOW FILTERING")
	if limitIndex < 0 {
		t.Fatalf("expected query to contain LIMIT 1, actual=%s", stmt)
	}
	if allowFilteringIndex < 0 {
		t.Fatalf("expected query to contain ALLOW FILTERING, actual=%s", stmt)
	}
	if limitIndex > allowFilteringIndex {
		t.Fatalf("expected LIMIT 1 to be placed before ALLOW FILTERING, actual=%s", stmt)
	}
}
