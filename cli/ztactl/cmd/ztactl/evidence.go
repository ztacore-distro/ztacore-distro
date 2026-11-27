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
	"os"

	"github.com/spf13/cobra"

	"github.com/ztacore-distro/ztacore-distro/cli/ztactl/internal/policy"
)

var evidenceCmd = &cobra.Command{
	Use:   "evidence",
	Short: "Generate OSCAL policy evidence",
	Long: `Generate OSCAL component definition from collected policy evidence.

This generates an OSCAL component definition for NIST 800-53 Rev 5 control
mappings from Gatekeeper, Cedar, Cilium, and SPIRE policies.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true

		outputFile, _ := cmd.Flags().GetString("output")
		fipsInput, _ := cmd.Flags().GetString("fips-input")

		evidence, err := policy.GenerateEvidence()
		if err != nil {
			return fmt.Errorf("failed to generate OSCAL policy evidence: %w", err)
		}
		if fipsInput != "" {
			merged, err := mergeFipsEvidenceIntoOscal([]byte(evidence), fipsInput)
			if err != nil {
				return fmt.Errorf("failed to merge FIPS evidence: %w", err)
			}
			evidence = string(merged)
		}

		fmt.Println("Generating OSCAL policy evidence...")
		fmt.Println(evidence)

		if outputFile != "" {
			if err := os.WriteFile(outputFile, []byte(evidence), 0o644); err != nil {
				return fmt.Errorf("failed to write evidence: %w", err)
			}
			fmt.Printf("  Written to: %s\n", outputFile)
		}

		fmt.Println("Evidence generation complete.")
		return nil
	},
}

func init() {
	evidenceCmd.Flags().StringP("output", "o", "", "Output file for OSCAL component definition (JSON)")
	evidenceCmd.Flags().String("fips-input", "", "Optional fips-evidence.json to merge into the OSCAL evidence")
}
