package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/decko/2ndbrain/internal/config"
)

var (
	knowledgeDir string
	configDir    string
)

var rootCmd = &cobra.Command{
	Use:   "2ndbrain",
	Short: "Personal knowledge base CLI",
	PersistentPreRunE: func(command *cobra.Command, args []string) error {
		if command.Name() == "init" || command.Name() == "version" || command.Name() == "help" {
			return nil
		}

		if !command.Flags().Changed("config-dir") {
			localDir := filepath.Join(".", config.DirName)
			if _, err := os.Stat(localDir); err == nil {
				configDir = localDir
			}
		}

		if !command.Flags().Changed("knowledge-dir") {
			cfg, err := config.LoadFrom(configDir)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			if cfg == nil || cfg.KnowledgeDir == "" {
				return fmt.Errorf("no knowledge dir configured — run: 2ndbrain init")
			}
			knowledgeDir = cfg.KnowledgeDir
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&knowledgeDir, "knowledge-dir", "", "Path to knowledge base directory")
	rootCmd.PersistentFlags().StringVar(&configDir, "config-dir", config.GlobalDir, "Path to config directory")
}
