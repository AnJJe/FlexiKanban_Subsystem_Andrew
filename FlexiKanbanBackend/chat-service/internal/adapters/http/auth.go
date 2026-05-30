package http

import (
	"errors"
	"net/http"
	"strings"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

// authorizeInternal - проверяет внутренний токен.
func (s *Server) authorizeInternal(r *http.Request) bool {
	if s == nil {
		return false
	}
	if s.internalToken == "" {
		return true
	}
	return strings.TrimSpace(r.Header.Get("X-Internal-Token")) == s.internalToken
}

// authorizeChatRequest - проверяет доступ к чату по токену.
func (s *Server) authorizeChatRequest(r *http.Request, chatType domain.ChatType, chatID string) (*projectservice.TokenClaims, bool, int, error) {
	if s == nil {
		return nil, false, http.StatusInternalServerError, errors.New("server not ready")
	}
	// Внутренний токен обходит проверку данных токена.
	if s.authorizeInternal(r) {
		return nil, true, http.StatusOK, nil
	}
	claims, status, err := s.validateChatToken(r, chatType, chatID)
	return claims, false, status, err
}

// validateChatToken - обращается в сервис проектов и проверяет данные токена.
func (s *Server) validateChatToken(r *http.Request, chatType domain.ChatType, chatID string) (*projectservice.TokenClaims, int, error) {
	result := "error"
	defer func() {
		if s != nil && s.metrics != nil {
			s.metrics.ObserveTokenValidation(result)
		}
	}()

	if s == nil || s.validator == nil {
		result = "validator_unavailable"
		return nil, http.StatusForbidden, errors.New("token validator unavailable")
	}
	// Берем токен из строки запроса или заголовка.
	token := extractChatToken(r)
	if token == "" {
		result = "token_missing"
		return nil, http.StatusUnauthorized, errors.New("token required")
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	// Валидируем токен в сервисе проектов.
	claims, err := s.validator.ValidateChatToken(r.Context(), token, origin)
	if err != nil {
		switch {
		case errors.Is(err, projectservice.ErrUnauthorized):
			result = "unauthorized"
			return nil, http.StatusUnauthorized, err
		case errors.Is(err, projectservice.ErrForbidden):
			result = "forbidden"
			return nil, http.StatusForbidden, err
		case errors.Is(err, projectservice.ErrNotFound):
			result = "not_found"
			return nil, http.StatusNotFound, err
		default:
			result = "upstream_error"
			return nil, http.StatusInternalServerError, err
		}
	}
	if claims == nil || strings.TrimSpace(claims.Scope) != "chat" {
		result = "invalid_scope"
		return nil, http.StatusUnauthorized, errors.New("invalid token scope")
	}
	// Проверяем наличие минимальных данных.
	if strings.TrimSpace(claims.ChatID) == "" || strings.TrimSpace(claims.ChatType) == "" {
		result = "invalid_claims"
		return nil, http.StatusUnauthorized, errors.New("invalid token claims")
	}
	// Проверяем совпадение чата.
	if chatID != "" && claims.ChatID != "" && claims.ChatID != chatID {
		result = "chat_mismatch"
		return nil, http.StatusForbidden, errors.New("token chat mismatch")
	}
	// Проверяем совпадение типа.
	if chatType != "" && claims.ChatType != "" && !strings.EqualFold(claims.ChatType, string(chatType)) {
		result = "chat_type_mismatch"
		return nil, http.StatusForbidden, errors.New("token chat type mismatch")
	}
	result = "success"
	return claims, http.StatusOK, nil
}

func (s *Server) authorizeUserChatViewer(r *http.Request) (*projectservice.TokenClaims, int, error) {
	claims, status, err := s.validateChatToken(r, "", "")
	if err != nil {
		return nil, status, err
	}
	if claims == nil || strings.TrimSpace(claims.UserID) == "" {
		return nil, http.StatusUnauthorized, errors.New("invalid token")
	}
	if !strings.EqualFold(strings.TrimSpace(claims.ChatType), string(domain.ChatTypeUser)) {
		return nil, http.StatusForbidden, errors.New("user chat token required")
	}
	return claims, http.StatusOK, nil
}

// extractChatToken - извлекает чат-токен из строки запроса или заголовка.
func extractChatToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	if token := strings.TrimSpace(r.URL.Query().Get("token")); token != "" {
		return token
	}
	if token := strings.TrimSpace(r.Header.Get("X-Chat-Token")); token != "" {
		return token
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	return ""
}
