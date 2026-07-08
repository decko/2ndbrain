package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func createTestKnowledge(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	subdir := filepath.Join(dir, "bookmarks", "ai-engineering")
	os.MkdirAll(subdir, 0o755)

	content := `---
type: Bookmark
title: "Existing Article"
resource: https://example.com/existing
tags: ["ai-agents"]
timestamp: 2026-07-07T00:00:00Z
---

# Existing Article
`
	os.WriteFile(filepath.Join(subdir, "existing-article.md"), []byte(content), 0o644)

	ytContent := `---
type: Transcript
title: "Cool Video"
resource: https://www.youtube.com/watch?v=dQw4w9WgXcQ
tags: ["ai-agents"]
timestamp: 2026-07-07T00:00:00Z
---

# Cool Video
`
	transcriptDir := filepath.Join(dir, "transcripts", "ai-engineering")
	os.MkdirAll(transcriptDir, 0o755)
	os.WriteFile(filepath.Join(transcriptDir, "cool-video.md"), []byte(ytContent), 0o644)

	return dir
}

func TestIsAlreadyIngested(t *testing.T) {
	knowledgeDir := createTestKnowledge(t)

	tests := []struct {
		url  string
		want bool
	}{
		{"https://example.com/existing", true},
		{"https://example.com/new", false},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", true},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ&app=desktop", true},
		{"https://www.youtube.com/watch?v=newvideo123", false},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got := IsAlreadyIngested(tt.url, knowledgeDir)
			if got != tt.want {
				t.Errorf("IsAlreadyIngested(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}
