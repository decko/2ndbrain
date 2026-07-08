package taxonomy

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	tagsLineRegexp     = regexp.MustCompile(`\[.*\]`)
	suggestedCatRegexp = regexp.MustCompile(`suggested_category:\s*(.+)`)
	skipFiles          = map[string]bool{"index.md": true, "log.md": true, "_template.md": true}
)

func ScanTags(knowledgeDir string) (map[string]int, map[string][]string) {
	tagCounts := map[string]int{}
	tagFiles := map[string][]string{}

	filepath.WalkDir(knowledgeDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		if skipFiles[entry.Name()] {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		lineScanner := bufio.NewScanner(file)
		for lineScanner.Scan() {
			line := lineScanner.Text()
			if !strings.HasPrefix(line, "tags:") {
				continue
			}
			match := tagsLineRegexp.FindString(line)
			if match == "" {
				break
			}
			var tags []string
			if err := json.Unmarshal([]byte(match), &tags); err != nil {
				break
			}
			for _, tag := range tags {
				tagCounts[tag]++
				tagFiles[tag] = append(tagFiles[tag], path)
			}
			break
		}
		return nil
	})

	return tagCounts, tagFiles
}

func ScanSuggestedCategories(knowledgeDir string) map[string]int {
	suggested := map[string]int{}

	filepath.WalkDir(knowledgeDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		if skipFiles[entry.Name()] {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		lineScanner := bufio.NewScanner(file)
		for lineScanner.Scan() {
			line := lineScanner.Text()
			matches := suggestedCatRegexp.FindStringSubmatch(line)
			if len(matches) == 2 {
				suggested[strings.TrimSpace(matches[1])]++
				break
			}
		}
		return nil
	})

	return suggested
}
