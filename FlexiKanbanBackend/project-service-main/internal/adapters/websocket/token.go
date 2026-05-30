package websocket

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	defaultTokenTTL = 60 * time.Second
	tokenSkew       = 5 * time.Second
	tokenVersion    = 1
)

var (
	ErrInvalidToken    = errors.New("invalid token")
	ErrTokenExpired    = errors.New("token expired")
	ErrTokenUsed       = errors.New("token already used")
	ErrTokenOrigin     = errors.New("token origin mismatch")
	ErrTokenScope      = errors.New("token scope mismatch")
	ErrTokenMalformed  = errors.New("token malformed")
	ErrTokenMissingKey = errors.New("token secret missing")
)

// Claims defines the websocket token payload.
type Claims struct {
	Version   int    `json:"v"`
	Subject   string `json:"sub"`
	SessionID string `json:"session_id,omitempty"`
	Scope     string `json:"scope"`
	SafeMode  bool   `json:"safe_mode,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	BoardID   string `json:"board_id,omitempty"`
	TaskID    string `json:"task_id,omitempty"`
	ChatID    string `json:"chat_id,omitempty"`
	ChatType  string `json:"chat_type,omitempty"`
	Origin    string `json:"origin,omitempty"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	TokenID   string `json:"jti"`
}

// TokenManager issues and validates websocket tokens.
type TokenManager struct {
	secret    []byte
	ttl       time.Duration
	singleUse bool
	mu        sync.Mutex
	used      map[string]int64
}

// NewTokenManager constructs a token manager.
func NewTokenManager(secret []byte, ttl time.Duration, singleUse bool) (*TokenManager, error) {
	if len(secret) == 0 {
		return nil, ErrTokenMissingKey
	}
	if ttl <= 0 {
		ttl = defaultTokenTTL
	}
	return &TokenManager{
		secret:    secret,
		ttl:       ttl,
		singleUse: singleUse,
		used:      make(map[string]int64),
	}, nil
}

// IssueProjectToken creates a short-lived token for project websocket access.
func (tm *TokenManager) IssueProjectToken(userID, projectID uuid.UUID, origin string) (string, time.Time, error) {
	return tm.IssueProjectTokenWithSession(userID, uuid.Nil, projectID, origin)
}

// IssueProjectTokenWithSession creates a short-lived token for project websocket access bound to a browser session.
func (tm *TokenManager) IssueProjectTokenWithSession(userID, sessionID, projectID uuid.UUID, origin string) (string, time.Time, error) {
	return tm.issueToken("project", userID, sessionID, projectID, uuid.Nil, uuid.Nil, "", "", false, origin)
}

// IssueBoardToken creates a short-lived token for board websocket access.
func (tm *TokenManager) IssueBoardToken(userID, projectID, boardID uuid.UUID, origin string) (string, time.Time, error) {
	return tm.IssueBoardTokenWithSession(userID, uuid.Nil, projectID, boardID, origin)
}

// IssueBoardTokenWithSession creates a short-lived token for board websocket access bound to a browser session.
func (tm *TokenManager) IssueBoardTokenWithSession(userID, sessionID, projectID, boardID uuid.UUID, origin string) (string, time.Time, error) {
	return tm.issueToken("board", userID, sessionID, projectID, boardID, uuid.Nil, "", "", false, origin)
}

// IssueChatToken creates a short-lived token for chat access.
func (tm *TokenManager) IssueChatToken(userID, projectID uuid.UUID, boardID, taskID *uuid.UUID, chatID, chatType string, safeMode bool, origin string) (string, time.Time, error) {
	return tm.IssueChatTokenWithSession(userID, uuid.Nil, projectID, boardID, taskID, chatID, chatType, safeMode, origin)
}

