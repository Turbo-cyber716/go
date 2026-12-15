package httpapi

import (
	"strings"
	"testing"
	"time"
)

func TestBuildICEServersUsesSTUNWhenTURNIsNotConfigured(t *testing.T) {
	servers, err := buildICEServers(nil, "", 7, time.Unix(1_800_000_000, 0), 35*time.Minute)
	if err != nil {
		t.Fatalf("buildICEServers returned an error: %v", err)
	}
	if len(servers) != 1 || len(servers[0].URLs) != 1 || servers[0].URLs[0] != "stun:stun.l.google.com:19302" {
		t.Fatalf("unexpected STUN-only configuration: %#v", servers)
	}
}

func TestBuildICEServersAddsAuthenticatedTURN(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	secret := "a-secret-that-is-at-least-32-characters-long"
	servers, err := buildICEServers([]string{
		" turn:turn.example.com:3478?transport=udp ",
		"turns:turn.example.com:5349?transport=tcp",
		"https://not-a-turn-server.example",
	}, secret, 42, now, 35*time.Minute)
	if err != nil {
		t.Fatalf("buildICEServers returned an error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected STUN and TURN entries, got %d", len(servers))
	}
	turn := servers[1]
	if len(turn.URLs) != 2 || turn.CredentialType != "password" {
		t.Fatalf("unexpected TURN server configuration: %#v", turn)
	}
	if !strings.HasSuffix(turn.Username, ":42") {
		t.Fatalf("TURN username does not identify the requester: %q", turn.Username)
	}
	if !verifyTURNRESTCredentials(secret, turn.Username, turn.Credential) {
		t.Fatal("generated TURN credentials did not verify")
	}
}

func TestBuildICEServersRejectsInvalidTURNConfiguration(t *testing.T) {
	validURL := []string{"turn:turn.example.com:3478"}
	if _, err := buildICEServers(validURL, "too-short", 1, time.Now(), 10*time.Minute); err == nil || err.Error() != "turn_not_configured" {
		t.Fatalf("expected turn_not_configured, got %v", err)
	}
	secret := "a-secret-that-is-at-least-32-characters-long"
	if _, err := buildICEServers([]string{"https://example.com"}, secret, 1, time.Now(), 10*time.Minute); err == nil || err.Error() != "turn_urls_invalid" {
		t.Fatalf("expected turn_urls_invalid, got %v", err)
	}
}
