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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/spf13/cobra"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content/memory"
	"oras.land/oras-go/v2/registry/remote"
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
	Short: "Air-gap bundle tooling (oras-based)",
	Long: `Create, push, and pull air-gap bundles for disconnected deployments.

Subcommands:
  create  Generate a bundle manifest JSON file
  push    Push a bundle manifest to an OCI registry using oras
  pull    Pull a bundle manifest from an OCI registry using oras`,
}

var bundleCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an air-gap bundle manifest",
	Long: `Generate a JSON manifest listing the container images and Helm charts
required to deploy ZTA Core Distro in a disconnected environment.`,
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
				{Repository: "ghcr.io/ztacore-distro/classification-labeler", Tag: version},
				{Repository: "ghcr.io/ztacore-distro/spire-trust-bundle-sync", Tag: version},
				{Repository: "ghcr.io/ztacore-distro/policy-evidence-collector", Tag: version},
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

		for _, img := range bundle.Images {
			if strings.TrimSpace(img.Repository) == "" || strings.TrimSpace(img.Tag) == "" {
				return fmt.Errorf("invalid image entry: %+v", img)
			}
		}
		return nil
	},
}

var bundlePushCmd = &cobra.Command{
	Use:   "push <registry>",
	Short: "Push a bundle manifest to an OCI registry using oras",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		registry := args[0]
		bundleFile, _ := cmd.Flags().GetString("bundle")
		tag, _ := cmd.Flags().GetString("tag")

		if bundleFile == "" {
			return fmt.Errorf("--bundle is required")
		}
		if tag == "" {
			tag = "latest"
		}

		data, err := os.ReadFile(bundleFile)
		if err != nil {
			return fmt.Errorf("failed to read bundle: %w", err)
		}

		var bundle AirgapBundle
		if err := json.Unmarshal(data, &bundle); err != nil {
			return fmt.Errorf("invalid bundle JSON: %w", err)
		}

		fmt.Printf("Pushing bundle to %s:%s ...\n", registry, tag)

		// Use oras to push the bundle as an OCI artifact.
		ctx := context.Background()
		repo, err := remote.NewRepository(registry)
		if err != nil {
			return fmt.Errorf("failed to create registry client: %w", err)
		}

		memStore := memory.New()
		mediaType := "application/vnd.ztacore.bundle.manifest.v1+json"

		// Create descriptor for the bundle content.
		desc := ocispec.Descriptor{
			MediaType: mediaType,
			Digest:    digest.FromBytes(data),
			Size:      int64(len(data)),
		}

		// Push content to memory store.
		if err := memStore.Push(ctx, desc, bytes.NewReader(data)); err != nil {
			return fmt.Errorf("failed to push to memory store: %w", err)
		}

		// Pack as OCI manifest.
		manifest, err := oras.PackManifest(ctx, memStore, oras.PackManifestVersion1_1, mediaType, oras.PackManifestOptions{
			Layers: []ocispec.Descriptor{desc},
		})
		if err != nil {
			return fmt.Errorf("failed to pack manifest: %w", err)
		}

		if err := memStore.Tag(ctx, manifest, tag); err != nil {
			return fmt.Errorf("failed to tag manifest: %w", err)
		}

		// Copy to remote registry.
		_, err = oras.Copy(ctx, memStore, tag, repo, tag, oras.DefaultCopyOptions)
		if err != nil {
			return fmt.Errorf("failed to push to registry: %w", err)
		}

		fmt.Printf("  Pushed: %s:%s\n", registry, tag)
		fmt.Printf("  Manifest digest: %s\n", manifest.Digest)
		return nil
	},
}

var bundlePullCmd = &cobra.Command{
	Use:   "pull <registry>",
	Short: "Pull a bundle manifest from an OCI registry using oras",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		registry := args[0]
		outputDir, _ := cmd.Flags().GetString("output")
		tag, _ := cmd.Flags().GetString("tag")

		if outputDir == "" {
			outputDir = "."
		}
		if tag == "" {
			tag = "latest"
		}

		fmt.Printf("Pulling bundle from %s:%s ...\n", registry, tag)

		ctx := context.Background()
		repo, err := remote.NewRepository(registry)
		if err != nil {
			return fmt.Errorf("failed to create registry client: %w", err)
		}

		memStore := memory.New()
		_, err = oras.Copy(ctx, repo, tag, memStore, tag, oras.DefaultCopyOptions)
		if err != nil {
			return fmt.Errorf("failed to pull from registry: %w", err)
		}

		// Write the bundle to disk.
		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			return fmt.Errorf("failed to create output dir: %w", err)
		}
		outFile := filepath.Join(outputDir, "bundle.json")

		// Fetch the manifest content from the store
		manifestDesc, err := memStore.Resolve(ctx, tag)
		if err != nil {
			return fmt.Errorf("failed to resolve manifest: %w", err)
		}

		rc, err := memStore.Fetch(ctx, manifestDesc)
		if err != nil {
			return fmt.Errorf("failed to fetch manifest: %w", err)
		}
		defer rc.Close()

		data := make([]byte, manifestDesc.Size)
		if _, err := rc.Read(data); err != nil {
			// Read might return io.EOF, check if we got all data
			if err.Error() != "EOF" {
				return fmt.Errorf("failed to read manifest: %w", err)
			}
		}

		if err := os.WriteFile(outFile, data, 0o644); err != nil {
			return fmt.Errorf("failed to write bundle: %w", err)
		}

		fmt.Printf("  Pulled to: %s\n", outFile)
		return nil
	},
}

func init() {
	bundleCmd.AddCommand(bundleCreateCmd)
	bundleCmd.AddCommand(bundlePushCmd)
	bundleCmd.AddCommand(bundlePullCmd)

	bundleCreateCmd.Flags().String("output", "", "Output file path for the bundle manifest (JSON)")
	bundleCreateCmd.Flags().String("version", "", "Version tag for bundled images (default 0.1.8-gtm)")

	bundlePushCmd.Flags().String("bundle", "", "Path to bundle manifest JSON file")
	bundlePushCmd.Flags().String("tag", "latest", "OCI artifact tag")

	bundlePullCmd.Flags().String("output", ".", "Output directory for pulled bundle")
	bundlePullCmd.Flags().String("tag", "latest", "OCI artifact tag")
}