package cmd

import "github.com/spf13/cobra"

var taxonomyCmd = &cobra.Command{
	Use:   "taxonomy",
	Short: "Manage tag taxonomy",
}

func init() {
	rootCmd.AddCommand(taxonomyCmd)
}
