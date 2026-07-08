package ingest

import "testing"

func TestSlugFromTitle(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"How to Build an AI Agent", "how-to-build-an-ai-agent"},
		{"Claude Code (v1.2.3) Released!", "claude-code-released"},
		{"   Spaces   Everywhere   ", "spaces-everywhere"},
		{"Über Cool Lösung für MCP", "ber-cool-lsung-fr-mcp"},
		{"", "untitled"},
		{"!@#$%^&*()", "untitled"},
		{"A Very Long Title That Exceeds The Maximum Length Of Sixty Characters By Quite A Bit", "a-very-long-title-that-exceeds-the-maximum-length-of-sixty"},
		{"(3) GitHub Notifications", "github-notifications"},
		{"trailing---dashes---", "trailing-dashes"},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			got := SlugFromTitle(tt.title)
			if got != tt.want {
				t.Errorf("SlugFromTitle(%q) = %q, want %q", tt.title, got, tt.want)
			}
		})
	}
}
