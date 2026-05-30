package projectservice

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestValidateChatTokenSuccess(t *testing.T) {
	validator := &TokenValidator{
		url:           "http://project-service.test/validate",
		internalToken: "internal",
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost {
					t.Fatalf("input.method=%s output.request=method expected.method=POST actual.method=%s", req.Method, req.Method)
				}
				if req.Header.Get("X-Internal-Token") != "internal" {
					t.Fatalf("input.internalToken=internal output.request=header expected.X-Internal-Token=internal actual.X-Internal-Token=%s", req.Header.Get("X-Internal-Token"))
				}
				var payload validateChatTokenRequest
				if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
					t.Fatalf("input.body=token-request output.decode expected.error=nil actual.error=%v", err)
				}
				if payload.Token != "token" {
					t.Fatalf("input.token=' token ' output.request.token expected.token=token actual.token=%s", payload.Token)
				}
				if payload.Origin != "https://origin" {
					t.Fatalf("input.origin=https://origin output.request.origin expected.origin=https://origin actual.origin=%s", payload.Origin)
				}

				body := `{"user_id":"u1","chat_id":"c1","chat_type":"task","scope":"chat","safe_mode":true,"expires_at":"2026-01-01T00:00:00Z"}`
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			}),
		},
	}

	claims, err := validator.ValidateChatToken(context.Background(), " token ", "https://origin")
	if err != nil {
		t.Fatalf("input.token=' token ' output.claims=nil expected.error=nil actual.error=%v", err)
	}
	if claims == nil {
		t.Fatal("input.token=' token ' output.claims=nil expected.claims=not-nil actual.claims=nil")
	}
	if claims.UserID != "u1" {
		t.Fatalf("input.response.user_id=u1 output.claims.user_id expected.user_id=u1 actual.user_id=%s", claims.UserID)
	}
	if claims.ChatID != "c1" {
		t.Fatalf("input.response.chat_id=c1 output.claims.chat_id expected.chat_id=c1 actual.chat_id=%s", claims.ChatID)
	}
}

func TestValidateChatTokenStatusMapping(t *testing.T) {
	tests := []struct {
		status   int
		expected error
	}{
		{status: http.StatusUnauthorized, expected: ErrUnauthorized},
		{status: http.StatusForbidden, expected: ErrForbidden},
		{status: http.StatusNotFound, expected: ErrNotFound},
	}
	for _, item := range tests {
		validator := &TokenValidator{
			url: "http://project-service.test/validate",
			client: &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: item.status,
						Body:       io.NopCloser(strings.NewReader("")),
					}, nil
				}),
			},
		}
		_, err := validator.ValidateChatToken(context.Background(), "token", "")
		if err != item.expected {
			t.Fatalf("input.status=%d output.error=%v expected.error=%v actual.error=%v", item.status, err, item.expected, err)
		}
	}
}

func TestValidateChatTokenInputValidation(t *testing.T) {
	validator := NewTokenValidator("", "", time.Second)
	_, err := validator.ValidateChatToken(context.Background(), "token", "")
	if err != ErrBadRequest {
		t.Fatalf("input.url='' output.error=%v expected.error=%v actual.error=%v", err, ErrBadRequest, err)
	}
	validator = NewTokenValidator("http://localhost", "", time.Second)
	_, err = validator.ValidateChatToken(context.Background(), "", "")
	if err != ErrUnauthorized {
		t.Fatalf("input.token='' output.error=%v expected.error=%v actual.error=%v", err, ErrUnauthorized, err)
	}
}
