package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var enrichAllCmd = &cobra.Command{
	Use:   "all",
	Short: "AI-enrich all files with extracted content",
	RunE:  runEnrichAll,
}

func init() {
	enrichCmd.AddCommand(enrichAllCmd)
}

func runEnrichAll(command *cobra.Command, args []string) error {
	options, err := resolveEnrichOptions()
	if err != nil {
		return err
	}

	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	var filesToEnrich []string

	err = filepath.WalkDir(absKnowledgeDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		hasNeedsEnrichment := false
		hasContent := false
		hasSummary := false

		for scanner.Scan() {
			line := scanner.Text()
			if line == "needs_enrichment: true" {
				hasNeedsEnrichment = true
			}
			if line == "# Extracted Content" || line == "# Transcript" {
				hasContent = true
			}
			if line == "# Summary" {
				hasSummary = true
				break
			}
		}

		if hasNeedsEnrichment && hasContent && !hasSummary {
			filesToEnrich = append(filesToEnrich, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("scan knowledge dir: %w", err)
	}

	if len(filesToEnrich) == 0 {
		fmt.Println("Nothing to enrich.")
		return nil
	}

	log.Info("Files to enrich", "count", len(filesToEnrich), "model", options.Model)

	enriched := 0
	failed := 0
	for idx, filePath := range filesToEnrich {
		relPath, _ := filepath.Rel(absKnowledgeDir, filePath)
		fmt.Printf("\n[%d/%d] %s\n", idx+1, len(filesToEnrich), relPath)

		if err := command.Context().Err(); err != nil {
			return fmt.Errorf("enrich all: %w", err)
		}

		if err := enrichFile(command.Context(), filePath, options); err != nil {
			if command.Context().Err() != nil {
				return fmt.Errorf("enrich all: %w", command.Context().Err())
			}
			log.Error("Failed", "error", err)
			failed++
			continue
		}
		enriched++
	}

	fmt.Printf("\nDone: %d enriched, %d failed.\n", enriched, failed)
	return nil
}
