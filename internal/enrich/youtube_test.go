package enrich

import (
	"strings"
	"testing"
)

func TestExtractVideoID(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "dQw4w9WgXcQ"},
		{"https://youtube.com/watch?v=abc123&app=desktop", "abc123"},
		{"https://youtube.com/watch?feature=share&v=xyz789", "xyz789"},
		{"https://youtube.com/shorts/abc", ""},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got := extractVideoID(tt.url)
			if got != tt.want {
				t.Errorf("extractVideoID(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func TestBuildYtdlpEnv(t *testing.T) {
	env := buildYtdlpEnv()
	found := false
	for _, entry := range env {
		if strings.HasPrefix(entry, "PATH=") && strings.Contains(entry, ".deno/bin") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected .deno/bin in PATH")
	}
}
