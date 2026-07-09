package enrich

import (
	"net/url"
	"strings"
)

func DetectStrategy(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "web"
	}
	host := strings.ToLower(parsed.Hostname())

	if (strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be")) &&
		strings.Contains(rawURL, "/watch") {
		return "youtube"
	}
	if strings.Contains(host, "arxiv.org") {
		return "arxiv"
	}
	return "web"
}
