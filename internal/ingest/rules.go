package ingest

import (
	"net/url"
	"strings"

	"gopkg.in/yaml.v3"
)

// Rules holds parsed ingestion rules from YAML config.
type Rules struct {
	Skip        SkipRules     `yaml:"skip"`
	AutoApprove SkipRules     `yaml:"auto_approve"`
	Routing     []RoutingRule `yaml:"routing"`
	TagRules    []TagRule     `yaml:"tag_rules"`
}

// SkipRules defines host and pattern lists for skip/auto-approve matching.
type SkipRules struct {
	Hosts    []string `yaml:"hosts"`
	Patterns []string `yaml:"patterns"`
}

// RoutingRule maps URLs/titles to sections, categories, and document types.
type RoutingRule struct {
	Match           string         `yaml:"match,omitempty"`
	MatchAny        []string       `yaml:"match_any,omitempty"`
	MatchTitle      []string       `yaml:"match_title,omitempty"`
	Section         string         `yaml:"section,omitempty"`
	Type            string         `yaml:"type,omitempty"`
	Category        string         `yaml:"category,omitempty"`
	DefaultCategory string         `yaml:"default_category,omitempty"`
	DefaultType     string         `yaml:"default_type,omitempty"`
	Categories      []CategoryRule `yaml:"categories,omitempty"`
	TypeRules       []TypeRule     `yaml:"type_rules,omitempty"`
}

// CategoryRule assigns a category when any keyword matches the title.
type CategoryRule struct {
	Keywords []string `yaml:"keywords"`
	Category string   `yaml:"category"`
}

// TypeRule assigns a document type when a URL pattern matches.
type TypeRule struct {
	Pattern string `yaml:"pattern"`
	Type    string `yaml:"type"`
}

// TagRule assigns a tag when a keyword appears in the title or URL.
type TagRule struct {
	Keyword     string `yaml:"keyword,omitempty"`
	URLContains string `yaml:"url_contains,omitempty"`
	Tag         string `yaml:"tag"`
}

// ParseRules unmarshals YAML bytes into a Rules struct.
func ParseRules(data []byte) (*Rules, error) {
	var rules Rules
	if err := yaml.Unmarshal(data, &rules); err != nil {
		return nil, err
	}
	return &rules, nil
}

var internalSchemes = []string{"about:", "moz-extension:", "file://", "chrome:"}

// ShouldSkip returns true if the URL matches skip hosts, patterns, or internal schemes.
func (rules *Rules) ShouldSkip(rawURL string) bool {
	for _, scheme := range internalSchemes {
		if strings.HasPrefix(rawURL, scheme) {
			return true
		}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return true
	}
	host := parsed.Hostname()

	for _, skipHost := range rules.Skip.Hosts {
		if strings.Contains(host, skipHost) {
			return true
		}
	}
	for _, pattern := range rules.Skip.Patterns {
		if strings.Contains(rawURL, pattern) {
			return true
		}
	}
	return false
}

// IsAutoApprove returns true if the URL matches auto-approve hosts or patterns.
func (rules *Rules) IsAutoApprove(rawURL string) bool {
	for _, host := range rules.AutoApprove.Hosts {
		if strings.Contains(rawURL, host) {
			return true
		}
	}
	for _, pattern := range rules.AutoApprove.Patterns {
		if strings.Contains(rawURL, pattern) {
			return true
		}
	}
	return false
}

func matchRule(rawURL string, title string, rule RoutingRule) bool {
	lowerURL := strings.ToLower(rawURL)
	lowerTitle := strings.ToLower(title)

	if rule.Match != "" {
		if !strings.Contains(lowerURL, rule.Match) {
			return false
		}
	}
	if len(rule.MatchAny) > 0 {
		matched := false
		for _, pattern := range rule.MatchAny {
			if strings.Contains(lowerURL, pattern) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(rule.MatchTitle) > 0 {
		matched := false
		for _, keyword := range rule.MatchTitle {
			if strings.Contains(lowerTitle, keyword) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// Categorize returns the section, category, and document type for a given title and URL.
// Rules are evaluated top-to-bottom; first match wins.
// Defaults: section="bookmarks", category="uncategorized", type="Bookmark".
func (rules *Rules) Categorize(title string, rawURL string) (section string, category string, docType string) {
	lowerTitle := strings.ToLower(title)

	for _, rule := range rules.Routing {
		if !matchRule(rawURL, title, rule) {
			continue
		}

		section = rule.Section
		if section == "" {
			section = "bookmarks"
		}
		docType = rule.Type
		if docType == "" {
			docType = "Bookmark"
		}
		category = rule.Category
		if category == "" {
			category = "uncategorized"
		}

		if len(rule.Categories) > 0 {
			matchedCategory := false
			for _, catRule := range rule.Categories {
				for _, keyword := range catRule.Keywords {
					if strings.Contains(lowerTitle, keyword) {
						category = catRule.Category
						matchedCategory = true
						break
					}
				}
				if matchedCategory {
					break
				}
			}
			if !matchedCategory && rule.DefaultCategory != "" {
				category = rule.DefaultCategory
			}
		}

		if len(rule.TypeRules) > 0 {
			matchedType := false
			for _, typeRule := range rule.TypeRules {
				if strings.Contains(rawURL, typeRule.Pattern) {
					docType = typeRule.Type
					matchedType = true
					break
				}
			}
			if !matchedType && rule.DefaultType != "" {
				docType = rule.DefaultType
			}
		}

		return section, category, docType
	}

	return "bookmarks", "uncategorized", "Bookmark"
}

// GuessTags returns tags matching the title/URL against tag rules.
// Returns ["untagged"] if no rules match.
func (rules *Rules) GuessTags(title string, rawURL string) []string {
	lowerTitle := strings.ToLower(title)
	var tags []string
	seen := map[string]bool{}

	for _, tagRule := range rules.TagRules {
		if tagRule.Tag == "" || seen[tagRule.Tag] {
			continue
		}
		if tagRule.Keyword != "" && strings.Contains(lowerTitle, tagRule.Keyword) {
			tags = append(tags, tagRule.Tag)
			seen[tagRule.Tag] = true
		}
		if tagRule.URLContains != "" && strings.Contains(rawURL, tagRule.URLContains) {
			tags = append(tags, tagRule.Tag)
			seen[tagRule.Tag] = true
		}
	}

	if len(tags) == 0 {
		return []string{"untagged"}
	}
	return tags
}
