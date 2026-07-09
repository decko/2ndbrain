package enrich

import "testing"

func TestDetectStrategy(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://www.youtube.com/watch?v=abc123", "youtube"},
		{"https://youtube.com/watch?v=abc123&app=desktop", "youtube"},
		{"https://arxiv.org/abs/2301.12345", "arxiv"},
		{"https://arxiv.org/pdf/2301.12345", "arxiv"},
		{"https://github.com/decko/2ndbrain", "web"},
		{"https://medium.com/some-article", "web"},
		{"https://docs.google.com/document/d/abc", "web"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got := DetectStrategy(tt.url)
			if got != tt.want {
				t.Errorf("DetectStrategy(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}
