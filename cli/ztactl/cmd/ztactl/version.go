package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  `Print version information for ztactl CLI.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("ztactl version %s\n", version)
		fmt.Printf("  commit: %s\n", commit)
		fmt.Printf("  date: %s\n", date)
		fmt.Printf("  built by: %s\n", builtBy)
	},
}
