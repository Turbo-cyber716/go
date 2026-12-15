package httpapi

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTURNRESTCredentials(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	username, credential := turnRESTCredentials("a-secret-that-is-at-least-32-characters-long", 42, now, 10*time.Minute)
	parts := strings.Split(username, ":")
	if len(parts) != 2 || parts[1] != "42" {
		t.Fatalf("unexpected TURN username: %q", username)
	}
	expiresAt, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || expiresAt != now.Add(10*time.Minute).Unix() {
		t.Fatalf("unexpected TURN credential expiry: %q", parts[0])
	}
	if !verifyTURNRESTCredentials("a-secret-that-is-at-least-32-characters-long", username, credential) {
		t.Fatal("generated TURN credential did not verify")
	}
	if verifyTURNRESTCredentials("a-different-secret-that-is-long-enough", username, credential) {
		t.Fatal("credential unexpectedly verified with another secret")
	}
	if verifyTURNRESTCredentials("a-secret-that-is-at-least-32-characters-long", username+":tampered", credential) {
		t.Fatal("credential unexpectedly verified for a modified username")
	}
}

func TestValidTURNURL(t *testing.T) {
	valid := []string{
		"turn:turn.example.com:3478?transport=udp",
		"turn:turn.example.com:3478?transport=tcp",
		"turns:turn.example.com:5349?transport=tcp",
		"turn:[2001:db8::10]:3478",
	}
	for _, value := range valid {
		if !validTURNURL(value) {
			t.Errorf("expected TURN URL to be valid: %q", value)
		}
	}

	invalid := []string{
		"",
		"stun:stun.example.com:3478",
		"turn:turn.example.com",
		"turn:turn.example.com:0",
		"turn:turn.example.com:70000",
		"turn:turn.example.com:abc",
		"turn:turn.example.com:3478?transport=ws",
		"turn:turn.example.com:3478?transport=udp&unsafe=1",
		"turn://turn.example.com:3478",
		"turn:user@turn.example.com:3478",
		"turn:turn.example.com\x09:3478",
		"turn:turn.example.com:3478?transport=",
		"turns:turn.example.com:5349?transport=udp",
	}
	for _, value := range invalid {
		if validTURNURL(value) {
			t.Errorf("expected TURN URL to be rejected: %q", value)
		}
	}
}

func TestBuildICEServers(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	servers, err := buildICEServers(nil, "", 7, now, 35*time.Minute)
	if err != nil || len(servers) != 1 || servers[0].URLs[0] != "stun:stun.l.google.com:19302" {
		t.Fatalf("expected STUN-only config, got %#v, err=%v", servers, err)
	}

	servers, err = buildICEServers([]string{"turn:relay.example.com:3478?transport=udp"}, "a-secret-that-is-at-least-32-characters-long", 7, now, 35*time.Minute)
	if err != nil || len(servers) != 2 || servers[1].Username == "" || servers[1].Credential == "" {
		t.Fatalf("expected STUN and authenticated TURN config, got %#v, err=%v", servers, err)
	}

	if _, err = buildICEServers([]string{"turn:relay.example.com:3478", "not-a-turn-uri"}, "a-secret-that-is-at-least-32-characters-long", 7, now, 35*time.Minute); err == nil {
		t.Fatal("expected malformed TURN configuration to fail instead of being silently ignored")
	}
	if _, err = buildICEServers([]string{"turn:relay.example.com:3478"}, "short", 7, now, 35*time.Minute); err == nil {
		t.Fatal("expected weak TURN shared secret to be rejected")
	}
}
