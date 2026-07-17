package cmd

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/ingest"
	"github.com/decko/2ndbrain/internal/okf"
)

var (
	writeFlag     bool
	ffProfileFlag string
)

var ingestTabsCmd = &cobra.Command{
	Use:   "tabs",
	Short: "Ingest new Firefox tabs into the knowledge base",
	RunE:  runIngestTabs,
}

func init() {
	ingestCmd.AddCommand(ingestTabsCmd)
	ingestTabsCmd.Flags().BoolVar(&writeFlag, "write", false, "Write new concepts to knowledge base (default: dry run)")
	ingestTabsCmd.Flags().StringVar(&ffProfileFlag, "firefox-profile", "", "Firefox profile directory (auto-detected if not set)")
}

var (
	badgeNew  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")).Render("[NEW]")
	badgeAuto = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14")).Render("[AUTO]")
)

var notificationCountRegexp = regexp.MustCompile(`^\(\d+\)\s*`)

func detectFirefoxProfile() string {
	firefoxDir := filepath.Join(os.Getenv("HOME"), ".mozilla", "firefox")
	entries, err := os.ReadDir(firefoxDir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".default-release") {
			return filepath.Join(firefoxDir, entry.Name())
		}
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.Contains(entry.Name(), ".default") {
			return filepath.Join(firefoxDir, entry.Name())
		}
	}
	return ""
}

func runIngestTabs(command *cobra.Command, args []string) error {
	profile := ffProfileFlag
	if profile == "" {
		profile = detectFirefoxProfile()
		if profile == "" {
			return fmt.Errorf("no Firefox profile found — use --firefox-profile to specify one")
		}
	}
	recoveryPath := filepath.Join(profile, "sessionstore-backups", "recovery.jsonlz4")

	if _, err := os.Stat(recoveryPath); os.IsNotExist(err) {
		return fmt.Errorf("firefox recovery file not found: %s", recoveryPath)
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

	log.Info("Parsing Firefox tabs", "file", recoveryPath)
	tabs, err := ingest.ParseFirefoxTabs(recoveryPath)
	if err != nil {
		return fmt.Errorf("parse tabs: %w", err)
	}
	log.Info("Found tabs", "count", len(tabs))

	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	log.Info("Checking for new tabs")
	type candidateTab struct {
		ingest.Tab
		AutoApprove bool
	}
	var newTabs []candidateTab
	skippedCount := 0
	knownCount := 0

	for _, tab := range tabs {
		if rules.ShouldSkip(tab.URL) {
			skippedCount++
			continue
		}
		if ingest.IsAlreadyIngested(tab.URL, absKnowledgeDir) {
			knownCount++
			continue
		}
		newTabs = append(newTabs, candidateTab{
			Tab:         tab,
			AutoApprove: rules.IsAutoApprove(tab.URL),
		})
	}

	log.Info("Tab analysis", "skipped", skippedCount, "known", knownCount, "new", len(newTabs))

	if len(newTabs) == 0 {
		fmt.Println("Nothing new to ingest.")
		return nil
	}

	if !writeFlag {
		fmt.Printf("\nDry run — %d new tabs would be ingested:\n\n", len(newTabs))
		for _, tab := range newTabs {
			section, category, docType := rules.Categorize(tab.Title, tab.URL)
			badge := badgeNew
			if tab.AutoApprove {
				badge = badgeAuto
			}
			decodedURL, _ := url.QueryUnescape(tab.URL)
			if len(decodedURL) > 120 {
				decodedURL = decodedURL[:120]
			}
			titleDisplay := tab.Title
			if len(titleDisplay) > 65 {
				titleDisplay = titleDisplay[:65]
			}
			fmt.Printf("  %s [%s] [%s/%s] %s\n", badge, docType, section, category, titleDisplay)
			fmt.Printf("    %s\n", decodedURL)
		}
		fmt.Printf("\nRun with --write to ingest.\n")
		return nil
	}

	log.Info("Ingesting new tabs", "count", len(newTabs))
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	autoCount := 0

	for _, tab := range newTabs {
		section, category, docType := rules.Categorize(tab.Title, tab.URL)
		tags := rules.GuessTags(tab.Title, tab.URL)
		slug := ingest.SlugFromTitle(tab.Title)

		cleanTitle := notificationCountRegexp.ReplaceAllString(tab.Title, "")
		cleanTitle = strings.TrimSpace(cleanTitle)
		cleanTitle = strings.ReplaceAll(cleanTitle, `"`, "'")

		parsed, _ := url.Parse(tab.URL)
		hostname := ""
		if parsed != nil {
			hostname = parsed.Hostname()
		}

		status := "inbox"
		if tab.AutoApprove {
			status = ""
			autoCount++
		}

		doc := okf.Document{
			Type:            docType,
			Title:           cleanTitle,
			Description:     "Bookmarked from Firefox tabs.",
			Resource:        tab.URL,
			Tags:            tags,
			Status:          status,
			NeedsEnrichment: true,
			Timestamp:       timestamp,
		}
		body := fmt.Sprintf("# %s\n\nSource: [%s](%s)\n", cleanTitle, hostname, tab.URL)

		categoryDir := filepath.Join(absKnowledgeDir, section, category)
		writtenPath, err := okf.WriteDocument(categoryDir, slug, doc, body)
		if err != nil {
			log.Error("Failed to write", "tab", cleanTitle, "error", err)
			continue
		}

		relPath, _ := filepath.Rel(absKnowledgeDir, writtenPath)
		destination := "inbox"
		if tab.AutoApprove {
			destination = "auto"
		}
		log.Info("Ingested", "dest", destination, "path", relPath)
	}

	inboxCount := len(newTabs) - autoCount
	fmt.Printf("\nIngested %d tabs (%d to inbox, %d auto-approved).\n", len(newTabs), inboxCount, autoCount)
	if inboxCount > 0 {
		fmt.Println("Review at http://localhost:8080/inbox/")
	}
	return nil
}
