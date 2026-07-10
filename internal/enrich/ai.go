package enrich

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// EnrichmentResult holds the structured output from AI enrichment.
type EnrichmentResult struct {
	Summary     string   `json:"summary"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	KeyPoints   []string `json:"key_points"`
	ContentType string   `json:"content_type"`

	SuggestedCategory string `json:"-"`
}

const maxContentChars = 4000

// BuildPrompt constructs the prompt sent to claude -p for content enrichment.
func BuildPrompt(title string, resourceURL string, content string, categories []string, tags []string) string {
	if len(content) > maxContentChars {
		content = content[:maxContentChars]
	}

	categoriesList := strings.Join(categories, ", ")
	tagsList := strings.Join(tags, ", ")

	return fmt.Sprintf(`Analyze this content and return ONLY valid JSON. ALL fields are REQUIRED and must be non-empty.

Title: %s
URL: %s

--- Content ---
%s
---

CATEGORY (pick exactly ONE from this list):
%s
If nothing fits, use "suggest:your-proposed-category".

TAGS (pick 3-6 from this preferred list, add new ones ONLY if nothing fits):
%s

Return this exact JSON structure with all fields filled:
{
  "summary": "Write a 2-3 sentence summary here. REQUIRED.",
  "category": "One category from the list above. REQUIRED.",
  "tags": ["3-6 tags from the preferred list above. REQUIRED."],
  "key_points": ["At least 3 key takeaways. REQUIRED."],
  "content_type": "One of: Article, Repository, Paper, Transcript, Documentation, Tool, Reference. REQUIRED."
}`, title, resourceURL, content, categoriesList, tagsList)
}

var codeFenceRegexp = regexp.MustCompile("(?s)```json\\s*(.*?)\\s*```")

// ParseResponse extracts and parses JSON from a claude -p response,
// stripping markdown fences if present.
func ParseResponse(raw string) (*EnrichmentResult, error) {
	raw = strings.TrimSpace(raw)

	if match := codeFenceRegexp.FindStringSubmatch(raw); len(match) == 2 {
		raw = match[1]
	}

	start := strings.Index(raw, "{")
	if start == -1 {
		return nil, fmt.Errorf("no JSON object found in response")
	}

	depth := 0
	end := -1
	for idx := start; idx < len(raw); idx++ {
		switch raw[idx] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				end = idx + 1
				break
			}
		}
		if end > 0 {
			break
		}
	}

	if end == -1 {
		return nil, fmt.Errorf("unclosed JSON object in response")
	}

	jsonStr := raw[start:end]
	var result EnrichmentResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return &result, nil
}

// ValidateResponse checks that all required fields are present and non-empty.
func ValidateResponse(result *EnrichmentResult) error {
	if strings.TrimSpace(result.Summary) == "" {
		return fmt.Errorf("empty summary")
	}
	if len(result.Tags) == 0 {
		return fmt.Errorf("empty tags")
	}
	if strings.TrimSpace(result.ContentType) == "" {
		return fmt.Errorf("empty content_type")
	}
	return nil
}

// ValidateCategory checks whether the category is in the allowed list.
// Returns ("uncategorized", suggestion) for "suggest:" prefixed values,
// ("uncategorized", "") for unknown categories, or (category, "") for valid ones.
func ValidateCategory(category string, validCategories []string) (resolved string, suggested string) {
	if strings.HasPrefix(category, "suggest:") {
		return "uncategorized", strings.TrimPrefix(category, "suggest:")
	}

	for _, valid := range validCategories {
		if category == valid {
			return category, ""
		}
	}

	return "uncategorized", ""
}

// NormalizeTags resolves synonym tags to their canonical form and deduplicates.
func NormalizeTags(tags []string, synonyms map[string]string) []string {
	var normalized []string
	seen := map[string]bool{}

	for _, tag := range tags {
		resolved := tag
		if target, ok := synonyms[tag]; ok {
			resolved = target
		}
		if !seen[resolved] {
			normalized = append(normalized, resolved)
			seen[resolved] = true
		}
	}
	return normalized
}

// CallClaude invokes `claude -p` as a subprocess with the given prompt and model.
func CallClaude(prompt string, model string) (string, error) {
	if _, err := exec.LookPath("claude"); err != nil {
		return "", fmt.Errorf("claude CLI not found — install from https://docs.anthropic.com/claude-code")
	}

	cmd := exec.Command("claude", "-p", "--model", model, "--output-format", "text")
	cmd.Stdin = strings.NewReader(prompt)

	done := make(chan struct{})
	var output []byte
	var cmdErr error

	go func() {
		output, cmdErr = cmd.CombinedOutput()
		close(done)
	}()

	select {
	case <-done:
		if cmdErr != nil {
			return "", fmt.Errorf("claude -p failed: %w\noutput: %s", cmdErr, string(output))
		}
		return string(output), nil
	case <-time.After(120 * time.Second):
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return "", fmt.Errorf("claude -p timed out after 120s")
	}
}