// IssueChatTokenWithSession creates a short-lived token for chat access bound to a browser session.
func (tm *TokenManager) IssueChatTokenWithSession(userID, sessionID, projectID uuid.UUID, boardID, taskID *uuid.UUID, chatID, chatType string, safeMode bool, origin string) (string, time.Time, error) {
	var bID uuid.UUID
	if boardID != nil {
		bID = *boardID
	}
	var tID uuid.UUID
	if taskID != nil {
		tID = *taskID
	}
	return tm.issueToken("chat", userID, sessionID, projectID, bID, tID, chatID, chatType, safeMode, origin)
}

// Validate checks token validity and optionally consumes it.
func (tm *TokenManager) Validate(rawToken string, origin string) (*Claims, error) {
	token := strings.TrimSpace(rawToken)
	if token == "" {
		return nil, ErrInvalidToken
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, ErrTokenMalformed
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrTokenMalformed
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrTokenMalformed
	}

	expected := sign(tm.secret, parts[0])
	if !hmac.Equal(sigBytes, expected) {
		return nil, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrTokenMalformed
	}
	if claims.Version != tokenVersion {
		return nil, ErrInvalidToken
	}

	now := time.Now().Unix()
	if claims.ExpiresAt > 0 && now > claims.ExpiresAt+int64(tokenSkew.Seconds()) {
		return nil, ErrTokenExpired
	}
	if claims.Origin != "" && origin != "" && !strings.EqualFold(claims.Origin, origin) {
		return nil, ErrTokenOrigin
	}

	if tm.singleUse {
		if claims.TokenID == "" {
			return nil, ErrInvalidToken
		}
		if err := tm.consume(claims.TokenID, claims.ExpiresAt); err != nil {
			return nil, err
		}
	}

	return &claims, nil
}

func (tm *TokenManager) issueToken(scope string, userID, sessionID, projectID, boardID, taskID uuid.UUID, chatID, chatType string, safeMode bool, origin string) (string, time.Time, error) {
	if tm == nil {
		return "", time.Time{}, ErrTokenMissingKey
	}
	if userID == uuid.Nil {
		return "", time.Time{}, ErrInvalidToken
	}
	if scope != "chat" && projectID == uuid.Nil {
		return "", time.Time{}, ErrInvalidToken
	}
	if scope == "chat" && (boardID != uuid.Nil || taskID != uuid.Nil) && projectID == uuid.Nil {
		return "", time.Time{}, ErrInvalidToken
	}
	now := time.Now()
	exp := now.Add(tm.ttl)
	jti, err := randomTokenID()
	if err != nil {
		return "", time.Time{}, err
	}
	claims := Claims{
		Version:   tokenVersion,
		Subject:   userID.String(),
		Scope:     scope,
		SafeMode:  safeMode,
		IssuedAt:  now.Unix(),
		ExpiresAt: exp.Unix(),
		TokenID:   jti,
		Origin:    strings.TrimSpace(origin),
	}
	if sessionID != uuid.Nil {
		claims.SessionID = sessionID.String()
	}
	if projectID != uuid.Nil {
		claims.ProjectID = projectID.String()
	}
	if boardID != uuid.Nil {
		claims.BoardID = boardID.String()
	}
	if taskID != uuid.Nil {
		claims.TaskID = taskID.String()
	}
	if chatID != "" {
		claims.ChatID = chatID
	}
	if chatType != "" {
		claims.ChatType = chatType
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", time.Time{}, err
	}
	payloadEnc := base64.RawURLEncoding.EncodeToString(payload)
	sig := sign(tm.secret, payloadEnc)
	token := fmt.Sprintf("%s.%s", payloadEnc, base64.RawURLEncoding.EncodeToString(sig))
	return token, exp, nil
}

func (tm *TokenManager) consume(tokenID string, exp int64) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	now := time.Now().Unix()
	tm.cleanupLocked(now)
	if prev, ok := tm.used[tokenID]; ok {
		if prev >= now {
			return ErrTokenUsed
		}
	}
	tm.used[tokenID] = exp
	return nil
}

func (tm *TokenManager) cleanupLocked(now int64) {
	for key, exp := range tm.used {
		if exp > 0 && exp < now {
			delete(tm.used, key)
		}
	}
}

func sign(secret []byte, payload string) []byte {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func randomTokenID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
