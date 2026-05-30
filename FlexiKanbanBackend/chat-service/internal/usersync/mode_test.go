package usersync

import "testing"

func TestLoadModePrefersChatSpecificEnvironment(t *testing.T) {
	t.Setenv("CHAT_USER_SYNC_MODE", "disabled")
	t.Setenv("USER_SYNC_MODE", "kafka")

	mode, raw, ok := LoadMode()
	if !ok {
		t.Fatal("expected mode to be recognized")
	}
	if mode != ModeDisabled {
		t.Fatalf("unexpected mode: %s", mode)
	}
	if raw != "disabled" {
		t.Fatalf("unexpected raw mode: %s", raw)
	}
}
