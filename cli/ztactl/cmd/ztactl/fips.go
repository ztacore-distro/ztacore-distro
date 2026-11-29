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
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var fipsKubectlOutput = func(args ...string) (string, error) {
	cmd := exec.Command("kubectl", args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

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

type fipsOscalReport struct {
	Source     string   `json:"source"`
	Valid      bool     `json:"valid"`
	Components int      `json:"components"`
	Issues     []string `json:"issues,omitempty"`
}

type fipsCheckResult struct {
	OK      bool              `json:"ok"`
	Strict  bool              `json:"strict"`
	Reports []fipsCheckReport `json:"reports,omitempty"`
	OSCAL   []fipsOscalReport `json:"oscal,omitempty"`
	Issues  []string          `json:"issues,omitempty"`
}

func newFipsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fips",
		Short: "FIPS 140-3 evidence and runtime checks",
		Long:  "Read-only FIPS 140-3 evidence and runtime observation checks. Does not constitute FIPS 140-3 certification of the complete system.",
	}
	cmd.AddCommand(newFipsCheckCmd())
	cmd.AddCommand(newFipsModuleCmd())
	return cmd
}

func newFipsCheckCmd() *cobra.Command {
	var evidencePath string
	var runtimeReportPath string
	var oscalPath string
	var namespace string
	var expectedVersion string
	var jsonOut bool
	var strict bool

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check FIPS evidence/report status (read-only)",
		Long:  "Validate FIPS evidence, runtime smoke, OSCAL fragment, or cluster pod markers. Fails on fail statuses; --strict also fails on unknown.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			if evidencePath == "" && runtimeReportPath == "" && oscalPath == "" && namespace == "" {
				return fmt.Errorf("provide --evidence, --runtime-report, --oscal, and/or --namespace")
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
			if oscalPath != "" {
				rep, err := loadFipsOscal(oscalPath)
				if err != nil {
					return err
				}
				result.OSCAL = append(result.OSCAL, rep)
			}
			if namespace != "" {
				rep := checkFipsCluster(namespace, expectedVersion)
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
			for _, rep := range result.OSCAL {
				if !rep.Valid {
					result.OK = false
					for _, issue := range rep.Issues {
						result.Issues = append(result.Issues, fmt.Sprintf("%s: %s", rep.Source, issue))
					}
				}
			}

			if jsonOut {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
			}

			for _, rep := range result.Reports {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s: pass=%d fail=%d unknown=%d not_observed=%d not_applicable=%d\n",
					rep.Source, rep.Summary.Pass, rep.Summary.Fail, rep.Summary.Unknown, rep.Summary.NotObserved, rep.Summary.NotApplicable)
			}
			for _, rep := range result.OSCAL {
				state := "valid"
				if !rep.Valid {
					state = "invalid"
				}
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s: oscal %s components=%d\n", rep.Source, state, rep.Components)
			}
			if result.OK {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "FIPS check: OK")
				return nil
			}
			for _, issue := range result.Issues {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "issue: %s\n", issue)
			}
			return fmt.Errorf("FIPS check failed")
		},
	}

	cmd.Flags().StringVar(&evidencePath, "evidence", "", "Path to fips-evidence.json")
	cmd.Flags().StringVar(&runtimeReportPath, "runtime-report", "", "Path to fips-runtime-smoke.json")
	cmd.Flags().StringVar(&oscalPath, "oscal", "", "Path to fips-evidence.oscal.json")
	cmd.Flags().StringVar(&namespace, "namespace", "", "Kubernetes namespace to inspect for owned operator FIPS markers (read-only)")
	cmd.Flags().StringVar(&expectedVersion, "expected-version", "v1.26.0", "Expected FIPS module version for cluster checks")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	cmd.Flags().BoolVar(&strict, "strict", false, "Fail on unknown statuses as well as fail")
	return cmd
}

func checkFipsCluster(namespace, expectedVersion string) fipsCheckReport {
	components := []string{"classification-labeler", "policy-evidence-collector", "spire-trust-bundle-sync"}
	rep := fipsCheckReport{Source: "cluster:" + namespace}
	podsOut, err := fipsKubectlOutput("get", "pods", "-n", namespace, "-o", "name")
	if err != nil {
		rep.Summary.NotObserved = len(components)
		rep.Issues = append(rep.Issues, fmt.Sprintf("kubectl get pods failed: %v", err))
		return rep
	}
	podNames := []string{}
	for _, line := range strings.Split(podsOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name := strings.TrimPrefix(line, "pod/")
		podNames = append(podNames, name)
	}
	for _, comp := range components {
		pod := ""
		for _, n := range podNames {
			if strings.HasPrefix(n, comp+"-") {
				pod = n
				break
			}
		}
		if pod == "" {
			rep.Summary.Fail++
			rep.Issues = append(rep.Issues, comp+": pod not found")
			continue
		}
		logs, err := fipsKubectlOutput("logs", "-n", namespace, pod, "--tail=200")
		if err != nil {
			rep.Summary.NotObserved++
			rep.Issues = append(rep.Issues, comp+": log read failed")
			continue
		}
		hasMarker := strings.Contains(logs, "FIPS runtime status") && strings.Contains(logs, "fips.enabled")
		hasVersion := expectedVersion == "" || strings.Contains(logs, expectedVersion)
		switch {
		case hasMarker && hasVersion:
			rep.Summary.Pass++
		case hasMarker:
			rep.Summary.Fail++
			rep.Issues = append(rep.Issues, comp+": fips marker present but expected version missing")
		default:
			rep.Summary.Fail++
			rep.Issues = append(rep.Issues, comp+": fips marker missing")
		}
	}
	return rep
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

func loadFipsOscal(path string) (fipsOscalReport, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return fipsOscalReport{}, fmt.Errorf("read %s: %w", path, err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return fipsOscalReport{}, fmt.Errorf("parse %s: %w", path, err)
	}
	rep := fipsOscalReport{Source: path, Valid: true}
	cd, ok := raw["component-definition"].(map[string]any)
	if !ok {
		rep.Valid = false
		rep.Issues = append(rep.Issues, "missing component-definition")
		return rep, nil
	}
	meta, _ := cd["metadata"].(map[string]any)
	props, _ := meta["props"].([]any)
	hasDisclaimer := false
	for _, p := range props {
		pm, ok := p.(map[string]any)
		if !ok {
			continue
		}
		if pm["name"] == "fips-evidence-disclaimer" && fmt.Sprint(pm["value"]) != "" {
			hasDisclaimer = true
		}
	}
	if !hasDisclaimer {
		rep.Valid = false
		rep.Issues = append(rep.Issues, "missing fips-evidence-disclaimer prop")
	}
	comps, _ := cd["components"].([]any)
	rep.Components = len(comps)
	if len(comps) == 0 {
		rep.Valid = false
		rep.Issues = append(rep.Issues, "no components")
	}
	return rep, nil
}
