package httpapi

import "testing"

func TestRemoteCommandAllowlist(t *testing.T) {
	allowed := []string{"up", "down", "left", "right", "enter", "back", "home", "volume_up", "volume_down", "mute"}
	for _, command := range allowed {
		if !isAllowedRemoteCommand(command) { t.Errorf("expected %q to be allowed", command) }
	}
	for _, command := range []string{"", "reboot", "shell", "exec", "text:hello", "../"} {
		if isAllowedRemoteCommand(command) { t.Errorf("expected %q to be rejected", command) }
	}
}
