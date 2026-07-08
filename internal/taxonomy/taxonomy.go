package taxonomy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type Taxonomy struct {
	Categories []string          `yaml:"categories"`
	Tags       []string          `yaml:"tags"`
	Synonyms   map[string]string `yaml:"synonyms"`
}

type ClassifiedTags struct {
	InVocabulary       map[string]int
	NeedsNormalization map[string]string
	FrequentUnknown    map[string]int
	Moderate           map[string]int
	Singletons         map[string]int
}

func LoadTaxonomy(data []byte) (*Taxonomy, error) {
	var tax Taxonomy
	if err := yaml.Unmarshal(data, &tax); err != nil {
		return nil, err
	}
	return &tax, nil
}

func (tax *Taxonomy) ClassifyTags(tagCounts map[string]int) ClassifiedTags {
	knownTags := map[string]bool{}
	for _, tag := range tax.Tags {
		knownTags[tag] = true
	}

	result := ClassifiedTags{
		InVocabulary:       map[string]int{},
		NeedsNormalization: map[string]string{},
		FrequentUnknown:    map[string]int{},
		Moderate:           map[string]int{},
		Singletons:         map[string]int{},
	}

	for tag, count := range tagCounts {
		if knownTags[tag] {
			result.InVocabulary[tag] = count
			continue
		}
		if target, ok := tax.Synonyms[tag]; ok {
			result.NeedsNormalization[tag] = target
			continue
		}
		if tag == "untagged" {
			continue
		}
		switch {
		case count >= 3:
			result.FrequentUnknown[tag] = count
		case count == 2:
			result.Moderate[tag] = count
		default:
			result.Singletons[tag] = count
		}
	}

	return result
}

var tagsRegexp = regexp.MustCompile(`tags: (\[.*?\])`)

func ApplySynonyms(knowledgeDir string, synonyms map[string]string) (int, error) {
	if len(synonyms) == 0 {
		return 0, nil
	}

	normalized := 0

	err := filepath.WalkDir(knowledgeDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		if skipFiles[entry.Name()] {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		contentStr := string(content)

		if !strings.Contains(contentStr, "tags:") {
			return nil
		}

		match := tagsRegexp.FindStringSubmatch(contentStr)
		if len(match) < 2 {
			return nil
		}

		var tags []string
		if err := json.Unmarshal([]byte(match[1]), &tags); err != nil {
			return nil
		}

		var newTags []string
		changed := false
		seen := map[string]bool{}

		for _, tag := range tags {
			resolvedTag := tag
			if target, ok := synonyms[tag]; ok {
				resolvedTag = target
				changed = true
			}
			if !seen[resolvedTag] {
				newTags = append(newTags, resolvedTag)
				seen[resolvedTag] = true
			} else {
				changed = true
			}
		}

		if !changed {
			return nil
		}

		newTagsJSON, _ := json.Marshal(newTags)
		newContent := strings.Replace(contentStr, match[0], "tags: "+string(newTagsJSON), 1)

		if err := os.WriteFile(path, []byte(newContent), 0o644); err != nil {
			return nil
		}
		normalized++
		return nil
	})

	return normalized, err
}

func FindSynonymCandidates(tagCounts map[string]int, synonyms map[string]string) [][2]string {
	tags := make([]string, 0, len(tagCounts))
	for tag := range tagCounts {
		tags = append(tags, tag)
	}

	var candidates [][2]string
	seen := map[string]bool{}

	for idx, tag1 := range tags {
		if _, ok := synonyms[tag1]; ok {
			continue
		}
		for _, tag2 := range tags[idx+1:] {
			if _, ok := synonyms[tag2]; ok {
				continue
			}
			if seen[tag1] || seen[tag2] {
				continue
			}
			if (strings.Contains(tag1, tag2) || strings.Contains(tag2, tag1)) &&
				intAbs(len(tag1)-len(tag2)) <= 5 {
				candidates = append(candidates, [2]string{tag1, tag2})
				seen[tag1] = true
				seen[tag2] = true
			}
		}
	}
	return candidates
}

func intAbs(number int) int {
	if number < 0 {
		return -number
	}
	return number
}
