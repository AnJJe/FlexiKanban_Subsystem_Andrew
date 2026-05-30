package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/app"
	"project-service-main/internal/domain"
)

func TestListRecentGlobalUserChatsReturnsEmptyList(t *testing.T) {
	t.Parallel()

	viewerID := uuid.New()
	handler := &ProjectHandler{
		globalUserChats: app.NewGlobalUserChatUseCase(
			stubGlobalUserDirectoryRepository{},
			&stubGlobalUserChatRepository{
				listRecentByUser: func(_ context.Context, gotUserID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
					if gotUserID != viewerID {
						t.Fatalf("unexpected viewer id: %s", gotUserID)
					}
					return nil, nil
				},
			},
			stubGlobalChatProvisioner{},
		),
	}

	req := httptest.NewRequest(http.MethodGet, "http://example.com/chats/user/recent", nil)
	req = req.WithContext(withRequestUserID(req.Context(), viewerID))
	rec := httptest.NewRecorder()

	handler.ListRecentGlobalUserChats(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp listRecentGlobalUserChatsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Items) != 0 {
		t.Fatalf("expected empty items, got %d", len(resp.Items))
	}
}

func TestListRecentGlobalUserChatsReturnsRecentInterlocutorsWithoutChatToken(t *testing.T) {
	t.Parallel()

	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	bobID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	aliceID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	now := time.Now().UTC().Round(time.Second)

	handler := &ProjectHandler{
		globalUserChats: app.NewGlobalUserChatUseCase(
			stubGlobalUserDirectoryRepository{},
			&stubGlobalUserChatRepository{
				listRecentByUser: func(_ context.Context, gotUserID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
					if gotUserID != viewerID {
						t.Fatalf("unexpected viewer id: %s", gotUserID)
					}
					return []domain.RecentGlobalUserChat{
						{
							ChatID:         "chat-bob",
							UserID:         bobID,
							DisplayName:    "Bob",
							AvatarURL:      "/bob.png",
							Email:          "bob@example.com",
							LastActivityAt: now,
						},
						{
							ChatID:         "chat-bob-duplicate",
							UserID:         bobID,
							DisplayName:    "Bob Duplicate",
							LastActivityAt: now.Add(-time.Minute),
						},
						{
							ChatID:         "chat-alice",
							UserID:         aliceID,
							DisplayName:    "Alice",
							LastActivityAt: now.Add(-2 * time.Minute),
						},
					}, nil
				},
			},
			stubGlobalChatProvisioner{},
		),
	}

	req := httptest.NewRequest(http.MethodGet, "http://example.com/chats/user/recent", nil)
	req = req.WithContext(withRequestUserID(req.Context(), viewerID))
	rec := httptest.NewRecorder()

	handler.ListRecentGlobalUserChats(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp listRecentGlobalUserChatsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Items) != 2 {
		t.Fatalf("expected 2 deduplicated items, got %d", len(resp.Items))
	}
	if resp.Items[0].UserID != bobID.String() || resp.Items[0].ChatID != "chat-bob" {
		t.Fatalf("unexpected first recent item: %+v", resp.Items[0])
	}
	if resp.Items[1].UserID != aliceID.String() || resp.Items[1].ChatID != "chat-alice" {
		t.Fatalf("unexpected second recent item: %+v", resp.Items[1])
	}
	if !resp.Items[0].LastActivityAt.Equal(now) {
		t.Fatalf("expected first last_activity_at=%s actual=%s", now, resp.Items[0].LastActivityAt)
	}
}
