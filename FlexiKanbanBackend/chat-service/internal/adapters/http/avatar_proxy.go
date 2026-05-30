package http

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	nethttp "net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/go-chi/chi/v5"
)

var (
	userAvatarPathPattern    = regexp.MustCompile(`^/avatars/[0-9a-fA-F-]{36}/[A-Za-z0-9][A-Za-z0-9._-]{0,255}$`)
	projectAvatarPathPattern = regexp.MustCompile(`^/projects/[0-9a-fA-F-]{36}/avatar$`)
)

func (s *Server) decorateChatForClient(chat domain.Chat) domain.Chat {
	if s == nil {
		return chat
	}
	out := chat
	out.AvatarURL = s.proxyAvatarURL(chat.Type, chat.ID, chat.AvatarURL)
	if len(chat.Members) == 0 {
		return out
	}
	out.Members = make([]domain.Member, 0, len(chat.Members))
	for _, member := range chat.Members {
		mapped := member
		mapped.AvatarURL = s.proxyAvatarURL(chat.Type, chat.ID, member.AvatarURL)
		out.Members = append(out.Members, mapped)
	}
	return out
}

func (s *Server) decorateMessageForClient(msg domain.Message) domain.Message {
	if s == nil {
		return msg
	}
	out := msg
	out.Sender.AvatarURL = s.proxyAvatarURL(msg.ChatType, msg.ChatID, msg.Sender.AvatarURL)
	return out
}

func (s *Server) decorateUserInterlocutorForClient(item domain.UserInterlocutor) domain.UserInterlocutor {
	if s == nil {
		return item
	}
	out := item
	out.AvatarURL = s.proxyAvatarURL(domain.ChatTypeUser, item.ChatID, item.AvatarURL)
	return out
}

func (s *Server) proxyAvatarURL(chatType domain.ChatType, chatID, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "/api/v1/chats/") {
		return trimmed
	}
	normalized := s.normalizeAvatarPath(trimmed)
	if normalized == "" {
		return ""
	}
	payload := base64.RawURLEncoding.EncodeToString([]byte(normalized))
	signature := s.signAvatarPayload(payload)
	return fmt.Sprintf("/api/v1/chats/%s/%s/avatars/%s/%s", chatType, url.PathEscape(chatID), signature, payload)
}

func (s *Server) signAvatarPayload(payload string) string {
	mac := hmac.New(sha256.New, []byte(strings.TrimSpace(s.internalToken)))
	_, _ = io.WriteString(mac, payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Server) avatarSignatureValid(signature, payload string) bool {
	expected := s.signAvatarPayload(payload)
	return hmac.Equal([]byte(strings.TrimSpace(signature)), []byte(expected))
}

func (s *Server) normalizeAvatarPath(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		parsed, err := url.Parse(trimmed)
		if err != nil || parsed == nil || parsed.Host == "" || !s.isTrustedAvatarHost(parsed.Host) {
			return ""
		}
		trimmed = parsed.Path
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(trimmed, "/"))
	switch {
	case userAvatarPathPattern.MatchString(cleaned):
		return cleaned
	case projectAvatarPathPattern.MatchString(cleaned):
		return cleaned
	default:
		return ""
	}
}

func (s *Server) isTrustedAvatarHost(host string) bool {
	trimmedHost := strings.TrimSpace(host)
	if trimmedHost == "" {
		return false
	}
	return trimmedHost == hostFromBaseURL(s.userServiceBaseURL) || trimmedHost == hostFromBaseURL(s.projectServiceBaseURL)
}

func hostFromBaseURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed == nil {
		return ""
	}
	return strings.TrimSpace(parsed.Host)
}

