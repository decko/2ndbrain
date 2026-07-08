package taxonomy

import (
	"os"
	"path/filepath"
	"testing"
)

func createTestKnowledgeForTaxonomy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	subdir := filepath.Join(dir, "bookmarks", "ai-engineering")
	os.MkdirAll(subdir, 0o755)

	file1 := `---
type: Bookmark
title: "Article One"
tags: ["ai-agents", "mcp", "unknown-tag"]
timestamp: 2026-07-07T00:00:00Z
---

# Article One
`
	os.WriteFile(filepath.Join(subdir, "article-one.md"), []byte(file1), 0o644)

	file2 := `---
type: Bookmark
title: "Article Two"
tags: ["ai-agents", "claude"]
timestamp: 2026-07-07T00:00:00Z
---

# Article Two
`
	os.WriteFile(filepath.Join(subdir, "article-two.md"), []byte(file2), 0o644)

	file3 := `---
type: Bookmark
title: "Article Three"
tags: ["unknown-tag", "another-unknown"]
suggested_category: new-category
timestamp: 2026-07-07T00:00:00Z
---

# Article Three
`
	os.WriteFile(filepath.Join(subdir, "article-three.md"), []byte(file3), 0o644)

	os.WriteFile(filepath.Join(subdir, "index.md"), []byte("# Index\n"), 0o644)

	return dir
}

func TestScanTags(t *testing.T) {
	knowledgeDir := createTestKnowledgeForTaxonomy(t)

	counts, files := ScanTags(knowledgeDir)

	if counts["ai-agents"] != 2 {
		t.Errorf("ai-agents count = %d, want 2", counts["ai-agents"])
	}
	if counts["unknown-tag"] != 2 {
		t.Errorf("unknown-tag count = %d, want 2", counts["unknown-tag"])
	}
	if counts["claude"] != 1 {
		t.Errorf("claude count = %d, want 1", counts["claude"])
	}
	if len(files["ai-agents"]) != 2 {
		t.Errorf("ai-agents files = %d, want 2", len(files["ai-agents"]))
	}
}

func TestScanSuggestedCategories(t *testing.T) {
	knowledgeDir := createTestKnowledgeForTaxonomy(t)

	suggested := ScanSuggestedCategories(knowledgeDir)
	if suggested["new-category"] != 1 {
		t.Errorf("new-category count = %d, want 1", suggested["new-category"])
	}
}
