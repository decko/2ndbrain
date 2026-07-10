package enrich

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	descriptionRegexp = regexp.MustCompile(`description: ".*?"`)
	tagsFieldRegexp   = regexp.MustCompile(`tags: \[.*?\]`)
	typeFieldRegexp   = regexp.MustCompile(`(?m)^type: .*$`)
)

// ApplyEnrichment writes enrichment results back into an OKF markdown file.
// It updates frontmatter fields, inserts Summary + Key Points sections,
// and removes needs_enrichment: true. Skips files that already have a Summary.
func ApplyEnrichment(filePath string, result *EnrichmentResult) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", filePath, err)
	}
	content := string(data)

	// Skip already-enriched files
	if strings.Contains(content, "# Summary") {
		return nil
	}

	// Update description to first sentence of summary
	firstSentence := extractFirstSentence(result.Summary)
	content = descriptionRegexp.ReplaceAllString(content, fmt.Sprintf("description: %q", firstSentence))

	// Update type if AI returned a specific content type
	if result.ContentType != "" && result.ContentType != "Bookmark" {
		content = typeFieldRegexp.ReplaceAllString(content, "type: "+result.ContentType)
	}

	// Update tags
	if len(result.Tags) > 0 {
		tagsJSON, _ := json.Marshal(result.Tags)
		content = tagsFieldRegexp.ReplaceAllString(content, "tags: "+string(tagsJSON))
	}

	// Add category to frontmatter (before tags line)
	frontmatterEnd := strings.Index(content[4:], "\n---")
	if frontmatterEnd == -1 {
		return fmt.Errorf("cannot find frontmatter in %s", filePath)
	}
	frontmatter := content[:4+frontmatterEnd]

	if result.Category != "" && !strings.Contains(frontmatter, "category:") {
		content = strings.Replace(content, "tags:", "category: "+result.Category+"\ntags:", 1)
	}

	// Add suggested_category if present
	if result.SuggestedCategory != "" && !strings.Contains(content, "suggested_category:") {
		content = strings.Replace(content, "tags:", "suggested_category: "+result.SuggestedCategory+"\ntags:", 1)
	}

	// Remove needs_enrichment flag
	content = strings.Replace(content, "needs_enrichment: true\n", "", 1)

	// Build enriched sections
	keyPointsText := formatKeyPoints(result.KeyPoints)
	enrichedSection := fmt.Sprintf("\n# Summary\n\n%s\n\n# Key Points\n\n%s\n", result.Summary, keyPointsText)

	// Insert before Transcript or Extracted Content, or after frontmatter
	if insertIdx := strings.Index(content, "\n# Transcript"); insertIdx > 0 {
		content = content[:insertIdx] + enrichedSection + content[insertIdx:]
	} else if insertIdx := strings.Index(content, "\n# Extracted Content"); insertIdx > 0 {
		content = content[:insertIdx] + enrichedSection + content[insertIdx:]
	} else {
		endFM := strings.Index(content[4:], "\n---\n")
		if endFM > 0 {
			insertPoint := 4 + endFM + 5
			content = content[:insertPoint] + enrichedSection + content[insertPoint:]
		}
	}

	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", filePath, err)
	}
	return nil
}

// extractFirstSentence returns the first sentence from text.
// Uses a simple split on ". " (period followed by space) which is RE2-compatible,
// unlike the lookbehind (?<!\d) approach.
func extractFirstSentence(text string) string {
	// Find ". " pattern — handles most sentence boundaries
	idx := strings.Index(text, ". ")
	if idx >= 0 {
		return strings.ReplaceAll(text[:idx+1], `"`, "'")
	}
	return strings.ReplaceAll(text, `"`, "'")
}

func formatKeyPoints(points []string) string {
	var lines []string
	for _, point := range points {
		lines = append(lines, "- "+point)
	}
	return strings.Join(lines, "\n")
}
