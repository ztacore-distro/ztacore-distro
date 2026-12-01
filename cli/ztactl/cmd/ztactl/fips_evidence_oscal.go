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
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

const fipsEvidenceDisclaimerDefault = "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."

type fipsEvidenceInput struct {
	SchemaVersion int    `json:"schemaVersion"`
	GitSha        string `json:"gitSha"`
	Profile       string `json:"profile"`
	ChartVersion  string `json:"chartVersion"`
	Disclaimer    string `json:"disclaimer"`
	Components    []struct {
		Name       string         `json:"name"`
		Type       string         `json:"type"`
		ClaimLevel string         `json:"claimLevel"`
		Status     string         `json:"status"`
		Image      map[string]any `json:"image"`
		Build      map[string]any `json:"build"`
	} `json:"components"`
	Checks []struct {
		ID        string `json:"id"`
		Component string `json:"component"`
		Level     string `json:"level"`
		Expected  any    `json:"expected"`
		Observed  any    `json:"observed"`
		Status    string `json:"status"`
	} `json:"checks"`
	Summary map[string]any `json:"summary"`
}

func uuid5(seed string) string {
	h := sha256.Sum256([]byte(seed))
	// Format as UUID-like deterministic string (matches python uuid5 only loosely; acceptable for CLI artifact)
	b := h[:]
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func fipsOscalBytes(inputPath string) ([]byte, error) {
	if err := validateFipsEvidenceStatuses(inputPath); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", inputPath, err)
	}
	var src fipsEvidenceInput
	if err2 := json.Unmarshal(raw, &src); err2 != nil {
		return nil, fmt.Errorf("parse %s: %w", inputPath, err2)
	}
	if src.GitSha == "" {
		src.GitSha = "unknown"
	}
	if src.Profile == "" {
		src.Profile = "unknown"
	}
	if src.ChartVersion == "" {
		src.ChartVersion = "0.0.0"
	}
	disclaimer := src.Disclaimer
	if disclaimer == "" {
		disclaimer = fipsEvidenceDisclaimerDefault
	}

	checksByComp := map[string][]struct {
		ID        string `json:"id"`
		Component string `json:"component"`
		Level     string `json:"level"`
		Expected  any    `json:"expected"`
		Observed  any    `json:"observed"`
		Status    string `json:"status"`
	}{}
	// re-parse checks into a typed slice for grouping
	type chkT = struct {
		ID        string `json:"id"`
		Component string `json:"component"`
		Level     string `json:"level"`
		Expected  any    `json:"expected"`
		Observed  any    `json:"observed"`
		Status    string `json:"status"`
	}
	var checks []chkT
	// re-unmarshal checks
	var tmp struct {
		Checks []chkT `json:"checks"`
	}
	_ = json.Unmarshal(raw, &tmp)
	checks = tmp.Checks
	for _, c := range checks {
		checksByComp[c.Component] = append(checksByComp[c.Component], c)
	}

	type prop struct {
		Name  string `json:"name"`
		NS    string `json:"ns"`
		Value string `json:"value"`
	}
	mkProp := func(name string, value any) prop {
		v := ""
		if value != nil {
			v = fmt.Sprint(value)
		}
		return prop{Name: name, NS: "https://ztacore.io/fips-evidence", Value: v}
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")

	oscalComps := []map[string]any{}
	for _, c := range src.Components {
		name := c.Name
		if name == "" {
			name = "unknown"
		}
		props := []prop{
			mkProp("fips-status", c.Status),
			mkProp("fips-claim-level", c.ClaimLevel),
			mkProp("component-type", c.Type),
		}
		if v, ok := c.Image["repository"]; ok && v != nil && fmt.Sprint(v) != "" {
			props = append(props, mkProp("image-repository", v))
		}
		if v, ok := c.Image["tag"]; ok && v != nil && fmt.Sprint(v) != "" {
			props = append(props, mkProp("image-tag", v))
		}
		if v, ok := c.Image["digest"]; ok && v != nil && fmt.Sprint(v) != "" {
			props = append(props, mkProp("image-digest", v))
		}
		if v, ok := c.Build["goFips140"]; ok && v != nil && fmt.Sprint(v) != "" {
			props = append(props, mkProp("go-fips140", v))
		}
		for _, chk := range checksByComp[name] {
			cid := chk.ID
			props = append(props, mkProp("check:"+cid+":status", chk.Status))
			if chk.Level != "" {
				props = append(props, mkProp("check:"+cid+":level", chk.Level))
			}
			if chk.Observed != nil {
				props = append(props, mkProp("check:"+cid+":observed", chk.Observed))
			}
		}
		oscalComps = append(oscalComps, map[string]any{
			"uuid":        uuid5("ztacore-fips:" + name),
			"type":        "software",
			"title":       name,
			"description": fmt.Sprintf("FIPS evidence status: %s; claim level %s. %s", c.Status, c.ClaimLevel, disclaimer),
			"props":       props,
		})
	}

	metaProps := []prop{
		mkProp("fips-evidence-disclaimer", disclaimer),
		mkProp("fips-profile", src.Profile),
		mkProp("git-sha", src.GitSha),
		mkProp("fips-schema-version", src.SchemaVersion),
	}
	// summary keys sorted
	summaryKeys := make([]string, 0, len(src.Summary))
	for k := range src.Summary {
		summaryKeys = append(summaryKeys, k)
	}
	sort.Strings(summaryKeys)
	for _, k := range []string{"pass", "fail", "unknown", "not_observed", "not_applicable"} {
		if v, ok := src.Summary[k]; ok {
			metaProps = append(metaProps, mkProp("summary:"+k, v))
		}
	}
	_ = summaryKeys

	doc := map[string]any{
		"component-definition": map[string]any{
			"uuid": uuid5("ztacore-fips-evidence:" + src.GitSha + ":" + src.Profile),
			"metadata": map[string]any{
				"title":         "ZTA Core FIPS Evidence",
				"last-modified": now,
				"version":       src.ChartVersion,
				"oscal-version": "1.1.3",
				"props":         metaProps,
			},
			"components": oscalComps,
		},
	}

	outBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(outBytes, '\n'), nil
}

func generateFipsOscal(inputPath, outputPath string) error {
	outBytes, err := fipsOscalBytes(inputPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outputPath, outBytes, 0o644); err != nil {
		return err
	}
	fmt.Println(outputPath)
	return nil
}

func newFipsSubCmd() *cobra.Command {
	sub := &cobra.Command{
		Use:   "fips",
		Short: "FIPS evidence commands",
	}
	gen := &cobra.Command{
		Use:   "generate",
		Short: "Generate OSCAL fragment from fips-evidence.json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			input, _ := cmd.Flags().GetString("input")
			output, _ := cmd.Flags().GetString("output")
			if input == "" || output == "" {
				return fmt.Errorf("--input and --output are required")
			}
			return generateFipsOscal(input, output)
		},
	}
	gen.Flags().StringP("input", "i", "", "Path to fips-evidence.json")
	gen.Flags().StringP("output", "o", "", "Output OSCAL fragment path")
	sub.AddCommand(gen)
	return sub
}

func init() {
	evidenceCmd.AddCommand(newFipsSubCmd())
}
