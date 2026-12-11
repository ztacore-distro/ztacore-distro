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
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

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
	Short: "Multi-cluster SPIRE federation helpers",
	Long: `Generate, apply, and verify multi-cluster SPIRE federation configuration.

Subcommands:
  create   Generate a federation config JSON (default)
  apply    Apply federation config to SPIRE server
  status   Check federation health
  sync     Sync trust bundles across clusters`,
}

var spireFederationCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Generate a multi-cluster SPIRE federation config",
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

var spireFederationApplyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply federation config to SPIRE server",
	Long: `Apply a federation configuration to the local SPIRE server by creating
federation relationships with each remote trust domain. Requires spire-server
CLI access.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true
		configFile, _ := cmd.Flags().GetString("config")
		socket, _ := cmd.Flags().GetString("socket")

		if socket == "" {
			socket = os.Getenv("SPIRE_SERVER_SOCKET")
			if socket == "" {
				socket = "/tmp/spire-server/private/api.sock"
			}
		}

		data, err := os.ReadFile(configFile)
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}

		var cfg SpireFederationConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("invalid config: %w", err)
		}

		fmt.Printf("Applying federation for trust domain: %s\n", cfg.LocalTrustDomain)
		fmt.Printf("  auto-sync: %t\n", cfg.AutoSync)

		for _, cluster := range cfg.Clusters {
			fmt.Printf("  Federating with %s (%s)...\n", cluster.TrustDomain, cluster.BundleURL)

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			// Use spire-server to create federation relationship.
			args := []string{"entry", "create",
				"-socketPath", socket,
				"-spiffeID", "spiffe://" + cluster.TrustDomain + "/spire/server",
				"-parentID", "spiffe://" + cfg.LocalTrustDomain + "/spire/server",
				"-selector", "spiffe_id:spiffe://" + cluster.TrustDomain + "/spire/server",
				"-federatesWith", cluster.TrustDomain,
			}
			cmd := exec.CommandContext(ctx, "spire-server", args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				fmt.Printf("    WARNING: %s: %s\n", err, strings.TrimSpace(string(out)))
			} else {
				fmt.Printf("    OK: %s\n", strings.TrimSpace(string(out)))
			}
		}

		// Generate trust bundle sync CRD for the operator.
		crdPath := filepath.Join(filepath.Dir(configFile), "trust-bundle-sync.yaml")
		crd := generateTrustBundleSyncCRD(cfg)
		if err := os.WriteFile(crdPath, []byte(crd), 0o644); err != nil {
			return fmt.Errorf("failed to write CRD: %w", err)
		}
		fmt.Printf("  Trust bundle sync CRD written to: %s\n", crdPath)

		return nil
	},
}

var spireFederationStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check federation health",
	Long:  "Check the health of SPIRE federation relationships by querying the SPIRE server.",
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true
		socket, _ := cmd.Flags().GetString("socket")

		if socket == "" {
			socket = os.Getenv("SPIRE_SERVER_SOCKET")
			if socket == "" {
				socket = "/tmp/spire-server/private/api.sock"
			}
		}

		fmt.Println("Checking SPIRE federation status...")

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		// List federation relationships.
		cmd2 := exec.CommandContext(ctx, "spire-server", "federation", "list",
			"-socketPath", socket,
		)
		out, err := cmd2.CombinedOutput()
		if err != nil {
			fmt.Printf("  ERROR: %v: %s\n", err, strings.TrimSpace(string(out)))
			return nil
		}

		fmt.Printf("  Federation relationships:\n%s\n", strings.TrimSpace(string(out)))

		// Get local trust bundle.
		bundleCmd := exec.CommandContext(ctx, "spire-server", "bundle", "show",
			"-socketPath", socket,
			"-format", "spiffe",
		)
		bundleOut, err := bundleCmd.CombinedOutput()
		if err != nil {
			fmt.Printf("  WARNING: could not retrieve trust bundle: %v\n", err)
		} else {
			fmt.Printf("  Local trust bundle: %d bytes\n", len(bundleOut))
		}

		return nil
	},
}

var spireFederationSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync trust bundles across federated clusters",
	Long: `Generate Kubernetes manifests for the SPIRETrustBundleSync operator
to automatically sync trust bundles across federated clusters.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true
		configFile, _ := cmd.Flags().GetString("config")
		outputDir, _ := cmd.Flags().GetString("output")

		if outputDir == "" {
			outputDir = "."
		}

		data, err := os.ReadFile(configFile)
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}

		var cfg SpireFederationConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("invalid config: %w", err)
		}

		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			return fmt.Errorf("failed to create output dir: %w", err)
		}

		// Generate a SPIRETrustBundleSync CR for each remote cluster.
		for i, cluster := range cfg.Clusters {
			crd := generateTrustBundleSyncCR(cfg.LocalTrustDomain, cluster, i)
			outFile := filepath.Join(outputDir, fmt.Sprintf("trust-bundle-sync-%s.yaml", cluster.TrustDomain))
			if err := os.WriteFile(outFile, []byte(crd), 0o644); err != nil {
				return fmt.Errorf("failed to write CRD: %w", err)
			}
			fmt.Printf("  Generated: %s\n", outFile)
		}

		fmt.Printf("Synced %d trust bundle configurations to %s\n", len(cfg.Clusters), outputDir)
		return nil
	},
}

func generateTrustBundleSyncCR(localTD string, cluster FederationCluster, index int) string {
	return fmt.Sprintf(`apiVersion: ztacore.io/v1alpha1
kind: SPIRETrustBundleSync
metadata:
  name: federate-%s
  namespace: ztacore-system
spec:
  localTrustDomain: %s
  remoteTrustDomain: %s
  bundleEndpoint: %s
  refreshInterval: 1h
  autoSync: true
`, cluster.TrustDomain, localTD, cluster.TrustDomain, cluster.BundleURL)
}

func generateTrustBundleSyncCRD(cfg SpireFederationConfig) string {
	var b strings.Builder
	for i, cluster := range cfg.Clusters {
		b.WriteString(generateTrustBundleSyncCR(cfg.LocalTrustDomain, cluster, i))
		b.WriteString("---\n")
	}
	return b.String()
}

func splitRemote(s string) [2]string {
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
	spireFederationCmd.AddCommand(spireFederationCreateCmd)
	spireFederationCmd.AddCommand(spireFederationApplyCmd)
	spireFederationCmd.AddCommand(spireFederationStatusCmd)
	spireFederationCmd.AddCommand(spireFederationSyncCmd)

	// Backward compat: `spire federation` defaults to create
	spireFederationCmd.RunE = spireFederationCreateCmd.RunE

	spireFederationCreateCmd.Flags().String("output", "", "Output file path (JSON)")
	spireFederationCreateCmd.Flags().String("local-trust-domain", "example.mil", "Local SPIRE trust domain")
	spireFederationCreateCmd.Flags().StringSlice("remote", nil, "Remote cluster as trustdomain=url (repeatable)")

	spireFederationApplyCmd.Flags().String("config", "", "Path to federation config JSON")
	spireFederationApplyCmd.Flags().String("socket", "", "SPIRE server socket path")

	spireFederationStatusCmd.Flags().String("socket", "", "SPIRE server socket path")

	spireFederationSyncCmd.Flags().String("config", "", "Path to federation config JSON")
	spireFederationSyncCmd.Flags().String("output", ".", "Output directory for sync manifests")
}