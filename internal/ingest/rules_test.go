package ingest

import (
	"os"
	"testing"
)

func loadTestRules(t *testing.T) *Rules {
	t.Helper()
	data, err := os.ReadFile("../../testdata/ingestion-rules.yaml")
	if err != nil {
		t.Fatalf("read test rules: %v", err)
	}
	rules, err := ParseRules(data)
	if err != nil {
		t.Fatalf("parse rules: %v", err)
	}
	return rules
}

func TestShouldSkip(t *testing.T) {
	rules := loadTestRules(t)

	tests := []struct {
		url  string
		want bool
	}{
		{"https://app.slack.com/client/T123/C456", true},
		{"https://mail.google.com/mail/u/0/", true},
		{"https://youtube.com/shorts/abc123", true},
		{"about:preferences", true},
		{"moz-extension://123/popup.html", true},
		{"https://github.com/decko/2ndbrain", false},
		{"https://www.youtube.com/watch?v=abc123", false},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got := rules.ShouldSkip(tt.url)
			if got != tt.want {
				t.Errorf("ShouldSkip(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestIsAutoApprove(t *testing.T) {
	rules := loadTestRules(t)
	got := rules.IsAutoApprove("https://github.com/decko/2ndbrain")
	if got != false {
		t.Error("auto_approve is commented out in fixture, expected false")
	}
}

func TestCategorize(t *testing.T) {
	rules := loadTestRules(t)

	tests := []struct {
		title       string
		url         string
		wantSection string
		wantCat     string
		wantType    string
	}{
		{"AI Agent Tutorial", "https://www.youtube.com/watch?v=abc", "transcripts", "", "Transcript"},
		{"Pulp PR #1234", "https://github.com/pulp/pulpcore/pull/1234", "bookmarks", "open-source", "PR"},
		{"Security CVE Scanner", "https://github.com/org/security-tool/issues/5", "bookmarks", "security", "Issue"},
		{"Cool Blog Post", "https://medium.com/cool-post", "bookmarks", "tech-articles", "Article"},
		{"Jira Board", "https://redhat.atlassian.net/browse/PULP-123", "bookmarks", "work-internal", "Ticket"},
		{"Claude Code Agents", "https://example.com/article", "bookmarks", "ai-engineering", "Article"},
		{"Random Page", "https://random.example.com/page", "bookmarks", "uncategorized", "Bookmark"},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			section, category, docType := rules.Categorize(tt.title, tt.url)
			if section != tt.wantSection {
				t.Errorf("section = %q, want %q", section, tt.wantSection)
			}
			if tt.wantCat != "" && category != tt.wantCat {
				t.Errorf("category = %q, want %q", category, tt.wantCat)
			}
			if docType != tt.wantType {
				t.Errorf("type = %q, want %q", docType, tt.wantType)
			}
		})
	}
}

func TestGuessTags(t *testing.T) {
	rules := loadTestRules(t)

	tags := rules.GuessTags("Building AI Agents with MCP", "https://example.com")
	if len(tags) < 2 {
		t.Errorf("expected at least 2 tags, got %v", tags)
	}
	found := map[string]bool{}
	for _, tag := range tags {
		found[tag] = true
	}
	if !found["ai-agents"] {
		t.Errorf("expected ai-agents tag, got %v", tags)
	}
	if !found["mcp"] {
		t.Errorf("expected mcp tag, got %v", tags)
	}

	noTags := rules.GuessTags("Untitled Page", "https://example.com/random")
	if len(noTags) != 1 || noTags[0] != "untagged" {
		t.Errorf("expected [untagged], got %v", noTags)
	}
}
