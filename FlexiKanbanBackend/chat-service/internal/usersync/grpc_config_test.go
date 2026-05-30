package usersync

import (
	"testing"
	"time"
)

func TestLoadGRPCConfigPrefersChatSpecificEnvironment(t *testing.T) {
	t.Setenv("CHAT_USER_SYNC_GRPC_TARGET", "user-service-special:9191")
	t.Setenv("USER_SYNC_GRPC_TARGET", "user-service:9093")
	t.Setenv("CHAT_USER_SYNC_GRPC_REQUEST_TIMEOUT", "7s")
	t.Setenv("USER_SYNC_GRPC_REQUEST_TIMEOUT", "10s")
	t.Setenv("CHAT_USER_SYNC_GRPC_POLL_INTERVAL", "45s")
	t.Setenv("USER_SYNC_GRPC_POLL_INTERVAL", "30s")
	t.Setenv("CHAT_USER_SYNC_GRPC_FULL_SYNC_ON_START", "false")
	t.Setenv("USER_SYNC_GRPC_FULL_SYNC_ON_START", "true")

	cfg := LoadGRPCConfig()

	if cfg.Target != "user-service-special:9191" {
		t.Fatalf("unexpected target: %s", cfg.Target)
	}
	if cfg.RequestTimeout != 7*time.Second {
		t.Fatalf("unexpected request timeout: %s", cfg.RequestTimeout)
	}
	if cfg.PollInterval != 45*time.Second {
		t.Fatalf("unexpected poll interval: %s", cfg.PollInterval)
	}
	if cfg.FullSyncOnStart {
		t.Fatal("expected full sync on start to be disabled")
	}
}
