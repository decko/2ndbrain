package enrich

import (
	"os"
	"strings"
	"testing"
)

func TestApplyEnrichment(t *testing.T) {
	dir := t.TempDir()
	filePath := dir + "/test-article.md"

	original := "---\ntype: Bookmark\ntitle: \"Test Article\"\ndescription: \"Awaiting enrichment.\"\nresource: https://example.com\ntags: [\"untagged\"]\nstatus: inbox\nneeds_enrichment: true\ntimestamp: 2026-07-10T00:00:00Z\n---\n\n# Test Article\n\nSource: [example.com](https://example.com)\n\n# Extracted Content\n\nThis is the extracted content of the article.\n"
	os.WriteFile(filePath, []byte(original), 0o644)

	result := &EnrichmentResult{
		Summary:     "A comprehensive test article about testing.",
		Category:    "software-engineering",
		Tags:        []string{"tdd", "developer-tools"},
		KeyPoints:   []string{"Testing is important", "TDD improves quality", "Automation saves time"},
		ContentType: "Article",
	}

	err := ApplyEnrichment(filePath, result)
	if err != nil {
		t.Fatalf("ApplyEnrichment: %v", err)
	}

	data, _ := os.ReadFile(filePath)
	content := string(data)

	if strings.Contains(content, "needs_enrichment: true") {
		t.Error("needs_enrichment should be removed")
	}
	if !strings.Contains(content, `"tdd"`) {
		t.Error("tags should be updated")
	}
	if !strings.Contains(content, "# Summary") {
		t.Error("should have Summary section")
	}
	if !strings.Contains(content, "A comprehensive test article") {
		t.Error("summary text should be present")
	}
	if !strings.Contains(content, "# Key Points") {
		t.Error("should have Key Points section")
	}
	if !strings.Contains(content, "- Testing is important") {
		t.Error("key points should be present")
	}
	if !strings.Contains(content, "category: software-engineering") {
		t.Error("category should be in frontmatter")
	}
	if !strings.Contains(content, "type: Article") {
		t.Error("type should be updated")
	}
	if !strings.Contains(content, "# Extracted Content") {
		t.Error("extracted content should be preserved")
	}
}

func TestApplyEnrichmentYouTube(t *testing.T) {
	dir := t.TempDir()
	filePath := dir + "/test-video.md"

	original := "---\ntype: Transcript\ntitle: \"Cool Video\"\ndescription: \"Awaiting enrichment.\"\nresource: https://www.youtube.com/watch?v=abc123\ntags: [\"untagged\"]\nneeds_enrichment: true\nlanguage: en\nwords: 500\ntimestamp: 2026-07-10T00:00:00Z\n---\n\n# Cool Video\n\n# Transcript\n\nThis is the transcript text.\n"
	os.WriteFile(filePath, []byte(original), 0o644)

	result := &EnrichmentResult{
		Summary:     "A video about cool things.",
		Category:    "ai-engineering",
		Tags:        []string{"ai-agents"},
		KeyPoints:   []string{"Cool point one", "Cool point two"},
		ContentType: "Transcript",
	}

	err := ApplyEnrichment(filePath, result)
	if err != nil {
		t.Fatalf("ApplyEnrichment YouTube: %v", err)
	}

	data, _ := os.ReadFile(filePath)
	content := string(data)

	if !strings.Contains(content, "# Summary") {
		t.Error("should have Summary section")
	}
	if !strings.Contains(content, "# Transcript") {
		t.Error("transcript should be preserved")
	}
	summaryIdx := strings.Index(content, "# Summary")
	transcriptIdx := strings.Index(content, "# Transcript")
	if summaryIdx > transcriptIdx {
		t.Error("summary should appear before transcript")
	}
}

func TestApplyEnrichmentSuggestedCategory(t *testing.T) {
	dir := t.TempDir()
	filePath := dir + "/test.md"

	original := "---\ntype: Bookmark\ntitle: \"Test\"\ndescription: \"Awaiting enrichment.\"\nresource: https://example.com\ntags: [\"untagged\"]\nneeds_enrichment: true\ntimestamp: 2026-07-10T00:00:00Z\n---\n\n# Test\n\n# Extracted Content\n\nContent here.\n"
	os.WriteFile(filePath, []byte(original), 0o644)

	result := &EnrichmentResult{
		Summary:           "Test summary.",
		Category:          "uncategorized",
		SuggestedCategory: "quantum-computing",
		Tags:              []string{"test"},
		KeyPoints:         []string{"Point"},
		ContentType:       "Article",
	}

	ApplyEnrichment(filePath, result)

	data, _ := os.ReadFile(filePath)
	content := string(data)
	if !strings.Contains(content, "suggested_category: quantum-computing") {
		t.Error("should have suggested_category in frontmatter")
	}
}

func TestApplyEnrichmentAlreadyEnriched(t *testing.T) {
	dir := t.TempDir()
	filePath := dir + "/test.md"

	original := "---\ntype: Article\ntitle: \"Already Done\"\ndescription: \"Already enriched.\"\nresource: https://example.com\ntags: [\"ai-agents\"]\ntimestamp: 2026-07-10T00:00:00Z\n---\n\n# Already Done\n\n# Summary\n\nExisting summary.\n"
	os.WriteFile(filePath, []byte(original), 0o644)

	result := &EnrichmentResult{
		Summary:     "New summary.",
		Tags:        []string{"new-tag"},
		KeyPoints:   []string{"Point"},
		ContentType: "Article",
	}

	err := ApplyEnrichment(filePath, result)
	if err != nil {
		t.Fatalf("ApplyEnrichment already enriched: %v", err)
	}

	data, _ := os.ReadFile(filePath)
	content := string(data)
	if strings.Contains(content, "New summary") {
		t.Error("should not overwrite existing summary")
	}
}
