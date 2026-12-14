package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	UserID uint64 `json:"sub"`
	ExpiresAt int64 `json:"exp"`
}

func Issue(userID uint64, secret []byte, ttl time.Duration) (string, error) {
	if len(secret) < 32 { return "", errors.New("JWT secret must contain at least 32 bytes") }
	header, _ := json.Marshal(map[string]string{"alg":"HS256","typ":"JWT"})
	claims, _ := json.Marshal(Claims{UserID:userID, ExpiresAt:time.Now().Add(ttl).Unix()})
	unsigned := base64.RawURLEncoding.EncodeToString(header)+"."+base64.RawURLEncoding.EncodeToString(claims)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned+"."+base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func Verify(token string, secret []byte) (Claims, error) {
	var claims Claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 || len(secret) < 32 { return claims, errors.New("invalid token") }
	unsigned := parts[0]+"."+parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil { return claims, errors.New("invalid token") }
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	if !hmac.Equal(signature, mac.Sum(nil)) { return claims, errors.New("invalid token") }
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &claims) != nil || claims.UserID == 0 || claims.ExpiresAt < time.Now().Unix() {
		return Claims{}, errors.New("expired or invalid token")
	}
	return claims, nil
}
