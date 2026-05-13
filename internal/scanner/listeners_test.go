package scanner

import (
	"testing"

	"vibe-running-helper/internal/model"
)

func TestParsePortIPv4AndWildcard(t *testing.T) {
	tests := []struct {
		raw  string
		bind string
		port int
	}{
		{raw: "127.0.0.1:5173", bind: "127.0.0.1", port: 5173},
		{raw: "*:43175", bind: "*", port: 43175},
		{raw: "[::1]:4173", bind: "::1", port: 4173},
	}
	for _, tt := range tests {
		got := parsePort(tt.raw)
		if got.Bind != tt.bind || got.Port != tt.port {
			t.Fatalf("parsePort(%q) = %#v, want bind=%q port=%d", tt.raw, got, tt.bind, tt.port)
		}
	}
}

func TestParsePS(t *testing.T) {
	out := []byte("38763 38740 38733 gunegg S 09:02 node /tmp/project/node_modules/.bin/vite --host 127.0.0.1\n")
	infos := map[int]model.ProcessInfo{}
	parsePS(out, infos)
	got := infos[38763]
	if got.PPID != 38740 || got.PGID != 38733 || got.User != "gunegg" {
		t.Fatalf("parsePS metadata = %#v", got)
	}
	if got.Command != "node /tmp/project/node_modules/.bin/vite --host 127.0.0.1" {
		t.Fatalf("parsePS command = %q", got.Command)
	}
}
