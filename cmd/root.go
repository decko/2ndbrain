package cmd

import (
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	knowledgeDir string
	configDir    string
)

var defaultConfigDir = filepath.Join(os.Getenv("HOME"), ".2ndbrain")

var rootCmd = &cobra.Command{
	Use:   "2ndbrain",
	Short: "Personal knowledge base CLI",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&knowledgeDir, "knowledge-dir", "knowledge", "Path to knowledge base directory")
	rootCmd.PersistentFlags().StringVar(&configDir, "config-dir", defaultConfigDir, "Path to config directory")
}
