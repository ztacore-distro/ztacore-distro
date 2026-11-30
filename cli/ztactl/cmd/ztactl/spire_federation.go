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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// FederationCluster describes a remote SPIRE trust domain to federate with.
type FederationCluster struct {
	TrustDomain string `json:"trustDomain"`
	BundleURL   string `json:"bundleUrl"`
}

// SpireFederationConfig is the manifest produced by `ztactl spire federation`.
type SpireFederationConfig struct {
	LocalTrustDomain string              `json:"localTrustDomain"`
	Clusters         []FederationCluster `json:"clusters"`
	AutoSync         bool                `json:"autoSync"`
}

var spireCmd = &cobra.Command{
	Use:   "spire",
	Short: "SPIRE identity and federation helpers",
}

var spireFederationCmd = &cobra.Command{
	Use:   "federation",
	Short: "Generate a multi-cluster SPIRE federation bundle config",
	Long: `Generate a JSON configuration describing remote SPIRE trust domains to
federate with, consumed by the spire-trust-bundle-sync operator for automated
multi-cluster SPIRE federation.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true

		outputFile, _ := cmd.Flags().GetString("output")
		localTD, _ := cmd.Flags().GetString("local-trust-domain")
		remote, _ := cmd.Flags().GetStringSlice("remote")

		if localTD == "" {
			localTD = "example.mil"
		}

		cfg := SpireFederationConfig{
			LocalTrustDomain: localTD,
			AutoSync:         true,
		}
		for _, r := range remote {
			parts := splitRemote(r)
			cfg.Clusters = append(cfg.Clusters, FederationCluster{
				TrustDomain: parts[0],
				BundleURL:   parts[1],
			})
		}

		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal federation config: %w", err)
		}
		data = append(data, '\n')

		fmt.Println("Generating SPIRE federation config...")
		fmt.Printf("  local trust domain: %s\n", localTD)
		fmt.Printf("  remote clusters: %d\n", len(cfg.Clusters))

		if outputFile != "" {
			if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
				return fmt.Errorf("failed to create output dir: %w", err)
			}
			if err := os.WriteFile(outputFile, data, 0o644); err != nil {
				return fmt.Errorf("failed to write config: %w", err)
			}
			fmt.Printf("  Written to: %s\n", outputFile)
		} else {
			fmt.Print(string(data))
		}
		return nil
	},
}

func splitRemote(s string) [2]string {
	// format: trustdomain=url
	parts := [2]string{s, ""}
	if i := indexOf(s, "="); i >= 0 {
		parts[0] = s[:i]
		parts[1] = s[i+1:]
	}
	return parts
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func init() {
	spireCmd.AddCommand(spireFederationCmd)
	spireFederationCmd.Flags().String("output", "", "Output file path (JSON)")
	spireFederationCmd.Flags().String("local-trust-domain", "example.mil", "Local SPIRE trust domain")
	spireFederationCmd.Flags().StringSlice("remote", nil, "Remote cluster as trustdomain=url (repeatable)")
}
