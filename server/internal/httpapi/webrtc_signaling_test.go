package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidSignalPayload(t *testing.T) {
	tests := []struct {
		name string
		raw  json.RawMessage
		want bool
	}{
		{name: "offer object", raw: json.RawMessage(`{"type":"offer","sdp":"v=0"}`), want: true},
		{name: "candidate object", raw: json.RawMessage(`{"candidate":"candidate:1","sdpMid":"0"}`), want: true},
		{name: "array rejected", raw: json.RawMessage(`[{"candidate":"x"}]`), want: false},
		{name: "scalar rejected", raw: json.RawMessage(`"offer"`), want: false},
		{name: "malformed rejected", raw: json.RawMessage(`{"sdp":}`), want: false},
		{name: "empty rejected", raw: nil, want: false},
		{name: "oversized rejected", raw: json.RawMessage("{" + strings.Repeat(" ", maxWebRTCSignalBytes) + "}"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validSignalPayload(tt.raw); got != tt.want {
				t.Fatalf("validSignalPayload() = %v, want %v", got, tt.want)
			}
		})
	}
}