func (s *Server) handleDownloadAvatar(w nethttp.ResponseWriter, r *nethttp.Request) {
	chatType, chatID, err := parseChatPath(r)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	signature := strings.TrimSpace(chi.URLParam(r, "signature"))
	payload := strings.TrimSpace(chi.URLParam(r, "payload"))
	if payload == "" || signature == "" || !s.avatarSignatureValid(signature, payload) {
		httpError(w, nethttp.StatusNotFound, "avatar not found")
		return
	}

	decoded, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		httpError(w, nethttp.StatusNotFound, "avatar not found")
		return
	}
	avatarPath := s.normalizeAvatarPath(string(decoded))
	if avatarPath == "" {
		httpError(w, nethttp.StatusNotFound, "avatar not found")
		return
	}

	claims := s.optionalAvatarClaims(r, chatType, chatID)
	upstreamResp, err := s.fetchAvatarUpstream(r.Context(), avatarPath, claims)
	if err != nil {
		httpError(w, nethttp.StatusBadGateway, "failed to fetch avatar")
		return
	}
	defer upstreamResp.Body.Close()

	switch upstreamResp.StatusCode {
	case nethttp.StatusOK:
	case nethttp.StatusNotFound, nethttp.StatusUnauthorized, nethttp.StatusForbidden:
		httpError(w, nethttp.StatusNotFound, "avatar not found")
		return
	default:
		httpError(w, nethttp.StatusBadGateway, "failed to fetch avatar")
		return
	}

	contentType := strings.TrimSpace(upstreamResp.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	if etag := strings.TrimSpace(upstreamResp.Header.Get("ETag")); etag != "" {
		w.Header().Set("ETag", etag)
	}
	if lastModified := strings.TrimSpace(upstreamResp.Header.Get("Last-Modified")); lastModified != "" {
		w.Header().Set("Last-Modified", lastModified)
	}
	w.WriteHeader(nethttp.StatusOK)
	_, _ = io.Copy(w, upstreamResp.Body)
}

func (s *Server) optionalAvatarClaims(r *nethttp.Request, chatType domain.ChatType, chatID string) *projectservice.TokenClaims {
	if s == nil || r == nil {
		return nil
	}
	if s.authorizeInternal(r) {
		return nil
	}
	if strings.TrimSpace(extractChatToken(r)) == "" {
		return nil
	}
	claims, _, _, err := s.authorizeChatRequest(r, chatType, chatID)
	if err != nil {
		if s.log != nil {
			s.log.Debug().Err(err).Str("chat_id", chatID).Str("chat_type", string(chatType)).Msg("avatar proxy: ignoring invalid optional token")
		}
		return nil
	}
	return claims
}

func (s *Server) fetchAvatarUpstream(ctx context.Context, avatarPath string, claims *projectservice.TokenClaims) (*nethttp.Response, error) {
	upstreamURL, err := s.avatarUpstreamURL(avatarPath)
	if err != nil {
		return nil, err
	}
	if s == nil || s.upstreamClient == nil {
		return nil, errors.New("upstream client unavailable")
	}
	req, err := nethttp.NewRequestWithContext(ctx, nethttp.MethodGet, upstreamURL, nil)
	if err != nil {
		return nil, err
	}
	if projectAvatarPathPattern.MatchString(avatarPath) {
		if token := strings.TrimSpace(s.projectServiceInternalToken); token != "" {
			req.Header.Set("X-Internal-Token", token)
		}
		if claims != nil && strings.TrimSpace(claims.UserID) != "" {
			req.Header.Set("X-User-Id", strings.TrimSpace(claims.UserID))
		}
	}
	return s.upstreamClient.Do(req)
}

func (s *Server) avatarUpstreamURL(avatarPath string) (string, error) {
	switch {
	case userAvatarPathPattern.MatchString(avatarPath):
		base := strings.TrimRight(strings.TrimSpace(s.userServiceBaseURL), "/")
		if base == "" {
			return "", errors.New("user-service base url is not configured")
		}
		return base + avatarPath, nil
	case projectAvatarPathPattern.MatchString(avatarPath):
		base := strings.TrimRight(strings.TrimSpace(s.projectServiceBaseURL), "/")
		if base == "" {
			return "", errors.New("project-service base url is not configured")
		}
		return base + avatarPath, nil
	default:
		return "", errors.New("unsupported avatar path")
	}
}
