package enrich

import (
	"testing"
)

func TestBuildPrompt(t *testing.T) {
	categories := []string{"ai-engineering", "software-engineering", "security"}
	tags := []string{"ai-agents", "mcp", "claude", "llm"}

	prompt := BuildPrompt("Test Article", "https://example.com", "This is the content.", categories, tags)

	if !stringContains(prompt, "Test Article") {
		t.Error("prompt missing title")
	}
	if !stringContains(prompt, "https://example.com") {
		t.Error("prompt missing URL")
	}
	if !stringContains(prompt, "This is the content.") {
		t.Error("prompt missing content")
	}
	if !stringContains(prompt, "ai-engineering") {
		t.Error("prompt missing categories")
	}
	if !stringContains(prompt, "ai-agents") {
		t.Error("prompt missing tags")
	}
}

func TestBuildPromptTruncation(t *testing.T) {
	longContent := make([]byte, 5000)
	for idx := range longContent {
		longContent[idx] = 'a'
	}
	prompt := BuildPrompt("Title", "https://example.com", string(longContent), nil, nil)
	if len(prompt) > 5500 {
		t.Errorf("prompt too long, content should be truncated to ~4000 chars")
	}
}

func stringContains(haystack string, needle string) bool {
	for idx := 0; idx <= len(haystack)-len(needle); idx++ {
		if haystack[idx:idx+len(needle)] == needle {
			return idx >= 0
		}
	}
	return false
}

func TestParseResponse(t *testing.T) {
	raw := "Here is the analysis:\n\n```json\n" +
		`{"summary":"This is a test summary.","category":"ai-engineering","tags":["ai-agents","mcp"],"key_points":["Point one","Point two","Point three"],"content_type":"Article"}` +
		"\n```\n\nHope this helps!"

	result, err := ParseResponse(raw)
	if err != nil {
		t.Fatalf("ParseResponse: %v", err)
	}
	if result.Summary != "This is a test summary." {
		t.Errorf("Summary = %q", result.Summary)
	}
	if result.Category != "ai-engineering" {
		t.Errorf("Category = %q", result.Category)
	}
	if len(result.Tags) != 2 {
		t.Errorf("Tags = %v, want 2 tags", result.Tags)
	}
	if len(result.KeyPoints) != 3 {
		t.Errorf("KeyPoints = %v, want 3 points", result.KeyPoints)
	}
	if result.ContentType != "Article" {
		t.Errorf("ContentType = %q", result.ContentType)
	}
}

func TestParseResponseBareJSON(t *testing.T) {
	raw := `{"summary":"Test.","category":"security","tags":["security"],"key_points":["One"],"content_type":"Article"}`
	result, err := ParseResponse(raw)
	if err != nil {
		t.Fatalf("ParseResponse bare: %v", err)
	}
	if result.Summary != "Test." {
		t.Errorf("Summary = %q", result.Summary)
	}
}

func TestParseResponseInvalid(t *testing.T) {
	_, err := ParseResponse("not json at all")
	if err == nil {
		t.Error("expected error for non-JSON")
	}
}

func TestValidateResponse(t *testing.T) {
	valid := &EnrichmentResult{
		Summary:     "A summary.",
		Category:    "ai-engineering",
		Tags:        []string{"ai-agents"},
		KeyPoints:   []string{"Point one"},
		ContentType: "Article",
	}
	if err := ValidateResponse(valid); err != nil {
		t.Errorf("valid result failed validation: %v", err)
	}

	empty := &EnrichmentResult{}
	if err := ValidateResponse(empty); err == nil {
		t.Error("empty result should fail validation")
	}

	noTags := &EnrichmentResult{Summary: "S", Category: "c", ContentType: "Article"}
	if err := ValidateResponse(noTags); err == nil {
		t.Error("no tags should fail validation")
	}
}

func TestNormalizeTags(t *testing.T) {
	synonyms := map[string]string{
		"ai-agent":   "ai-agents",
		"mcp-server": "mcp",
	}
	tags := []string{"ai-agent", "mcp-server", "valid-tag", "ai-agents"}
	normalized := NormalizeTags(tags, synonyms)

	if len(normalized) != 3 {
		t.Errorf("expected 3 tags after dedup, got %v", normalized)
	}
	found := map[string]bool{}
	for _, tag := range normalized {
		found[tag] = true
	}
	if !found["ai-agents"] || !found["mcp"] || !found["valid-tag"] {
		t.Errorf("missing expected tags in %v", normalized)
	}
}

func TestValidateCategory(t *testing.T) {
	categories := []string{"ai-engineering", "security", "infrastructure"}

	category, suggested := ValidateCategory("ai-engineering", categories)
	if category != "ai-engineering" || suggested != "" {
		t.Errorf("valid category: got %q, %q", category, suggested)
	}

	category, suggested = ValidateCategory("suggest:quantum-computing", categories)
	if category != "uncategorized" || suggested != "quantum-computing" {
		t.Errorf("suggested category: got %q, %q", category, suggested)
	}

	category, suggested = ValidateCategory("unknown-cat", categories)
	if category != "uncategorized" || suggested != "" {
		t.Errorf("unknown category: got %q, %q", category, suggested)
	}
}

func TestParseResponseWithReasoningAndBracesInString(t *testing.T) {
	raw := `<think>reasoning with {ignored: true}</think>Here is the result:
{"summary":"Use {braces} safely.","category":"security","tags":["security"],"key_points":["Point one"],"content_type":"Article"}`

	result, err := ParseResponse(raw)
	if err != nil {
		t.Fatalf("ParseResponse: %v", err)
	}
	if result.Summary != "Use {braces} safely." {
		t.Errorf("Summary = %q", result.Summary)
	}
}

func TestParseResponsePlainFenceAndPreamble(t *testing.T) {
	raw := "Some preamble\n```\n{\"summary\":\"Fenced.\",\"category\":\"security\",\"tags\":[\"security\"],\"key_points\":[\"One\"],\"content_type\":\"Article\"}\n```\ntrailing text"
	result, err := ParseResponse(raw)
	if err != nil {
		t.Fatalf("ParseResponse: %v", err)
	}
	if result.Summary != "Fenced." {
		t.Errorf("Summary = %q", result.Summary)
	}
}
