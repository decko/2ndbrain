package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/config"
	"github.com/decko/2ndbrain/internal/defaults"
)

var initCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Initialize a new knowledge base",
	Long:  "Initialize a knowledge base at the given path (default: current directory).",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(command *cobra.Command, args []string) error {
	targetPath := "."
	if len(args) > 0 {
		targetPath = args[0]
	}

	absPath, err := filepath.Abs(targetPath)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	knowledgePath := filepath.Join(absPath, "knowledge")
	localConfigDir := filepath.Join(absPath, config.DirName)

	fmt.Printf("Initializing knowledge base at %s\n\n", absPath)

	subdirs := []string{
		"bookmarks",
		"transcripts",
		"thinktank",
	}
	for _, subdir := range subdirs {
		dir := filepath.Join(knowledgePath, subdir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
		log.Info("Created", "dir", filepath.Join("knowledge", subdir))
	}

	if err := os.MkdirAll(localConfigDir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	writeDefault := func(filename string, content []byte) error {
		path := filepath.Join(localConfigDir, filename)
		if _, err := os.Stat(path); err == nil {
			log.Info("Config exists, skipping", "file", filename)
			return nil
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", filename, err)
		}
		log.Info("Wrote default config", "file", filename)
		return nil
	}

	if err := writeDefault("ingestion-rules.yaml", defaults.IngestionRules); err != nil {
		return err
	}
	if err := writeDefault("taxonomy.yaml", defaults.Taxonomy); err != nil {
		return err
	}

	wikiDataDir := filepath.Join(localConfigDir, "wiki", "pages", "home")
	if err := os.MkdirAll(wikiDataDir, 0o755); err != nil {
		return fmt.Errorf("create wiki data dir: %w", err)
	}

	homePath := filepath.Join(wikiDataDir, "document.md")
	if _, err := os.Stat(homePath); os.IsNotExist(err) {
		homeContent := "# Welcome to 2ndbrain\n\nYour personal knowledge base.\n\nBrowse your knowledge in the sidebar, or use the search.\n"
		if err := os.WriteFile(homePath, []byte(homeContent), 0o644); err != nil {
			return fmt.Errorf("write homepage: %w", err)
		}
		log.Info("Created wiki homepage")
	}

	cfg := &config.Config{KnowledgeDir: knowledgePath}
	if err := config.Save(localConfigDir, cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	log.Info("Saved config", "knowledge_dir", knowledgePath)

	fmt.Printf("\nKnowledge base ready at %s\n", knowledgePath)
	fmt.Printf("Config saved to %s\n", localConfigDir)
	return nil
}
