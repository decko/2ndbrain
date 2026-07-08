package taxonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadTaxonomy(t *testing.T) {
	data, err := os.ReadFile("../../testdata/taxonomy.yaml")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	tax, err := LoadTaxonomy(data)
	if err != nil {
		t.Fatalf("LoadTaxonomy: %v", err)
	}
	if len(tax.Categories) == 0 {
		t.Error("no categories loaded")
	}
	if len(tax.Tags) == 0 {
		t.Error("no tags loaded")
	}
	if len(tax.Synonyms) == 0 {
		t.Error("no synonyms loaded")
	}
}

func TestClassifyTags(t *testing.T) {
	data, _ := os.ReadFile("../../testdata/taxonomy.yaml")
	tax, _ := LoadTaxonomy(data)

	tagCounts := map[string]int{
		"ai-agents":     10,
		"mcp":           5,
		"ai-agent":      3,
		"unknown-tag":   4,
		"singleton-tag": 1,
		"watch-tag":     2,
		"untagged":      1,
	}

	result := tax.ClassifyTags(tagCounts)

	if _, ok := result.InVocabulary["ai-agents"]; !ok {
		t.Error("ai-agents should be in vocabulary")
	}
	if target, ok := result.NeedsNormalization["ai-agent"]; !ok || target != "ai-agents" {
		t.Error("ai-agent should need normalization to ai-agents")
	}
	if _, ok := result.FrequentUnknown["unknown-tag"]; !ok {
		t.Error("unknown-tag (count 4) should be frequent unknown")
	}
	if _, ok := result.Moderate["watch-tag"]; !ok {
		t.Error("watch-tag (count 2) should be moderate")
	}
	if _, ok := result.Singletons["singleton-tag"]; !ok {
		t.Error("singleton-tag should be singleton")
	}
}

func TestApplySynonyms(t *testing.T) {
	dir := t.TempDir()

	content := `---
type: Bookmark
title: "Test"
tags: ["ai-agent", "mcp-server", "valid-tag"]
timestamp: 2026-07-07T00:00:00Z
---

# Test
`
	filePath := filepath.Join(dir, "test.md")
	os.WriteFile(filePath, []byte(content), 0o644)

	synonyms := map[string]string{
		"ai-agent":   "ai-agents",
		"mcp-server": "mcp",
	}

	count, err := ApplySynonyms(dir, synonyms)
	if err != nil {
		t.Fatalf("ApplySynonyms: %v", err)
	}
	if count != 1 {
		t.Errorf("normalized %d files, want 1", count)
	}

	updated, _ := os.ReadFile(filePath)
	contentStr := string(updated)
	if !strings.Contains(contentStr, `"ai-agents"`) {
		t.Error("expected ai-agents after normalization")
	}
	if !strings.Contains(contentStr, `"mcp"`) {
		t.Error("expected mcp after normalization")
	}
	if !strings.Contains(contentStr, `"valid-tag"`) {
		t.Error("expected valid-tag preserved")
	}
	if strings.Contains(contentStr, `"ai-agent"`) {
		t.Error("ai-agent should have been replaced")
	}
}

func TestApplySynonymsDedup(t *testing.T) {
	dir := t.TempDir()

	content := `---
type: Bookmark
title: "Test"
tags: ["ai-agent", "ai-agents"]
timestamp: 2026-07-07T00:00:00Z
---

# Test
`
	filePath := filepath.Join(dir, "test.md")
	os.WriteFile(filePath, []byte(content), 0o644)

	synonyms := map[string]string{"ai-agent": "ai-agents"}

	ApplySynonyms(dir, synonyms)

	updated, _ := os.ReadFile(filePath)
	if strings.Count(string(updated), "ai-agents") != 1 {
		t.Error("expected ai-agents to appear exactly once after dedup")
	}
}
