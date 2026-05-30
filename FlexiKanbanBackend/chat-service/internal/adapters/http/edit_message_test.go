package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

type chatServiceMock struct {
	postCalls         int
	editCalls         int
	searchCalls       int
	lastEditChatID    string
	lastEditMessage   string
	lastEditorID      string
	lastContent       string
	lastPostedMessage domain.Message
	lastSearchUserID  string
	lastSearchQuery   string
	lastSearchLimit   int
	postResp          *domain.Message
	editResp          *domain.Message
	searchResp        []domain.UserInterlocutor
	editErr           error
}

func (m *chatServiceMock) InitializeSchema(context.Context) error { return nil }

func (m *chatServiceMock) CreateChat(context.Context, domain.Chat) (*domain.Chat, error) {
	return nil, nil
}

func (m *chatServiceMock) GetChat(context.Context, domain.ChatType, string) (*domain.Chat, error) {
	return nil, nil
}

func (m *chatServiceMock) PostMessage(_ context.Context, msg domain.Message) (*domain.Message, error) {
	m.postCalls++
	m.lastPostedMessage = msg
	if m.postResp != nil {
		resp := *m.postResp
		if resp.ChatID == "" {
			resp.ChatID = msg.ChatID
		}
		if resp.ChatType == "" {
			resp.ChatType = msg.ChatType
		}
		if resp.Content == "" {
			resp.Content = msg.Content
		}
		if resp.Attributes == nil {
			resp.Attributes = msg.Attributes
		}
		if resp.Sender.UserID == "" {
			resp.Sender = msg.Sender
		}
		if resp.EditedAt.IsZero() {
			resp.EditedAt = time.Now().UTC()
		}
		return &resp, nil
	}
	cloned := msg
	if cloned.ID == "" {
		cloned.ID = "message-1"
	}
	if cloned.EditedAt.IsZero() {
		cloned.EditedAt = time.Now().UTC()
	}
	return &cloned, nil
}

func (m *chatServiceMock) EditMessage(_ context.Context, chatType domain.ChatType, chatID string, messageID string, editorUserID string, content string) (*domain.Message, error) {
	m.editCalls++
	m.lastEditChatID = chatID
	m.lastEditMessage = messageID
	m.lastEditorID = editorUserID
	m.lastContent = content
	if m.editResp != nil {
		resp := *m.editResp
		resp.ChatType = chatType
		return &resp, m.editErr
	}
	return nil, m.editErr
}

func (m *chatServiceMock) ListMessages(context.Context, domain.ChatType, string, int, string) ([]domain.Message, string, error) {
	return nil, "", nil
}

func (m *chatServiceMock) SearchUserInterlocutors(_ context.Context, viewerUserID string, query string, limit int) ([]domain.UserInterlocutor, error) {
	m.searchCalls++
	m.lastSearchUserID = viewerUserID
	m.lastSearchQuery = query
	m.lastSearchLimit = limit
	return m.searchResp, nil
}

func TestHandleEditMessageSuccess(t *testing.T) {
	editedAt := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	svc := &chatServiceMock{
		editResp: &domain.Message{
			ID:       "message-1",
			ChatID:   "chat-1",
			ChatType: domain.ChatTypeTask,
			Sender: domain.MessageSender{
				UserID: "user-1",
			},
			EditedAt:         editedAt,
			Content:          "Updated text",
			ModerationStatus: domain.ModerationStatusPending,
			Status:           "sent",
			Attributes:       map[string]string{"source": "web"},
		},
	}
	validator := &validatorMock{
		claims: &projectservice.TokenClaims{
			Scope:    "chat",
			ChatID:   "chat-1",
			ChatType: "task",
			UserID:   "user-1",
		},
	}
	server := NewServer(Config{}, svc, validator, "", nil, nil)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/chats/messages/message-1", bytes.NewBufferString(`{"content":"Updated text"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Chat-Token", "token")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if svc.editCalls != 1 {
		t.Fatal("expected one edit call")
	}
	if svc.lastEditChatID != "chat-1" || svc.lastEditMessage != "message-1" {
		t.Fatal("expected chat/message identifiers from token and path")
	}
	if svc.lastEditorID != "user-1" {
		t.Fatal("expected editor user id from claims")
	}

	var resp messageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != "message-1" || resp.ChatID != "chat-1" {
		t.Fatal("unexpected message identity in response")
	}
	if resp.Content != "Updated text" {
		t.Fatal("expected updated content")
	}
	if resp.Attributes["source"] != "web" {
		t.Fatal("expected attributes in response")
	}
	if !resp.EditedAt.Equal(editedAt) {
		t.Fatal("expected edited_at in response")
	}
}

func TestHandleEditMessageRequiresToken(t *testing.T) {
	svc := &chatServiceMock{}
	server := NewServer(Config{}, svc, &validatorMock{}, "", nil, nil)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/chats/messages/message-1", bytes.NewBufferString(`{"content":"Updated text"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if svc.editCalls != 0 {
		t.Fatal("service should not be called without token")
	}
}

func TestHandleEditMessageMapsErrors(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		editErr error
		code    int
	}{
		{name: "empty content", body: `{"content":"   "}`, editErr: domain.ErrInvalidMessage, code: http.StatusBadRequest},
		{name: "not author", body: `{"content":"Updated text"}`, editErr: domain.ErrMessageAuthorMismatch, code: http.StatusForbidden},
		{name: "not found", body: `{"content":"Updated text"}`, editErr: domain.ErrNotFound, code: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &chatServiceMock{editErr: tt.editErr}
			validator := &validatorMock{
				claims: &projectservice.TokenClaims{
					Scope:    "chat",
					ChatID:   "chat-1",
					ChatType: "task",
					UserID:   "user-1",
				},
			}
			server := NewServer(Config{}, svc, validator, "", nil, nil)

			req := httptest.NewRequest(http.MethodPut, "/api/v1/chats/messages/message-1", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Chat-Token", "token")
			rec := httptest.NewRecorder()

			server.srv.Handler.ServeHTTP(rec, req)

			if rec.Code != tt.code {
				t.Fatalf("expected %d, got %d", tt.code, rec.Code)
			}
		})
	}
}
