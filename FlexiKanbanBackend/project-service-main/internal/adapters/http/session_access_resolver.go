package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// AccessSessionValidator checks that a session-bound access token still points to a live server-side session.
type AccessSessionValidator interface {
	IsAccessSessionActive(ctx context.Context, userID uuid.UUID, sessionID uuid.UUID) (bool, error)
}

// UserServiceAccessSessionValidator validates session activity through user-service internal API.
type UserServiceAccessSessionValidator struct {
	endpoint      string
	internalToken string
	httpClient    *http.Client
}

// NewUserServiceAccessSessionValidator creates a validator; returns nil when config is incomplete.
func NewUserServiceAccessSessionValidator(baseURL, internalToken string, timeout time.Duration) *UserServiceAccessSessionValidator {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	token := strings.TrimSpace(internalToken)
	if base == "" || token == "" {
		return nil
	}
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &UserServiceAccessSessionValidator{
		endpoint:      base + "/api/users/internal/access-session",
		internalToken: token,
		httpClient:    &http.Client{Timeout: timeout},
	}
}

func (v *UserServiceAccessSessionValidator) IsAccessSessionActive(ctx context.Context, userID uuid.UUID, sessionID uuid.UUID) (bool, error) {
	if v == nil {
		return false, fmt.Errorf("access session validator is nil")
	}
	if userID == uuid.Nil || sessionID == uuid.Nil {
		return true, nil
	}

	requestURL, err := url.Parse(v.endpoint)
	if err != nil {
		return false, err
	}
	query := requestURL.Query()
	query.Set("userId", userID.String())
	query.Set("sessionId", sessionID.String())
	requestURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("X-Internal-Token", v.internalToken)

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("user-service access-session status %d", resp.StatusCode)
	}

	var payload struct {
		Active *bool `json:"active"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, err
	}
	if payload.Active == nil {
		return false, fmt.Errorf("active is missing in user-service response")
	}
	return *payload.Active, nil
}
