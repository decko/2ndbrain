package ingest

import (
	"regexp"
	"strings"
)

var (
	parenRegexp      = regexp.MustCompile(`\([^)]*\)`)
	nonWordRegexp    = regexp.MustCompile(`[^\w\s-]`)
	whitespaceRegexp = regexp.MustCompile(`\s+`)
	multiDashRegexp  = regexp.MustCompile(`-+`)
)

func SlugFromTitle(title string) string {
	slug := strings.ToLower(title)
	slug = parenRegexp.ReplaceAllString(slug, "")
	slug = nonWordRegexp.ReplaceAllString(slug, "")
	slug = strings.TrimSpace(slug)
	slug = whitespaceRegexp.ReplaceAllString(slug, "-")
	slug = multiDashRegexp.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")

	if len(slug) > 60 {
		slug = slug[:60]
		if lastDash := strings.LastIndex(slug, "-"); lastDash > 0 {
			slug = slug[:lastDash]
		}
		slug = strings.TrimRight(slug, "-")
	}

	if slug == "" {
		return "untitled"
	}
	return slug
}
