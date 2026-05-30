package usersync

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// GRPCConfig controls one-shot bootstrap synchronization from user-service.
type GRPCConfig struct {
	Target          string
	RequestTimeout  time.Duration
	PollInterval    time.Duration
	FullSyncOnStart bool
}

// LoadGRPCConfig reads chat-service specific gRPC sync settings with fallback to shared variables.
func LoadGRPCConfig() GRPCConfig {
	return GRPCConfig{
		Target:          firstNonEmpty(os.Getenv("CHAT_USER_SYNC_GRPC_TARGET"), os.Getenv("USER_SYNC_GRPC_TARGET"), "user-service:9093"),
		RequestTimeout:  parseDurationEnv("CHAT_USER_SYNC_GRPC_REQUEST_TIMEOUT", "USER_SYNC_GRPC_REQUEST_TIMEOUT", 10*time.Second),
		PollInterval:    parseDurationEnv("CHAT_USER_SYNC_GRPC_POLL_INTERVAL", "USER_SYNC_GRPC_POLL_INTERVAL", 30*time.Second),
		FullSyncOnStart: parseBoolEnv("CHAT_USER_SYNC_GRPC_FULL_SYNC_ON_START", "USER_SYNC_GRPC_FULL_SYNC_ON_START", true),
	}
}

func parseDurationEnv(primaryKey, fallbackKey string, fallback time.Duration) time.Duration {
	raw := firstNonEmpty(os.Getenv(primaryKey), os.Getenv(fallbackKey))
	if raw == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return parsed
}

func parseBoolEnv(primaryKey, fallbackKey string, fallback bool) bool {
	raw := firstNonEmpty(os.Getenv(primaryKey), os.Getenv(fallbackKey))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return parsed
}
