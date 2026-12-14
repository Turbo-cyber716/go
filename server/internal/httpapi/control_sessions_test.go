package httpapi

import (
	"regexp"
	"testing"
)

func TestNewSessionID(t *testing.T) {
	pattern := regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
	first, err := newSessionID()
	if err != nil { t.Fatalf("newSessionID returned error: %v", err) }
	if !pattern.MatchString(first) { t.Fatalf("session ID is not a UUID v4: %q", first) }
	second, err := newSessionID()
	if err != nil { t.Fatalf("newSessionID returned error: %v", err) }
	if first == second { t.Fatal("session IDs must be unique") }
}
