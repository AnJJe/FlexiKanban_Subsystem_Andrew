package http

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

const (
	testChatID        = "chat-1"
	testChatType      = domain.ChatTypeTask
	testUserAvatar    = "/avatars/550e8400-e29b-41d4-a716-446655440000/avatar.png"
	testProjectAvatar = "/projects/660e8400-e29b-41d4-a716-446655440000/avatar"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDecorateForClientRewritesAvatarURLs(t *testing.T) {
	server := NewServer(Config{}, &chatServiceMock{}, nil, "chat-secret", nil, nil)

	chat := domain.Chat{
		ID:        testChatID,
		Type:      testChatType,
		AvatarURL: testProjectAvatar,
		Members: []domain.Member{
			{UserID: "user-1", AvatarURL: testUserAvatar},
		},
	}
	decoratedChat := server.decorateChatForClient(chat)
	if decoratedChat.AvatarURL == testProjectAvatar || !strings.HasPrefix(decoratedChat.AvatarURL, "/api/v1/chats/task/chat-1/avatars/") {
		t.Fatal("expected chat avatar to be rewritten to proxy url")
	}
	if decoratedChat.Members[0].AvatarURL == testUserAvatar || !strings.HasPrefix(decoratedChat.Members[0].AvatarURL, "/api/v1/chats/task/chat-1/avatars/") {
		t.Fatal("expected member avatar to be rewritten to proxy url")
	}

	msg := domain.Message{
		ChatID:   testChatID,
		ChatType: testChatType,
		Sender: domain.MessageSender{
			UserID:    "user-1",
			AvatarURL: testUserAvatar,
		},
	}
	decoratedMsg := server.decorateMessageForClient(msg)
	if decoratedMsg.Sender.AvatarURL == testUserAvatar || !strings.HasPrefix(decoratedMsg.Sender.AvatarURL, "/api/v1/chats/task/chat-1/avatars/") {
		t.Fatal("expected sender avatar to be rewritten to proxy url")
	}
}

func TestHandleDownloadAvatarProxyUserAvatar(t *testing.T) {
	server := NewServer(Config{
		UserServiceBaseURL: "http://user-service:8080",
	}, &chatServiceMock{}, nil, "chat-secret", nil, nil)
	server.upstreamClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != testUserAvatar {
			t.Fatalf("unexpected upstream path: %s", r.URL.Path)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"image/png"}},
			Body:       io.NopCloser(strings.NewReader("png-bytes")),
		}, nil
	})}

	req := httptest.NewRequest(http.MethodGet, server.proxyAvatarURL(testChatType, testChatID, testUserAvatar), nil)
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "image/png" {
		t.Fatal("expected image/png content type")
	}
	if body := rec.Body.String(); body != "png-bytes" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestHandleDownloadAvatarProxyProjectAvatarForwardsIdentity(t *testing.T) {
	var gotInternalToken string
	var gotUserID string
	server := NewServer(Config{
		ProjectServiceBaseURL:       "http://project-service:8082",
		ProjectServiceInternalToken: "project-internal",
	}, &chatServiceMock{}, &validatorMock{
		claims: &projectservice.TokenClaims{
			Scope:    "chat",
			ChatID:   testChatID,
			ChatType: string(testChatType),
			UserID:   "user-9",
		},
	}, "chat-secret", nil, nil)
	server.upstreamClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotInternalToken = r.Header.Get("X-Internal-Token")
		gotUserID = r.Header.Get("X-User-Id")
		if r.URL.Path != testProjectAvatar {
			t.Fatalf("unexpected upstream path: %s", r.URL.Path)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"image/webp"}},
			Body:       io.NopCloser(strings.NewReader("project-avatar")),
		}, nil
	})}

	req := httptest.NewRequest(http.MethodGet, server.proxyAvatarURL(testChatType, testChatID, testProjectAvatar), nil)
	req.Header.Set("X-Chat-Token", "token")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if gotInternalToken != "project-internal" {
		t.Fatalf("expected forwarded internal token, got %q", gotInternalToken)
	}
	if gotUserID != "user-9" {
		t.Fatalf("expected forwarded user id, got %q", gotUserID)
	}
}

func TestHandleDownloadAvatarRejectsTamperedSignature(t *testing.T) {
	server := NewServer(Config{
		UserServiceBaseURL: "http://user-service:8080",
	}, &chatServiceMock{}, &validatorMock{
		claims: &projectservice.TokenClaims{
			Scope:    "chat",
			ChatID:   testChatID,
			ChatType: string(testChatType),
			UserID:   "user-1",
		},
	}, "chat-secret", nil, nil)

	proxied := server.proxyAvatarURL(testChatType, testChatID, testUserAvatar)
	parts := strings.Split(proxied, "/")
	parts[len(parts)-2] = "bad-signature"
	tampered := strings.Join(parts, "/")
	req := httptest.NewRequest(http.MethodGet, tampered, nil)
	req.Header.Set("X-Chat-Token", "token")
	rec := httptest.NewRecorder()

	server.srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
