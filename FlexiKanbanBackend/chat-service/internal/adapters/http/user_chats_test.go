package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

func TestHandleSearchUserInterlocutors(t *testing.T) {
	viewerChatID := "11111111-1111-1111-1111-111111111111"
	interlocutorChatID := "33333333-3333-3333-3333-333333333333"
	interlocutorUserID := "22222222-2222-2222-2222-222222222222"

	svc := &chatServiceMock{
		searchResp: []domain.UserInterlocutor{
			{
				ChatID:      interlocutorChatID,
				UserID:      interlocutorUserID,
				DisplayName: "Alice",
				AvatarURL:   "/avatars/22222222-2222-2222-2222-222222222222/alice.png",
			},
		},
	}
	validator := &validatorMock{
		claims: &projectservice.TokenClaims{
			Scope:    "chat",
			ChatID:   viewerChatID,
			ChatType: "user",
			UserID:   "99999999-9999-9999-9999-999999999999",
		},
	}
	server := NewServer(Config{}, svc, validator, "chat-secret", nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user-chats/interlocutors?query=ali&limit=5", nil)
	req.Header.Set("X-Chat-Token", "token")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if svc.searchCalls != 1 {
		t.Fatal("expected one interlocutor search call")
	}
	if svc.lastSearchUserID != "99999999-9999-9999-9999-999999999999" {
		t.Fatalf("expected viewer id from token, got %s", svc.lastSearchUserID)
	}
	if svc.lastSearchQuery != "ali" || svc.lastSearchLimit != 5 {
		t.Fatalf("unexpected search args: query=%s limit=%d", svc.lastSearchQuery, svc.lastSearchLimit)
	}

	var resp listUserInterlocutorsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(resp.Items))
	}
	if resp.Items[0].DisplayName != "Alice" || resp.Items[0].ChatID != interlocutorChatID {
		t.Fatalf("unexpected interlocutor payload: %+v", resp.Items[0])
	}
	if !strings.Contains(resp.Items[0].AvatarURL, "/api/v1/chats/user/"+interlocutorChatID+"/avatars/") {
		t.Fatalf("expected proxied avatar url, got %s", resp.Items[0].AvatarURL)
	}
}

func TestHandleGetSelfInvite(t *testing.T) {
	chatID := "11111111-1111-1111-1111-111111111111"
	userID := "99999999-9999-9999-9999-999999999999"
	validator := &validatorMock{
		claims: &projectservice.TokenClaims{
			Scope:       "chat",
			ChatID:      chatID,
			ChatType:    "user",
			UserID:      userID,
			DisplayName: "Alice",
			AvatarURL:   "/avatars/99999999-9999-9999-9999-999999999999/alice.png",
		},
	}
	server := NewServer(Config{}, &chatServiceMock{}, validator, "chat-secret", nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/user-chats/self-invite", nil)
	req.Header.Set("X-Chat-Token", "token")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp selfInviteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.InviteLink != "/friends/invite?source=chat&user_id="+userID {
		t.Fatalf("unexpected invite link: %s", resp.InviteLink)
	}
	if resp.QRPayload != resp.InviteLink {
		t.Fatalf("expected qr payload to reuse invite link, got %s", resp.QRPayload)
	}
	if !strings.Contains(resp.AvatarURL, "/api/v1/chats/user/"+chatID+"/avatars/") {
		t.Fatalf("expected proxied avatar url, got %s", resp.AvatarURL)
	}
}

func TestHandlePostSelfInvite(t *testing.T) {
	chatID := "11111111-1111-1111-1111-111111111111"
	userID := "99999999-9999-9999-9999-999999999999"
	svc := &chatServiceMock{}
	validator := &validatorMock{
		claims: &projectservice.TokenClaims{
			Scope:       "chat",
			ChatID:      chatID,
			ChatType:    "user",
			UserID:      userID,
			DisplayName: "Alice",
			AvatarURL:   "/avatars/99999999-9999-9999-9999-999999999999/alice.png",
		},
	}
	server := NewServer(Config{}, svc, validator, "chat-secret", nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/user-chats/"+chatID+"/self-invite", nil)
	req.Header.Set("X-Chat-Token", "token")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	if svc.postCalls != 1 {
		t.Fatal("expected one post call")
	}
	if svc.lastPostedMessage.ChatID != chatID || svc.lastPostedMessage.ChatType != domain.ChatTypeUser {
		t.Fatalf("unexpected posted message identity: %+v", svc.lastPostedMessage)
	}
	if svc.lastPostedMessage.Content != "Friend invite from Alice" {
		t.Fatalf("unexpected invite message content: %s", svc.lastPostedMessage.Content)
	}
	if svc.lastPostedMessage.Attributes["message_kind"] != "friend_invite" {
		t.Fatalf("unexpected message kind: %s", svc.lastPostedMessage.Attributes["message_kind"])
	}
	if svc.lastPostedMessage.Attributes["friend_invite_link"] != "/friends/invite?source=chat&user_id="+userID {
		t.Fatalf("unexpected invite link attribute: %s", svc.lastPostedMessage.Attributes["friend_invite_link"])
	}
	if !strings.Contains(svc.lastPostedMessage.Attributes["friend_invite_avatar_url"], "/api/v1/chats/user/"+chatID+"/avatars/") {
		t.Fatalf("expected proxied avatar in attributes, got %s", svc.lastPostedMessage.Attributes["friend_invite_avatar_url"])
	}

	var resp messageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Attributes["friend_invite_qr_payload"] != "/friends/invite?source=chat&user_id="+userID {
		t.Fatalf("unexpected qr payload in response: %s", resp.Attributes["friend_invite_qr_payload"])
	}
}
