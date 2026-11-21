// Copyright The ZTA Core Distro Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ztacore-distro/ztacore-distro/cli/ztactl/internal/helm"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy ZTA Core Distro to cluster",
	Long: `Deploy ZTA Core Distro Helm chart to a target cluster with
environment-specific values.

Examples:
  ztactl deploy -f values-prod.yaml
  ztactl deploy -f values-sipr.yaml
  ztactl deploy -f values-nipr.yaml --release ztacore --namespace ztacore --dry-run`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true

		valuesFile, _ := cmd.Flags().GetString("values")
		release, _ := cmd.Flags().GetString("release")
		namespace, _ := cmd.Flags().GetString("namespace")
		chart, _ := cmd.Flags().GetString("chart")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		if valuesFile == "" {
			return fmt.Errorf("values file is required (--values)")
		}

		fmt.Printf("Deploying ZTA Core Distro...\n")
		fmt.Printf("  Release: %s\n", release)
		fmt.Printf("  Namespace: %s\n", namespace)
		fmt.Printf("  Chart: %s\n", chart)
		fmt.Printf("  Values file: %s\n", valuesFile)
		fmt.Printf("  Dry run: %v\n", dryRun)

		if err := helm.InstallChart(cmd.Context(), chart, release, namespace, valuesFile, dryRun); err != nil {
			return fmt.Errorf("failed to deploy ZTA Core Distro: %w", err)
		}

		fmt.Printf("Deploy complete.\n")
		return nil
	},
}

func init() {
	deployCmd.Flags().StringP("values", "f", "", "Path to values file")
	deployCmd.Flags().StringP("chart", "", "../charts/ztacore", "Path to the ZTA Core Distro Helm chart")
	deployCmd.Flags().StringP("release", "", "ztacore", "Helm release name")
	deployCmd.Flags().StringP("namespace", "", "ztacore", "Kubernetes namespace for the release")
	deployCmd.Flags().StringP("overlay", "o", "", "Kustomize overlay (reserved; use --values for environment-specific values)")
	deployCmd.Flags().BoolP("dry-run", "d", false, "Perform dry run without deploying")
}
