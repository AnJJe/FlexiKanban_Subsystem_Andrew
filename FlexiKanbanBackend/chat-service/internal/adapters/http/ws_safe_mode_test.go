package http

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	wsadapter "github.com/flexi-kanban/chat-service/internal/adapters/websocket"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

type refreshValidatorMock struct {
	claims *projectservice.TokenClaims
	err    error
}

func (m *refreshValidatorMock) ValidateChatToken(context.Context, string, string) (*projectservice.TokenClaims, error) {
	return m.claims, m.err
}

func TestRefreshViewerSafeModeUpdatesClientAndEnqueuesEvent(t *testing.T) {
	server := &Server{
		validator: &refreshValidatorMock{
			claims: &projectservice.TokenClaims{
				ChatID:   "chat-1",
				ChatType: "task",
				SafeMode: true,
			},
		},
	}
	client := wsadapter.NewClient(nil)
	client.SetViewerSafeMode(false)

	server.refreshViewerSafeMode(client, domain.ChatTypeTask, "chat-1", "token", "https://example.com")

	if !client.ViewerSafeMode() {
		t.Fatal("expected viewer safe mode to be refreshed")
	}

	if payload, ok := client.NextQueuedMessage(); ok {
		var event wsadapter.Event
		if err := json.Unmarshal(payload, &event); err != nil {
			t.Fatalf("decode websocket event: %v", err)
		}
		if event.Type != "viewer.safe_mode.updated" {
			t.Fatalf("expected safe-mode update event, got %s", event.Type)
		}
		if event.Data["safe_mode"] != true {
			t.Fatalf("expected safe_mode=true, got %v", event.Data["safe_mode"])
		}
		if event.Data["content_state"] != "censored" {
			t.Fatalf("expected content_state=censored, got %v", event.Data["content_state"])
		}
		return
	}
	t.Fatal("expected safe-mode websocket event")
}

func TestRefreshViewerSafeModeSkipsEventWhenValueUnchanged(t *testing.T) {
	server := &Server{
		validator: &refreshValidatorMock{
			claims: &projectservice.TokenClaims{
				ChatID:   "chat-1",
				ChatType: "task",
				SafeMode: false,
			},
		},
	}
	client := wsadapter.NewClient(nil)
	client.SetViewerSafeMode(false)

	server.refreshViewerSafeMode(client, domain.ChatTypeTask, "chat-1", "token", "https://example.com")

	if payload, ok := client.NextQueuedMessage(); ok {
		t.Fatalf("did not expect websocket event for unchanged safe mode: %s", string(payload))
	}
}

func TestRefreshViewerSafeModeClosesClientWhenTokenRevoked(t *testing.T) {
	server := &Server{
		validator: &refreshValidatorMock{
			err: projectservice.ErrUnauthorized,
		},
	}
	client := wsadapter.NewClient(nil)

	server.refreshViewerSafeMode(client, domain.ChatTypeTask, "chat-1", "token", "https://example.com")

	if client.Enqueue([]byte("payload")) {
		t.Fatal("expected websocket client to be closed after revoked token")
	}
}

type wsChatServiceMock struct {
	postResp       *domain.Message
	listMessages   [][]domain.Message
	listCallNumber int
}

func (m *wsChatServiceMock) InitializeSchema(context.Context) error { return nil }

func (m *wsChatServiceMock) CreateChat(context.Context, domain.Chat) (*domain.Chat, error) {
	return nil, nil
}

func (m *wsChatServiceMock) GetChat(context.Context, domain.ChatType, string) (*domain.Chat, error) {
	return nil, nil
}

func (m *wsChatServiceMock) PostMessage(context.Context, domain.Message) (*domain.Message, error) {
	resp := *m.postResp
	return &resp, nil
}

func (m *wsChatServiceMock) EditMessage(context.Context, domain.ChatType, string, string, string, string) (*domain.Message, error) {
	return nil, nil
}

