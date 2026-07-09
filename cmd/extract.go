package cmd

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/enrich"
	"github.com/decko/2ndbrain/internal/okf"
)

var extractCmd = &cobra.Command{
	Use:   "extract <file>",
	Short: "Extract content from a URL in an OKF file",
	Args:  cobra.ExactArgs(1),
	RunE:  runExtract,
}

func init() {
	rootCmd.AddCommand(extractCmd)
}

func runExtract(command *cobra.Command, args []string) error {
	filePath := args[0]
	return extractFile(filePath)
}

func extractFile(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", filePath, err)
	}
	content := string(data)

	doc, err := okf.ParseDocument(data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", filePath, err)
	}

	if doc.Resource == "" {
		return fmt.Errorf("no resource URL in %s", filePath)
	}

	if strings.Contains(content, "# Extracted Content") || strings.Contains(content, "# Transcript") {
		log.Info("Already has content, skipping", "file", filePath)
		return nil
	}

	strategy := enrich.DetectStrategy(doc.Resource)
	log.Info("Extracting", "file", filepath.Base(filePath), "strategy", strategy, "url", doc.Resource)

	result, err := enrich.Extract(doc.Resource)
	if err != nil {
		return fmt.Errorf("extract %s: %w", doc.Resource, err)
	}

	if result.Title != "" && (doc.Title == "" || doc.Title == "Untitled") {
		content = strings.Replace(content,
			fmt.Sprintf("title: %q", doc.Title),
			fmt.Sprintf("title: %q", result.Title), 1)
	}

	if strategy == "youtube" {
		if !strings.Contains(content, "language:") {
			content = strings.Replace(content, "timestamp:", fmt.Sprintf("language: %s\ntimestamp:", result.Language), 1)
		}
		if !strings.Contains(content, "words:") {
			content = strings.Replace(content, "timestamp:", fmt.Sprintf("words: %d\ntimestamp:", result.Words), 1)
		}
		content = strings.Replace(content, "type: Bookmark", "type: Transcript", 1)
	}

	endOfFrontmatter := strings.Index(content[4:], "\n---\n")
	if endOfFrontmatter == -1 {
		return fmt.Errorf("cannot find end of frontmatter in %s", filePath)
	}
	insertPoint := 4 + endOfFrontmatter + 5

	parsed, _ := url.Parse(doc.Resource)
	hostname := ""
	if parsed != nil {
		hostname = parsed.Hostname()
	}

	var section string
	if strategy == "youtube" {
		section = fmt.Sprintf("\n# %s\n\n# Transcript\n\n%s\n", result.Title, result.Text)
	} else {
		section = fmt.Sprintf("\n# %s\n\nSource: [%s](%s)\n\n# Extracted Content\n\n%s\n",
			result.Title, hostname, doc.Resource, result.Text)
	}

	content = content[:insertPoint] + section

	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", filePath, err)
	}

	log.Info("Extracted", "words", result.Words, "file", filepath.Base(filePath))
	return nil
}
