package okf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	input := `---
type: Bookmark
title: "Test Article"
description: "A test bookmark."
resource: https://example.com
tags: ["ai-agents", "mcp"]
status: inbox
needs_enrichment: true
timestamp: 2026-07-07T00:00:00Z
---

# Test Article

Source: [example.com](https://example.com)
`
	doc, err := ParseDocument([]byte(input))
	if err != nil {
		t.Fatalf("ParseDocument: %v", err)
	}
	if doc.Type != "Bookmark" {
		t.Errorf("Type = %q, want Bookmark", doc.Type)
	}
	if doc.Title != "Test Article" {
		t.Errorf("Title = %q, want Test Article", doc.Title)
	}
	if doc.Resource != "https://example.com" {
		t.Errorf("Resource = %q, want https://example.com", doc.Resource)
	}
	if len(doc.Tags) != 2 || doc.Tags[0] != "ai-agents" {
		t.Errorf("Tags = %v, want [ai-agents mcp]", doc.Tags)
	}
	if doc.Status != "inbox" {
		t.Errorf("Status = %q, want inbox", doc.Status)
	}
	if !doc.NeedsEnrichment {
		t.Error("NeedsEnrichment = false, want true")
	}
}

func TestSerializeDocument(t *testing.T) {
	doc := Document{
		Type:            "Bookmark",
		Title:           "Test Article",
		Description:     "A test bookmark.",
		Resource:        "https://example.com",
		Tags:            []string{"ai-agents", "mcp"},
		Status:          "inbox",
		NeedsEnrichment: true,
		Timestamp:       "2026-07-07T00:00:00Z",
	}
	body := "# Test Article\n\nSource: [example.com](https://example.com)\n"

	output := doc.Serialize(body)

	reparsed, err := ParseDocument([]byte(output))
	if err != nil {
		t.Fatalf("re-parse failed: %v", err)
	}
	if reparsed.Title != doc.Title {
		t.Errorf("round-trip Title = %q, want %q", reparsed.Title, doc.Title)
	}
	if len(reparsed.Tags) != 2 {
		t.Errorf("round-trip Tags = %v, want 2 tags", reparsed.Tags)
	}
}

func TestWriteDocument(t *testing.T) {
	dir := t.TempDir()

	doc := Document{
		Type:            "Bookmark",
		Title:           "Test Article",
		Description:     "Bookmarked from Firefox tabs.",
		Resource:        "https://example.com",
		Tags:            []string{"ai-agents"},
		Status:          "inbox",
		NeedsEnrichment: true,
		Timestamp:       "2026-07-07T00:00:00Z",
	}
	body := "# Test Article\n\nSource: [example.com](https://example.com)\n"

	path, err := WriteDocument(dir, "test-article", doc, body)
	if err != nil {
		t.Fatalf("WriteDocument: %v", err)
	}
	if filepath.Base(path) != "test-article.md" {
		t.Errorf("filename = %q, want test-article.md", filepath.Base(path))
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	reparsed, err := ParseDocument(content)
	if err != nil {
		t.Fatalf("re-parse written file: %v", err)
	}
	if reparsed.Title != "Test Article" {
		t.Errorf("written Title = %q", reparsed.Title)
	}
}

func TestWriteDocumentDedup(t *testing.T) {
	dir := t.TempDir()

	doc := Document{Title: "Dup", Type: "Bookmark", Tags: []string{"test"}, Timestamp: "2026-07-07T00:00:00Z"}
	body := "# Dup\n"

	path1, _ := WriteDocument(dir, "dup", doc, body)
	path2, _ := WriteDocument(dir, "dup", doc, body)

	if path1 == path2 {
		t.Errorf("expected different paths, both are %q", path1)
	}
	if filepath.Base(path2) != "dup-1.md" {
		t.Errorf("dedup filename = %q, want dup-1.md", filepath.Base(path2))
	}
}
