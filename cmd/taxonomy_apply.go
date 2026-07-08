package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/taxonomy"
)

var taxonomyApplyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply synonym normalization to all knowledge files",
	RunE:  runTaxonomyApply,
}

func init() {
	taxonomyCmd.AddCommand(taxonomyApplyCmd)
}

func runTaxonomyApply(command *cobra.Command, args []string) error {
	taxonomyPath := filepath.Join(configDir, "taxonomy.yaml")
	taxData, err := os.ReadFile(taxonomyPath)
	if err != nil {
		return fmt.Errorf("read taxonomy: %w", err)
	}
	tax, err := taxonomy.LoadTaxonomy(taxData)
	if err != nil {
		return fmt.Errorf("parse taxonomy: %w", err)
	}

	if len(tax.Synonyms) == 0 {
		fmt.Println("No synonyms defined.")
		return nil
	}

	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	log.Info("Applying synonym normalization", "synonyms", len(tax.Synonyms))
	count, err := taxonomy.ApplySynonyms(absKnowledgeDir, tax.Synonyms)
	if err != nil {
		return fmt.Errorf("apply synonyms: %w", err)
	}

	fmt.Printf("Normalized tags in %d files.\n", count)
	return nil
}
