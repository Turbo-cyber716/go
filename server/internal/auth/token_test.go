package auth

import (
	"strings"
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	secret := []byte(strings.Repeat("s", 32))
	token, err := Issue(42, secret, time.Minute)
	if err != nil { t.Fatal(err) }
	claims, err := Verify(token, secret)
	if err != nil { t.Fatal(err) }
	if claims.UserID != 42 { t.Fatalf("user id = %d, want 42", claims.UserID) }
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	token, err := Issue(7, []byte(strings.Repeat("a", 32)), time.Minute)
	if err != nil { t.Fatal(err) }
	if _, err := Verify(token, []byte(strings.Repeat("b", 32))); err == nil {
		t.Fatal("expected signature verification failure")
	}
}

func TestIssueRequiresLongSecret(t *testing.T) {
	if _, err := Issue(1, []byte("short"), time.Minute); err == nil {
		t.Fatal("expected short secret to be rejected")
	}
}
