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
	"strings"

	"github.com/spf13/cobra"
)

// BundleImage describes a single container image to be included in an air-gap bundle.
type BundleImage struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Digest     string `json:"digest,omitempty"`
}

// AirgapBundle is the manifest written by `ztactl bundle`.
type AirgapBundle struct {
	Version  string        `json:"version"`
	Images   []BundleImage `json:"images"`
	Charts   []string      `json:"charts,omitempty"`
	Manifest string        `json:"manifest"`
}

var bundleCmd = &cobra.Command{
	Use:   "bundle",
	Short: "Create an air-gap bundle manifest (oras-based)",
	Long: `Create an air-gap bundle manifest listing the container images and Helm
charts required to deploy ZTA Core Distro in a disconnected environment.

The manifest is written as JSON and can be consumed by oras to push/pull the
bundle into an OCI registry reachable from the air-gapped cluster.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true

		outputFile, _ := cmd.Flags().GetString("output")
		version, _ := cmd.Flags().GetString("version")

		if version == "" {
			version = "0.1.8-gtm"
		}

		bundle := AirgapBundle{
			Version: version,
			Images: []BundleImage{
				{Repository: "ghcr.io/ztacore-distro/spire-server", Tag: version},
				{Repository: "ghcr.io/ztacore-distro/cilium", Tag: version},
				{Repository: "ghcr.io/ztacore-distro/gatekeeper", Tag: version},
				{Repository: "ghcr.io/ztacore-distro/cedar-evaluator", Tag: version},
			},
			Charts:   []string{"charts/ztacore"},
			Manifest: "ztacore-airgap-bundle",
		}

		data, err := json.MarshalIndent(bundle, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal bundle: %w", err)
		}
		data = append(data, '\n')

		fmt.Println("Generating air-gap bundle manifest...")
		fmt.Printf("  version: %s\n", version)
		fmt.Printf("  images: %d\n", len(bundle.Images))

		if outputFile != "" {
			if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
				return fmt.Errorf("failed to create output dir: %w", err)
			}
			if err := os.WriteFile(outputFile, data, 0o644); err != nil {
				return fmt.Errorf("failed to write bundle: %w", err)
			}
			fmt.Printf("  Written to: %s\n", outputFile)
		} else {
			fmt.Print(string(data))
		}

		// Validate all image repositories are non-empty.
		for _, img := range bundle.Images {
			if strings.TrimSpace(img.Repository) == "" || strings.TrimSpace(img.Tag) == "" {
				return fmt.Errorf("invalid image entry: %+v", img)
			}
		}
		return nil
	},
}

func init() {
	bundleCmd.Flags().String("output", "", "Output file path for the bundle manifest (JSON)")
	bundleCmd.Flags().String("version", "", "Version tag for bundled images (default 0.1.8-gtm)")
}
