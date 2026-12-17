package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/config"
	"github.com/decko/2ndbrain/internal/enrich"
	"github.com/decko/2ndbrain/internal/okf"
	"github.com/decko/2ndbrain/internal/taxonomy"
)

var modelFlag string

var enrichCmd = &cobra.Command{
	Use:   "enrich <file>",
	Short: "AI-enrich an OKF file with summary, tags, and key points",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnrich,
}

func init() {
	rootCmd.AddCommand(enrichCmd)
	enrichCmd.PersistentFlags().StringVar(&modelFlag, "model", "", "AI model (or enrich_model in config)")
}

func resolveEnrichOptions() (enrich.ChatOptions, error) {
	options := enrich.ChatOptions{}

	cfg, err := config.LoadFrom(configDir)
	if err != nil {
		return options, fmt.Errorf("load config: %w", err)
	}
	if cfg != nil {
		options.Model = cfg.EnrichModel
		options.BaseURL = cfg.EnrichBaseURL
		options.APIKeyEnv = cfg.EnrichAPIKeyEnv
		if cfg.EnrichTimeoutSeconds > 0 {
			options.Timeout = time.Duration(cfg.EnrichTimeoutSeconds) * time.Second
		}
	}

	if envModel := os.Getenv("ENRICH_MODEL"); envModel != "" {
		options.Model = envModel
	}
	if envBaseURL := os.Getenv("ENRICH_BASE_URL"); envBaseURL != "" {
		options.BaseURL = envBaseURL
	}
	if envAPIKeyEnv := os.Getenv("ENRICH_API_KEY_ENV"); envAPIKeyEnv != "" {
		options.APIKeyEnv = envAPIKeyEnv
	}
	if envTimeout := os.Getenv("ENRICH_TIMEOUT_SECONDS"); envTimeout != "" {
		seconds, err := strconv.Atoi(envTimeout)
		if err != nil || seconds <= 0 {
			return options, fmt.Errorf("ENRICH_TIMEOUT_SECONDS must be a positive integer, got %q", envTimeout)
		}
		options.Timeout = time.Duration(seconds) * time.Second
	}

	if modelFlag != "" {
		options.Model = modelFlag
	}

	if strings.TrimSpace(options.Model) == "" {
		return options, fmt.Errorf("AI model not configured — set --model, ENRICH_MODEL, or enrich_model in %s", filepath.Join(configDir, "config.yaml"))
	}

	return options, nil
}

func runEnrich(command *cobra.Command, args []string) error {
	options, err := resolveEnrichOptions()
	if err != nil {
		return err
	}
	return enrichFile(command.Context(), args[0], options)
}

func enrichFile(ctx context.Context, filePath string, options enrich.ChatOptions) error {
	model := options.Model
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
	rawResponse, err := enrich.CompleteChat(ctx, prompt, options)
	if err != nil {
		return err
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
