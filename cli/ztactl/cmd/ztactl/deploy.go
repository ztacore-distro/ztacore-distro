package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy ZTA Core Distro to cluster",
	Long: `Deploy ZTA Core Distro Helm chart to a target cluster with
environment-specific Kustomize overlays.

Examples:
  ztactl deploy -f values-prod.yaml --overlay prod
  ztactl deploy -f values-sipr.yaml --overlay sipr
  ztactl deploy -f values-nipr.yaml --overlay nipr --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		valuesFile, _ := cmd.Flags().GetString("values")
		overlay, _ := cmd.Flags().GetString("overlay")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		fmt.Printf("Deploying ZTA Core Distro...\n")
		fmt.Printf("  Values file: %s\n", valuesFile)
		fmt.Printf("  Overlay: %s\n", overlay)
		fmt.Printf("  Dry run: %v\n", dryRun)

		if valuesFile == "" {
			return fmt.Errorf("values file is required (--values)")
		}

		fmt.Println("Deploy complete (simulated - run helm directly for production)")
		return nil
	},
}

func init() {
	deployCmd.Flags().StringP("values", "f", "", "Path to values file")
	deployCmd.Flags().StringP("overlay", "o", "prod", "Kustomize overlay (dev/staging/prod/sipr/nipr)")
	deployCmd.Flags().BoolP("dry-run", "d", false, "Perform dry run without deploying")
}
