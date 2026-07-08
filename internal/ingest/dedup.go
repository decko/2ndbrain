package ingest

import (
	"bufio"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// IsAlreadyIngested walks knowledgeDir looking for .md files whose
// frontmatter (first 20 lines) contains rawURL.  For YouTube watch
// URLs it extracts the video ID so parameter variations still match.
func IsAlreadyIngested(rawURL string, knowledgeDir string) bool {
	searchTerm := rawURL

	if strings.Contains(rawURL, "youtube.com/watch") {
		parsed, err := url.Parse(rawURL)
		if err == nil {
			videoID := parsed.Query().Get("v")
			if videoID != "" {
				searchTerm = videoID
			}
		}
	}

	found := false
	filepath.WalkDir(knowledgeDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || found {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		linesRead := 0
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, searchTerm) {
				found = true
				return filepath.SkipAll
			}
			linesRead++
			if linesRead > 20 {
				break
			}
		}
		return nil
	})

	return found
}
