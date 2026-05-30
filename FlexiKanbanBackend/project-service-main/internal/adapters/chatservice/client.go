package chatservice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// Client is an HTTP client for chat-service internal endpoints.
type Client struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
}

// NewClient creates a new chat-service client.
func NewClient(baseURL string, internalToken string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	trimmedBaseURL := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmedBaseURL == "" {
		return nil
	}
	return &Client{
		baseURL:       trimmedBaseURL,
		internalToken: strings.TrimSpace(internalToken),
		httpClient:    &http.Client{Timeout: timeout},
	}
}

type createChatRequest struct {
	ID               string            `json:"id,omitempty"`
	Type             string            `json:"type"`
	ExternalParentID string            `json:"external_parent_id"`
	Title            string            `json:"title"`
	AvatarURL        string            `json:"avatar_url,omitempty"`
	Members          []memberPayload   `json:"members,omitempty"`
	Extra            map[string]string `json:"extra,omitempty"`
}

type memberPayload struct {
	UserID      string `json:"user_id"`
	Role        string `json:"role"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
}

// CreateChat creates a chat in chat-service.
func (c *Client) CreateChat(ctx context.Context, input ports.CreateChatInput) error {
	if c == nil || c.baseURL == "" {
		return domain.ErrInternal
	}
	if strings.TrimSpace(input.ChatID) == "" {
		return domain.ErrInvalidChatID
	}
	if err := input.ChatType.Validate(); err != nil {
		return err
	}

	reqBody, err := json.Marshal(createChatRequest{
		ID:               strings.TrimSpace(input.ChatID),
		Type:             string(input.ChatType),
		ExternalParentID: strings.TrimSpace(input.ExternalParentID),
		Title:            strings.TrimSpace(input.Title),
		AvatarURL:        strings.TrimSpace(input.AvatarURL),
		Members:          toHTTPMembers(input.Members),
		Extra:            mergeCreateChatExtra(input.Extra),
	})
	if err != nil {
		return fmt.Errorf("marshal create chat request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/chats", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("build create chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.internalToken != "" {
		req.Header.Set("X-Internal-Token", c.internalToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("create chat request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return nil
	case http.StatusBadRequest:
		return domain.ErrInvalidInput
	case http.StatusForbidden:
		return domain.ErrForbidden
	case http.StatusConflict:
		return domain.ErrAlreadyExists
	default:
		return fmt.Errorf("create chat failed: status %d", resp.StatusCode)
	}
}

func toHTTPMembers(members []ports.ChatMemberInput) []memberPayload {
	if len(members) == 0 {
		return nil
	}
	out := make([]memberPayload, 0, len(members))
	for _, member := range members {
		out = append(out, memberPayload{
			UserID:      strings.TrimSpace(member.UserID),
			Role:        strings.TrimSpace(member.Role),
			DisplayName: strings.TrimSpace(member.DisplayName),
			AvatarURL:   strings.TrimSpace(member.AvatarURL),
		})
	}
	return out
}

func mergeCreateChatExtra(extra map[string]string) map[string]string {
	merged := map[string]string{
		"source_service": "project-service",
		"provision_mode": "auto",
	}
	for key, value := range extra {
		trimmedKey := strings.TrimSpace(key)
		if trimmedKey == "" {
			continue
		}
		merged[trimmedKey] = strings.TrimSpace(value)
	}
	return merged
}
