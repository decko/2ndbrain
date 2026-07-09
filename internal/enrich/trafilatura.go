package enrich

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/markusmobius/go-trafilatura"
)

var arxivIDRegexp = regexp.MustCompile(`(\d{4}\.\d{4,5})`)

func ExtractWeb(rawURL string) (*ExtractionResult, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse URL: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(rawURL)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: status %d", rawURL, resp.StatusCode)
	}

	opts := trafilatura.Options{
		OriginalURL:     parsedURL,
		EnableFallback:  true,
		ExcludeComments: true,
		Focus:           trafilatura.FavorRecall,
	}

	result, err := trafilatura.Extract(resp.Body, opts)
	if err != nil {
		return nil, fmt.Errorf("extract: %w", err)
	}
	if result == nil || strings.TrimSpace(result.ContentText) == "" {
		return nil, fmt.Errorf("no content extracted from %s", rawURL)
	}

	text := result.ContentText
	if len(text) > 8000 {
		text = text[:8000]
	}

	title := result.Metadata.Title

	return &ExtractionResult{
		Title:    title,
		Text:     text,
		Words:    len(strings.Fields(text)),
		Strategy: "web",
	}, nil
}

func normalizeArxivURL(rawURL string) string {
	normalized := strings.Replace(rawURL, "/pdf/", "/abs/", 1)
	match := arxivIDRegexp.FindString(rawURL)
	if match != "" && !strings.Contains(normalized, "/abs/") {
		normalized = "https://arxiv.org/abs/" + match
	}
	return normalized
}

func ExtractArxiv(rawURL string) (*ExtractionResult, error) {
	normalized := normalizeArxivURL(rawURL)
	result, err := ExtractWeb(normalized)
	if err != nil {
		return nil, err
	}
	result.Strategy = "arxiv"
	return result, nil
}
