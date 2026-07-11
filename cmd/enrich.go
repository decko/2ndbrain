package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/config"
	"github.com/decko/2ndbrain/internal/enrich"
	"github.com/decko/2ndbrain/internal/okf"
	"github.com/decko/2ndbrain/internal/taxonomy"
)

const defaultEnrichModel = "claude-sonnet-5"

var modelFlag string

var enrichCmd = &cobra.Command{
	Use:   "enrich <file>",
	Short: "AI-enrich an OKF file with summary, tags, and key points",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnrich,
}

func init() {
	rootCmd.AddCommand(enrichCmd)
	enrichCmd.Flags().StringVar(&modelFlag, "model", "", "AI model (default: claude-sonnet-5)")
}

func resolveModel() string {
	if modelFlag != "" {
		return modelFlag
	}
	if envModel := os.Getenv("ENRICH_MODEL"); envModel != "" {
		return envModel
	}
	cfg, err := config.Load()
	if err == nil && cfg != nil && cfg.EnrichModel != "" {
		return cfg.EnrichModel
	}
	return defaultEnrichModel
}

func runEnrich(command *cobra.Command, args []string) error {
	filePath := args[0]
	model := resolveModel()
	return enrichFile(filePath, model)
}

func enrichFile(filePath string, model string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", filePath, err)
	}
	content := string(data)

	doc, err := okf.ParseDocument(data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", filePath, err)
	}

	if strings.Contains(content, "# Summary") {
		log.Info("Already enriched, skipping", "file", filepath.Base(filePath))
		return nil
	}

	if !strings.Contains(content, "# Extracted Content") && !strings.Contains(content, "# Transcript") {
		log.Warn("No content found — run `2ndbrain extract` first", "file", filepath.Base(filePath))
		return nil
	}

	taxonomyPath := filepath.Join(configDir, "taxonomy.yaml")
	taxData, err := os.ReadFile(taxonomyPath)
	if err != nil {
		return fmt.Errorf("read taxonomy: %w", err)
	}
	tax, err := taxonomy.LoadTaxonomy(taxData)
	if err != nil {
		return fmt.Errorf("parse taxonomy: %w", err)
	}

	extractedContent := extractContent(content)
	wordCount := len(strings.Fields(extractedContent))

	if wordCount < 10 {
		log.Warn("Insufficient content, skipping", "file", filepath.Base(filePath), "words", wordCount)
		return nil
	}

	prompt := enrich.BuildPrompt(doc.Title, doc.Resource, extractedContent, tax.Categories, tax.Tags)

	log.Info("Enriching", "file", filepath.Base(filePath), "model", model, "words", wordCount)
	rawResponse, err := enrich.CallClaude(prompt, model)
	if err != nil {
		return fmt.Errorf("claude: %w", err)
	}

	result, err := enrich.ParseResponse(rawResponse)
	if err != nil {
		logFailedResponse(filePath, rawResponse)
		return fmt.Errorf("parse AI response: %w", err)
	}

	if err := enrich.ValidateResponse(result); err != nil {
		return fmt.Errorf("invalid AI response: %w", err)
	}

	result.Category, result.SuggestedCategory = enrich.ValidateCategory(result.Category, tax.Categories)
	result.Tags = enrich.NormalizeTags(result.Tags, tax.Synonyms)

	if err := enrich.ApplyEnrichment(filePath, result); err != nil {
		return fmt.Errorf("apply enrichment: %w", err)
	}

	log.Info("Enriched",
		"file", filepath.Base(filePath),
		"summary", truncateText(result.Summary, 80),
		"tags", strings.Join(result.Tags, ", "),
		"type", result.ContentType,
	)
	return nil
}

func extractContent(content string) string {
	for _, marker := range []string{"# Transcript\n", "# Extracted Content\n"} {
		idx := strings.Index(content, marker)
		if idx >= 0 {
			return content[idx+len(marker):]
		}
	}
	return ""
}

func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}

func logFailedResponse(filePath string, rawResponse string) {
	logDir := filepath.Join(configDir, "logs")
	os.MkdirAll(logDir, 0o755)
	logPath := filepath.Join(logDir, "enrich.log")

	entry := fmt.Sprintf("[%s] %s\n  Response: %s\n\n",
		time.Now().Format(time.RFC3339), filepath.Base(filePath),
		truncateText(strings.TrimSpace(rawResponse), 500))

	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer logFile.Close()
	logFile.WriteString(entry)

	log.Info("Failed response logged", "log", logPath)
}
