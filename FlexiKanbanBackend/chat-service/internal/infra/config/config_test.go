package config

import (
	"testing"
	"time"
)

func TestLoadRequiresCriticalEnv(t *testing.T) {
	t.Setenv("CHAT_PROJECT_VALIDATE_URL", "")
	t.Setenv("CHAT_PROJECT_INTERNAL_TOKEN", "")
	t.Setenv("CHAT_INTERNAL_TOKEN", "")
	_, err := Load()
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestLoadWithRequiredEnvUsesDefaults(t *testing.T) {
	t.Setenv("CHAT_PROJECT_VALIDATE_URL", "http://project/validate")
	t.Setenv("CHAT_PROJECT_INTERNAL_TOKEN", "int-token")
	t.Setenv("CHAT_INTERNAL_TOKEN", "chat-token")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Address != ":8086" {
		t.Fatal("expected default http addr")
	}
	if cfg.GRPC.Address != ":9095" {
		t.Fatal("expected default grpc addr")
	}
	if cfg.ProjectService.ValidateURL != "http://project/validate" {
		t.Fatal("expected validate url from env")
	}
	if cfg.ProjectService.BaseURL != "http://project" {
		t.Fatal("expected derived project base url")
	}
	if cfg.WS.SafeModeRefreshInterval != 3*time.Second {
		t.Fatal("expected default ws safe-mode refresh interval")
	}
	if cfg.UserService.BaseURL != "http://user-service:8080" {
		t.Fatal("expected default user-service base url")
	}
	if cfg.HTTP.UserFriendInviteBaseURL != "/friends/invite" {
		t.Fatal("expected default friend invite base url")
	}
	if cfg.Internal.Token != "chat-token" {
		t.Fatal("expected internal token from env")
	}
}

func TestLoadFallsBackForInvalidNumbers(t *testing.T) {
	t.Setenv("CHAT_PROJECT_VALIDATE_URL", "http://project/validate")
	t.Setenv("CHAT_PROJECT_INTERNAL_TOKEN", "int-token")
	t.Setenv("CHAT_INTERNAL_TOKEN", "chat-token")
	t.Setenv("CHAT_WS_RATE_LIMIT", "bad")
	t.Setenv("CHAT_ATTACHMENTS_MAX_FILE_SIZE_BYTES", "bad")
	t.Setenv("CHAT_MODERATION_SAFE_WAIT_TIMEOUT", "bad")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WS.RateLimitPerSec != 10 {
		t.Fatal("expected fallback ws rate limit")
	}
	if cfg.Attachments.MaxFileSizeBytes != 8388608 {
		t.Fatal("expected fallback max file size")
	}
	if cfg.Moderation.WaitTimeout != 3*time.Second {
		t.Fatal("expected fallback moderation wait timeout")
	}
}
