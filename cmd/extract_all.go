package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/enrich"
	"github.com/decko/2ndbrain/internal/okf"
)

var extractAllCmd = &cobra.Command{
	Use:   "all",
	Short: "Extract content for all files needing enrichment",
	RunE:  runExtractAll,
}

func init() {
	extractCmd.AddCommand(extractAllCmd)
}

func runExtractAll(command *cobra.Command, args []string) error {
	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	var filesToExtract []string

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

		for scanner.Scan() {
			line := scanner.Text()
			if line == "needs_enrichment: true" {
				hasNeedsEnrichment = true
			}
			if line == "# Extracted Content" || line == "# Transcript" {
				hasContent = true
				break
			}
		}

		if hasNeedsEnrichment && !hasContent {
			filesToExtract = append(filesToExtract, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("scan knowledge dir: %w", err)
	}

	if len(filesToExtract) == 0 {
		fmt.Println("Nothing to extract.")
		return nil
	}

	log.Info("Files to extract", "count", len(filesToExtract))

	extracted := 0
	failed := 0
	lastWasYouTube := false

	for idx, filePath := range filesToExtract {
		relPath, _ := filepath.Rel(absKnowledgeDir, filePath)
		fmt.Printf("\n[%d/%d] %s\n", idx+1, len(filesToExtract), relPath)

		isYouTube := fileHasYouTubeResource(filePath)
		if isYouTube && lastWasYouTube {
			log.Info("Pacing YouTube requests", "delay", "10s")
			time.Sleep(10 * time.Second)
		}

		if err := extractFile(filePath); err != nil {
			log.Error("Failed", "error", err)
			failed++
		} else {
			extracted++
		}
		lastWasYouTube = isYouTube
	}

	fmt.Printf("\nDone: %d extracted, %d failed.\n", extracted, failed)
	return nil
}

func fileHasYouTubeResource(filePath string) bool {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}
	doc, err := okf.ParseDocument(data)
	if err != nil {
		return false
	}
	return enrich.DetectStrategy(doc.Resource) == "youtube"
}
