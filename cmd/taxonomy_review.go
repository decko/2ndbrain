package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/taxonomy"
)

var taxonomyReviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Show tag drift, synonyms, and suggestions",
	RunE:  runTaxonomyReview,
}

func init() {
	taxonomyCmd.AddCommand(taxonomyReviewCmd)
}

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	countStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
)

func runTaxonomyReview(command *cobra.Command, args []string) error {
	taxonomyPath := filepath.Join(configDir, "taxonomy.yaml")
	taxData, err := os.ReadFile(taxonomyPath)
	if err != nil {
		return fmt.Errorf("read taxonomy: %w", err)
	}
	tax, err := taxonomy.LoadTaxonomy(taxData)
	if err != nil {
		return fmt.Errorf("parse taxonomy: %w", err)
	}

	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	tagCounts, _ := taxonomy.ScanTags(absKnowledgeDir)
	suggestedCats := taxonomy.ScanSuggestedCategories(absKnowledgeDir)
	classified := tax.ClassifyTags(tagCounts)

	fmt.Println(headerStyle.Render("=== Taxonomy Review ==="))
	fmt.Printf("Known tags: %s\n", countStyle.Render(fmt.Sprintf("%d", len(tax.Tags))))
	fmt.Printf("Synonyms: %s\n", countStyle.Render(fmt.Sprintf("%d", len(tax.Synonyms))))
	fmt.Printf("Categories: %s\n", countStyle.Render(fmt.Sprintf("%d", len(tax.Categories))))
	fmt.Printf("Tags in use: %s\n", countStyle.Render(fmt.Sprintf("%d", len(tagCounts))))
	fmt.Println()

	if len(suggestedCats) > 0 {
		fmt.Println(headerStyle.Render(fmt.Sprintf("== Suggested new categories (%d) ==", len(suggestedCats))))
		fmt.Println("  These were proposed by the AI during enrichment:")
		sorted := sortedMapKeys(suggestedCats)
		for _, cat := range sorted {
			fmt.Printf("  %3d  %s\n", suggestedCats[cat], cat)
		}
		fmt.Println("  → To add: edit config/taxonomy.yaml and add to categories list")
		fmt.Println()
	}

	if len(classified.NeedsNormalization) > 0 {
		fmt.Println(warnStyle.Render(fmt.Sprintf("== Needs normalization (%d tags) ==", len(classified.NeedsNormalization))))
		fmt.Println("  Run: 2ndbrain taxonomy apply")
		fmt.Println()
		sortedTags := make([]string, 0, len(classified.NeedsNormalization))
		for tag := range classified.NeedsNormalization {
			sortedTags = append(sortedTags, tag)
		}
		sort.Strings(sortedTags)
		for _, tag := range sortedTags {
			fmt.Printf("  %s (%d) → %s\n", tag, tagCounts[tag], classified.NeedsNormalization[tag])
		}
		fmt.Println()
	}

	if len(classified.FrequentUnknown) > 0 {
		fmt.Println(headerStyle.Render(fmt.Sprintf("== Promote to vocabulary? (%d tags with 3+ articles) ==", len(classified.FrequentUnknown))))
		type tagCount struct {
			tag   string
			count int
		}
		var sorted []tagCount
		for tag, count := range classified.FrequentUnknown {
			sorted = append(sorted, tagCount{tag, count})
		}
		sort.Slice(sorted, func(idx, jdx int) bool { return sorted[idx].count > sorted[jdx].count })
		for _, tc := range sorted {
			fmt.Printf("  %3d  %s\n", tc.count, tc.tag)
		}
		fmt.Println()
	}

	if len(classified.Moderate) > 0 {
		fmt.Println(headerStyle.Render(fmt.Sprintf("== Watch list (%d tags with 2 articles) ==", len(classified.Moderate))))
		sortedTags := sortedMapKeys(classified.Moderate)
		for _, tag := range sortedTags {
			fmt.Printf("    2  %s\n", tag)
		}
		fmt.Println()
	}

	if len(classified.Singletons) > 0 {
		fmt.Println(headerStyle.Render(fmt.Sprintf("== Singletons (%d tags with 1 article) ==", len(classified.Singletons))))
		fmt.Println("  Consider removing or merging. Showing first 30:")
		sortedTags := sortedMapKeys(classified.Singletons)
		limit := 30
		if len(sortedTags) < limit {
			limit = len(sortedTags)
		}
		for _, tag := range sortedTags[:limit] {
			fmt.Printf("    1  %s\n", tag)
		}
		if len(sortedTags) > 30 {
			fmt.Printf("  ... and %d more\n", len(sortedTags)-30)
		}
		fmt.Println()
	}

	candidates := taxonomy.FindSynonymCandidates(tagCounts, tax.Synonyms)
	fmt.Println(headerStyle.Render("== Possible synonym candidates =="))
	if len(candidates) == 0 {
		fmt.Println("  None found")
	} else {
		for _, pair := range candidates {
			fmt.Printf("  %s (%d) ↔ %s (%d)\n", pair[0], tagCounts[pair[0]], pair[1], tagCounts[pair[1]])
		}
	}
	fmt.Println()

	fmt.Println(headerStyle.Render("== Summary =="))
	fmt.Printf("  In vocabulary:      %d\n", len(classified.InVocabulary))
	fmt.Printf("  Needs normalization: %d\n", len(classified.NeedsNormalization))
	totalUnknown := len(classified.FrequentUnknown) + len(classified.Moderate) + len(classified.Singletons)
	fmt.Printf("  Unknown:            %d\n", totalUnknown)
	fmt.Printf("  Singletons:         %d\n", len(classified.Singletons))

	return nil
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