func (m *wsChatServiceMock) ListMessages(context.Context, domain.ChatType, string, int, string) ([]domain.Message, string, error) {
	if len(m.listMessages) == 0 {
		return nil, "", nil
	}
	index := m.listCallNumber
	if index >= len(m.listMessages) {
		index = len(m.listMessages) - 1
	}
	m.listCallNumber++
	return m.listMessages[index], "", nil
}

func (m *wsChatServiceMock) SearchUserInterlocutors(context.Context, string, string, int) ([]domain.UserInterlocutor, error) {
	return nil, nil
}

func TestHandleWSMessageBroadcastsModeratedUpdateForSafeMode(t *testing.T) {
	editedAt := time.Date(2026, 3, 22, 10, 0, 0, 0, time.UTC)
	moderatedContent := "safe text"
	service := &wsChatServiceMock{
		postResp: &domain.Message{
			ID:       "message-1",
			ChatID:   "chat-1",
			ChatType: domain.ChatTypeTask,
			Sender: domain.MessageSender{
				UserID:      "user-1",
				DisplayName: "Alice",
			},
			EditedAt:         editedAt,
			Content:          "raw text",
			ModerationStatus: domain.ModerationStatusPending,
		},
		listMessages: [][]domain.Message{
			{
				{
					ID:       "message-1",
					ChatID:   "chat-1",
					ChatType: domain.ChatTypeTask,
					Sender: domain.MessageSender{
						UserID:      "user-1",
						DisplayName: "Alice",
					},
					EditedAt: editedAt,
					Content:  "raw text",
				},
			},
			{
				{
					ID:       "message-1",
					ChatID:   "chat-1",
					ChatType: domain.ChatTypeTask,
					Sender: domain.MessageSender{
						UserID:      "user-1",
						DisplayName: "Alice",
					},
					EditedAt:         editedAt,
					Content:          "raw text",
					ModeratedContent: &moderatedContent,
					ModerationStatus: domain.ModerationStatusReady,
				},
			},
		},
	}

	hub := wsadapter.NewHub()
	server := NewServer(Config{
		ModerationWaitTimeout:  200 * time.Millisecond,
		ModerationPollInterval: 10 * time.Millisecond,
	}, service, nil, "", hub, nil)
	client := wsadapter.NewClient(nil)
	client.SetViewerSafeMode(true)
	hub.Join(wsadapter.ChatRoom("chat-1"), client)

	server.handleWSMessage(client, domain.ChatTypeTask, "chat-1", &projectservice.TokenClaims{
		UserID:      "user-1",
		DisplayName: "Alice",
		SafeMode:    true,
	}, []byte(`{"content":"raw text"}`))

	first := waitForQueuedEvent(t, client)
	if first.Type != "message.created" {
		t.Fatalf("expected message.created event, got %s", first.Type)
	}
	if first.Message == nil || first.Message.Content != "Content is being moderated" {
		t.Fatalf("expected placeholder content in safe mode, got %#v", first.Message)
	}
	if !first.Message.ModerationPending {
		t.Fatalf("expected moderation_pending in placeholder event, got %#v", first.Message)
	}

	second := waitForQueuedEvent(t, client)
	if second.Type != "message.edited" {
		t.Fatalf("expected message.edited event, got %s", second.Type)
	}
	if second.Message == nil || second.Message.Content != moderatedContent {
		t.Fatalf("expected moderated content in update event, got %#v", second.Message)
	}
	if second.Message.ModerationPending {
		t.Fatalf("expected moderation to be completed in update event, got %#v", second.Message)
	}
	if second.Message.ModerationStatus != domain.ModerationStatusReady {
		t.Fatalf("expected ready moderation status in update event, got %#v", second.Message)
	}
}

func waitForQueuedEvent(t *testing.T, client *wsadapter.Client) wsadapter.Event {
	t.Helper()

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if payload, ok := client.NextQueuedMessage(); ok {
			var event wsadapter.Event
			if err := json.Unmarshal(payload, &event); err != nil {
				t.Fatalf("decode websocket event: %v", err)
			}
			return event
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("expected websocket event")
	return wsadapter.Event{}
}
