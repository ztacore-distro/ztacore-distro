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

	"github.com/spf13/cobra"
)

type fipsCheckStatusCount struct {
	Pass          int `json:"pass"`
	Fail          int `json:"fail"`
	Unknown       int `json:"unknown"`
	NotObserved   int `json:"not_observed"`
	NotApplicable int `json:"not_applicable"`
}

type fipsCheckReport struct {
	Source  string               `json:"source"`
	Profile string               `json:"profile,omitempty"`
	Summary fipsCheckStatusCount `json:"summary"`
	Issues  []string             `json:"issues,omitempty"`
}

type fipsCheckResult struct {
	OK      bool              `json:"ok"`
	Strict  bool              `json:"strict"`
	Reports []fipsCheckReport `json:"reports"`
	Issues  []string          `json:"issues,omitempty"`
}

func newFipsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fips",
		Short: "FIPS 140-3 evidence and runtime checks",
		Long:  "Read-only FIPS 140-3 evidence and runtime observation checks. Does not constitute FIPS 140-3 certification of the complete system.",
	}
	cmd.AddCommand(newFipsCheckCmd())
	return cmd
}

func newFipsCheckCmd() *cobra.Command {
	var evidencePath string
	var runtimeReportPath string
	var jsonOut bool
	var strict bool

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check FIPS evidence/report status (read-only)",
		Long:  "Validate FIPS evidence or runtime smoke report statuses. Fails on fail statuses; --strict also fails on unknown.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			if evidencePath == "" && runtimeReportPath == "" {
				return fmt.Errorf("provide --evidence and/or --runtime-report")
			}

			result := fipsCheckResult{OK: true, Strict: strict}
			if evidencePath != "" {
				rep, err := loadFipsReport(evidencePath)
				if err != nil {
					return err
				}
				result.Reports = append(result.Reports, rep)
			}
			if runtimeReportPath != "" {
				rep, err := loadFipsReport(runtimeReportPath)
				if err != nil {
					return err
				}
				result.Reports = append(result.Reports, rep)
			}

			for _, rep := range result.Reports {
				if rep.Summary.Fail > 0 {
					result.OK = false
					result.Issues = append(result.Issues, fmt.Sprintf("%s: %d fail", rep.Source, rep.Summary.Fail))
				}
				if strict && rep.Summary.Unknown > 0 {
					result.OK = false
					result.Issues = append(result.Issues, fmt.Sprintf("%s: %d unknown (strict)", rep.Source, rep.Summary.Unknown))
				}
			}

			if jsonOut {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
			}

			for _, rep := range result.Reports {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: pass=%d fail=%d unknown=%d not_observed=%d not_applicable=%d\n",
					rep.Source, rep.Summary.Pass, rep.Summary.Fail, rep.Summary.Unknown, rep.Summary.NotObserved, rep.Summary.NotApplicable)
			}
			if result.OK {
				fmt.Fprintln(cmd.OutOrStdout(), "FIPS check: OK")
				return nil
			}
			for _, issue := range result.Issues {
				fmt.Fprintf(cmd.OutOrStdout(), "issue: %s\n", issue)
			}
			return fmt.Errorf("FIPS check failed")
		},
	}

	cmd.Flags().StringVar(&evidencePath, "evidence", "", "Path to fips-evidence.json")
	cmd.Flags().StringVar(&runtimeReportPath, "runtime-report", "", "Path to fips-runtime-smoke.json")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	cmd.Flags().BoolVar(&strict, "strict", false, "Fail on unknown statuses as well as fail")
	return cmd
}

func loadFipsReport(path string) (fipsCheckReport, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return fipsCheckReport{}, fmt.Errorf("read %s: %w", path, err)
	}
	var raw struct {
		Profile string `json:"profile"`
		Summary struct {
			Pass          int `json:"pass"`
			Fail          int `json:"fail"`
			Unknown       int `json:"unknown"`
			NotObserved   int `json:"not_observed"`
			NotApplicable int `json:"not_applicable"`
		} `json:"summary"`
		Components []struct {
			Status string `json:"status"`
		} `json:"components"`
		Checks []struct {
			Status string `json:"status"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return fipsCheckReport{}, fmt.Errorf("parse %s: %w", path, err)
	}

	rep := fipsCheckReport{
		Source:  path,
		Profile: raw.Profile,
		Summary: fipsCheckStatusCount{
			Pass:          raw.Summary.Pass,
			Fail:          raw.Summary.Fail,
			Unknown:       raw.Summary.Unknown,
			NotObserved:   raw.Summary.NotObserved,
			NotApplicable: raw.Summary.NotApplicable,
		},
	}
	// If summary is empty but checks/components exist, compute from checks.
	if rep.Summary == (fipsCheckStatusCount{}) && (len(raw.Checks) > 0 || len(raw.Components) > 0) {
		counts := map[string]*int{
			"pass":           &rep.Summary.Pass,
			"fail":           &rep.Summary.Fail,
			"unknown":        &rep.Summary.Unknown,
			"not_observed":   &rep.Summary.NotObserved,
			"not_applicable": &rep.Summary.NotApplicable,
		}
		for _, c := range raw.Checks {
			if p, ok := counts[c.Status]; ok {
				*p++
			}
		}
		if len(raw.Checks) == 0 {
			for _, c := range raw.Components {
				if p, ok := counts[c.Status]; ok {
					*p++
				}
			}
		}
	}
	return rep, nil
}
