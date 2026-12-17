package httpapi

import (
	"encoding/json"
	"testing"
)

func TestRemoteCommandAllowlist(t *testing.T) {
	allowed := []string{"up", "down", "left", "right", "enter", "back", "home", "volume_up", "volume_down", "mute"}
	for _, command := range allowed {
		if !isAllowedRemoteCommand(command) {
			t.Errorf("expected %q to be allowed", command)
		}
	}
	for _, command := range []string{"", "reboot", "shell", "exec", "text:hello", "../"} {
		if isAllowedRemoteCommand(command) {
			t.Errorf("expected %q to be rejected", command)
		}
	}
}

func TestRemoteCommandCarriesControlSessionID(t *testing.T) {
	message := remoteCommand{
		ID: "command-1", Type: "remote.command",
		SessionID: "session-1", Command: "up",
	}
	payload, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("marshal remote command: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal remote command: %v", err)
	}
	if decoded["session_id"] != "session-1" {
		t.Fatalf("expected session_id to be carried, got %v", decoded["session_id"])
	}
}
