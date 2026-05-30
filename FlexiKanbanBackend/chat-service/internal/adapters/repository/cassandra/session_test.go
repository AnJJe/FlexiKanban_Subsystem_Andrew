package cassandra

import (
	"strings"
	"testing"
)

func TestSchemaCommentStatements(t *testing.T) {
	statements := schemaCommentStatements("chat_service")
	if len(statements) != 10 {
		t.Fatalf("expected 10 comment statements, got %d", len(statements))
	}

	if !strings.Contains(statements[0], "ALTER TABLE chat_service.task_chat WITH comment =") {
		t.Fatalf("unexpected first comment statement: %s", statements[0])
	}
	if !strings.Contains(statements[5], "user_profile_by_id") {
		t.Fatalf("expected user profile table comment, got %s", statements[5])
	}
}

func TestQuoteCQLStringEscapesSingleQuote(t *testing.T) {
	quoted := quoteCQLString("user's profile")
	if quoted != "'user''s profile'" {
		t.Fatalf("unexpected quoted string: %s", quoted)
	}
}
