package projectservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var (
	// ErrUnauthorized - ошибка авторизации.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden - ошибка запрета доступа.
	ErrForbidden = errors.New("forbidden")
	// ErrNotFound - ошибка отсутствия ресурса.
	ErrNotFound = errors.New("not found")
	// ErrBadRequest - ошибка некорректного запроса.
	ErrBadRequest = errors.New("bad request")
)

// TokenClaims - результат проверки чат-токена.
type TokenClaims struct {
	// UserID - идентификатор пользователя.
	UserID string
	// ProjectID - идентификатор проекта.
	ProjectID string
	// BoardID - идентификатор доски.
	BoardID string
	// TaskID - идентификатор задачи.
	TaskID string
	// ChatID - идентификатор чата.
	ChatID string
	// ChatType - тип чата.
	ChatType string
	// Scope - область действия токена.
	Scope string
	// SafeMode - флаг цензурного режима пользователя.
	SafeMode bool
	// DisplayName - актуальное имя пользователя из project-service.
	DisplayName string
	// AvatarURL - актуальный avatar_url пользователя из project-service.
	AvatarURL string
	// ExpiresAt - время истечения.
	ExpiresAt time.Time
}

// TokenValidator - клиент для валидации токена в сервисе проектов.
type TokenValidator struct {
	// url - эндпоинт для валидации токена.
	url string
	// internalToken - внутренний токен для аутентификации.
	internalToken string
	// client - HTTP клиент.
	client *http.Client
}

// NewTokenValidator - создает валидатор для сервиса проектов.
func NewTokenValidator(url string, internalToken string, timeout time.Duration) *TokenValidator {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &TokenValidator{
		url:           strings.TrimSpace(url),
		internalToken: strings.TrimSpace(internalToken),
		client:        &http.Client{Timeout: timeout},
	}
}

// ValidateChatToken - валидирует чат-токен и возвращает данные.
func (v *TokenValidator) ValidateChatToken(ctx context.Context, token string, origin string) (*TokenClaims, error) {
	if v == nil || v.url == "" {
		return nil, ErrBadRequest
	}
	raw := strings.TrimSpace(token)
	if raw == "" {
		return nil, ErrUnauthorized
	}
	reqBody, err := json.Marshal(validateChatTokenRequest{
		Token:  raw,
		Origin: strings.TrimSpace(origin),
	})
	if err != nil {
		return nil, err
	}
	// Запрос в сервис проектов.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if v.internalToken != "" {
		req.Header.Set("X-Internal-Token", v.internalToken)
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// продолжаем
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusForbidden:
		return nil, ErrForbidden
	case http.StatusNotFound:
		return nil, ErrNotFound
	default:
		return nil, fmt.Errorf("token validation failed: status %d", resp.StatusCode)
	}

	// Декодируем ответ.
	var payload validateChatTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return &TokenClaims{
		UserID:      strings.TrimSpace(payload.UserID),
		ProjectID:   strings.TrimSpace(payload.ProjectID),
		BoardID:     strings.TrimSpace(payload.BoardID),
		TaskID:      strings.TrimSpace(payload.TaskID),
		ChatID:      strings.TrimSpace(payload.ChatID),
		ChatType:    strings.TrimSpace(payload.ChatType),
		DisplayName: strings.TrimSpace(payload.DisplayName),
		AvatarURL:   strings.TrimSpace(payload.AvatarURL),
		SafeMode:    payload.SafeMode,
		Scope:       strings.TrimSpace(payload.Scope),
		ExpiresAt:   payload.ExpiresAt,
	}, nil
}

// validateChatTokenRequest - формат запроса для валидации.
type validateChatTokenRequest struct {
	Token  string `json:"token"`
	Origin string `json:"origin,omitempty"`
}

// validateChatTokenResponse - формат ответа с данными токена.
type validateChatTokenResponse struct {
	UserID      string    `json:"user_id"`
	ProjectID   string    `json:"project_id"`
	BoardID     string    `json:"board_id,omitempty"`
	TaskID      string    `json:"task_id,omitempty"`
	ChatID      string    `json:"chat_id,omitempty"`
	ChatType    string    `json:"chat_type,omitempty"`
	DisplayName string    `json:"display_name,omitempty"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	SafeMode    bool      `json:"safe_mode"`
	Scope       string    `json:"scope"`
	ExpiresAt   time.Time `json:"expires_at"`
}
