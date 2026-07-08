package cmd

import (
	"os"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	knowledgeDir string
	configDir    string
)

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
	rootCmd.PersistentFlags().StringVar(&configDir, "config-dir", "config", "Path to config directory")
}
