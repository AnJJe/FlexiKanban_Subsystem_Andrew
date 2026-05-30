package chatsync

import (
	"os"
	"strings"
)

// Mode defines how chat synchronization should run.
type Mode string

const (
	ModeKafka    Mode = "kafka"
	ModeMock     Mode = "mock"
	ModeDisabled Mode = "disabled"
)

// LoadMode reads CHAT_SYNC_MODE and returns the mode, the raw value, and whether it was recognized.
func LoadMode() (Mode, string, bool) {
	raw := strings.TrimSpace(os.Getenv("CHAT_SYNC_MODE"))
	if raw == "" {
		return ModeKafka, "", true
	}
	switch strings.ToLower(raw) {
	case "kafka", "on", "true", "1":
		return ModeKafka, raw, true
	case "mock":
		return ModeMock, raw, true
	case "off", "disabled", "disable", "none", "false", "0":
		return ModeDisabled, raw, true
	default:
		return ModeKafka, raw, false
	}
}
