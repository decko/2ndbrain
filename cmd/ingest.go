package cmd

import "github.com/spf13/cobra"

var ingestCmd = &cobra.Command{
	Use:   "ingest",
	Short: "Ingest content into the knowledge base",
}

func init() {
	rootCmd.AddCommand(ingestCmd)
}
