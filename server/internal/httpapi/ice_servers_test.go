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
