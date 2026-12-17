package enrich

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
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

// BuildPrompt constructs the prompt sent to the enrichment model.
func BuildPrompt(title string, resourceURL string, content string, categories []string, tags []string) string {
	if utf8.RuneCountInString(content) > maxContentChars {
		content = string([]rune(content)[:maxContentChars])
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

var codeFenceRegexp = regexp.MustCompile("(?s)```(?:json)?\\s*(.*?)\\s*```")
var thinkRegexp = regexp.MustCompile("(?s)<think>.*?</think>")

// ParseResponse extracts and parses JSON from an AI response,
// stripping markdown fences and reasoning blocks if present.
func ParseResponse(raw string) (*EnrichmentResult, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty AI response")
	}

	unfenced := thinkRegexp.ReplaceAllString(raw, "")
	candidates := []string{strings.TrimSpace(unfenced)}

	for _, match := range codeFenceRegexp.FindAllStringSubmatch(unfenced, -1) {
		if len(match) == 2 {
			candidates = append(candidates, strings.TrimSpace(match[1]))
		}
	}

	for _, candidate := range candidates {
		if result, err := unmarshalEnrichment(candidate); err == nil {
			return result, nil
		}
	}

	for _, source := range []string{unfenced, raw} {
		for idx := 0; idx < len(source); idx++ {
			if source[idx] != '{' {
				continue
			}
			object, ok := scanJSONObject(source, idx)
			if !ok {
				continue
			}
			if result, err := unmarshalEnrichment(object); err == nil {
				return result, nil
			}
		}
	}

	return nil, fmt.Errorf("no valid JSON object found in AI response")
}

func unmarshalEnrichment(candidate string) (*EnrichmentResult, error) {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return nil, fmt.Errorf("empty JSON candidate")
	}

	var result EnrichmentResult
	if err := json.Unmarshal([]byte(candidate), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// scanJSONObject returns the balanced JSON object starting at start, honoring
// string literals and escapes so braces inside strings do not end the object.
func scanJSONObject(source string, start int) (string, bool) {
	depth := 0
	inString := false
	escaped := false

	for idx := start; idx < len(source); idx++ {
		char := source[idx]

		if inString {
			if escaped {
				escaped = false
				continue
			}
			switch char {
			case '\\':
				escaped = true
			case '"':
				inString = false
			}
			continue
		}

		switch char {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return source[start : idx+1], true
			}
		}
	}

	return "", false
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
