package cmd

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/enrich"
	"github.com/decko/2ndbrain/internal/ingest"
	"github.com/decko/2ndbrain/internal/okf"
)

var (
	autoApproveFlag bool
	extractFlag     bool
)

var ingestURLCmd = &cobra.Command{
	Use:   "url <url>",
	Short: "Ingest a single URL into the knowledge base",
	Args:  cobra.ExactArgs(1),
	RunE:  runIngestURL,
}

func init() {
	ingestCmd.AddCommand(ingestURLCmd)
	ingestURLCmd.Flags().BoolVar(&autoApproveFlag, "auto-approve", false, "Skip inbox")
	ingestURLCmd.Flags().BoolVar(&extractFlag, "extract", false, "Also extract content inline")
}

func runIngestURL(command *cobra.Command, args []string) error {
	rawURL := strings.TrimSpace(args[0])

	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	if ingest.IsAlreadyIngested(rawURL, absKnowledgeDir) {
		decodedURL, _ := url.QueryUnescape(rawURL)
		fmt.Printf("Already ingested: %s\n", decodedURL)
		return nil
	}

	rulesPath := filepath.Join(configDir, "ingestion-rules.yaml")
	rulesData, err := os.ReadFile(rulesPath)
	if err != nil {
		return fmt.Errorf("read rules: %w", err)
	}
	rules, err := ingest.ParseRules(rulesData)
	if err != nil {
		return fmt.Errorf("parse rules: %w", err)
	}

	strategy := enrich.DetectStrategy(rawURL)
	log.Info("Detected strategy", "strategy", strategy)

	var extracted *enrich.ExtractionResult
	if extractFlag {
		log.Info("Extracting content")
		extracted, err = enrich.Extract(rawURL)
		if err != nil {
			log.Warn("Extraction failed, creating stub", "error", err)
		}
	}

	title := titleFromExtraction(extracted, rawURL)

	section, category, docType := rules.Categorize(title, rawURL)
	if strategy == "youtube" {
		section = "transcripts"
		docType = "Transcript"
	}
	tags := rules.GuessTags(title, rawURL)
	slug := ingest.SlugFromTitle(title)

	cleanTitle := notificationCountRegexp.ReplaceAllString(title, "")
	cleanTitle = strings.TrimSpace(cleanTitle)
	cleanTitle = strings.ReplaceAll(cleanTitle, `"`, "'")

	parsed, _ := url.Parse(rawURL)
	hostname := ""
	if parsed != nil {
		hostname = parsed.Hostname()
	}

	status := "inbox"
	if autoApproveFlag {
		status = ""
	}

	doc := okf.Document{
		Type:            docType,
		Title:           cleanTitle,
		Description:     "Awaiting enrichment.",
		Resource:        rawURL,
		Tags:            tags,
		Status:          status,
		NeedsEnrichment: true,
		Timestamp:       time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}

	body := buildIngestBody(cleanTitle, hostname, rawURL, extracted, strategy)

	categoryDir := filepath.Join(absKnowledgeDir, section, category)
	writtenPath, err := okf.WriteDocument(categoryDir, slug, doc, body)
	if err != nil {
		return fmt.Errorf("write document: %w", err)
	}

	relPath, _ := filepath.Rel(absKnowledgeDir, writtenPath)
	statusLabel := "inbox"
	if autoApproveFlag {
		statusLabel = "auto-approved"
	}

	decodedURL, _ := url.QueryUnescape(rawURL)
	fmt.Printf("\nIngested [%s]:\n", statusLabel)
	fmt.Printf("  [%s] [%s/%s] %s\n", docType, section, category, cleanTitle)
	fmt.Printf("  %s\n", decodedURL)
	fmt.Printf("  → %s\n", relPath)
	if extracted != nil && extracted.Text != "" {
		fmt.Printf("  %d words extracted\n", extracted.Words)
	}
	fmt.Println("  needs_enrichment: true")
	return nil
}

func titleFromExtraction(extracted *enrich.ExtractionResult, rawURL string) string {
	if extracted != nil && extracted.Title != "" {
		return extracted.Title
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "Untitled"
	}
	pathSegment := parsed.Path
	if lastSlash := strings.LastIndex(pathSegment, "/"); lastSlash >= 0 {
		pathSegment = pathSegment[lastSlash+1:]
	}
	pathSegment, _ = url.QueryUnescape(pathSegment)
	pathSegment = strings.ReplaceAll(pathSegment, "-", " ")
	pathSegment = strings.ReplaceAll(pathSegment, "_", " ")
	pathSegment = strings.TrimSpace(pathSegment)
	if pathSegment == "" {
		return parsed.Hostname()
	}
	return pathSegment
}

func buildIngestBody(title string, hostname string, rawURL string,
	extracted *enrich.ExtractionResult, strategy string) string {

	var body strings.Builder

	if strategy == "youtube" && extracted != nil && extracted.Text != "" {
		fmt.Fprintf(&body, "# %s\n\n# Transcript\n\n%s\n", title, extracted.Text)
	} else if extracted != nil && extracted.Text != "" {
		fmt.Fprintf(&body, "# %s\n\nSource: [%s](%s)\n\n# Extracted Content\n\n%s\n",
			title, hostname, rawURL, extracted.Text)
	} else {
		fmt.Fprintf(&body, "# %s\n\nSource: [%s](%s)\n", title, hostname, rawURL)
	}

	return body.String()
}
