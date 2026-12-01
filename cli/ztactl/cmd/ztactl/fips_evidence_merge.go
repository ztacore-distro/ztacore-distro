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
	"regexp"
)

const mergedOscalVersion = "1.1.3"

var validFipsStatuses = map[string]bool{
	"pass":           true,
	"fail":           true,
	"unknown":        true,
	"not_observed":   true,
	"not_applicable": true,
}

var crdSafeCheckID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func validateFipsEvidenceStatuses(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	var evidence struct {
		Components []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"components"`
		Checks []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"checks"`
	}
	if err2 := json.Unmarshal(raw, &evidence); err2 != nil {
		return fmt.Errorf("parse %s: %w", path, err2)
	}
	for _, c := range evidence.Components {
		if c.Status != "" && !validFipsStatuses[c.Status] {
			return fmt.Errorf("component %q has invalid status %q", c.Name, c.Status)
		}
	}
	for _, c := range evidence.Checks {
		if c.Status != "" && !validFipsStatuses[c.Status] {
			return fmt.Errorf("check %q has invalid status %q", c.ID, c.Status)
		}
		if c.ID == "" || len(c.ID) > 128 || !crdSafeCheckID.MatchString(c.ID) {
			return fmt.Errorf("check ID %q is not CRD-safe; expected [A-Za-z0-9][A-Za-z0-9._-]* with length <= 128", c.ID)
		}
	}
	return nil
}

// mergeFipsEvidenceIntoOscal appends the FIPS OSCAL fragment to an existing
// policy component-definition. Nothing is rewritten or upgraded.
func mergeFipsEvidenceIntoOscal(baseJSON []byte, fipsPath string) ([]byte, error) {
	if err := validateFipsEvidenceStatuses(fipsPath); err != nil {
		return nil, err
	}
	fragmentBytes, err := fipsOscalBytes(fipsPath)
	if err != nil {
		return nil, err
	}

	var base, fragment map[string]any
	if err2 := json.Unmarshal(baseJSON, &base); err2 != nil {
		return nil, fmt.Errorf("parse policy evidence: %w", err2)
	}
	if err2 := json.Unmarshal(fragmentBytes, &fragment); err2 != nil {
		return nil, fmt.Errorf("parse FIPS fragment: %w", err2)
	}
	baseCD, ok := base["component-definition"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("policy evidence has no component-definition object")
	}
	fragmentCD, ok := fragment["component-definition"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("FIPS fragment has no component-definition object")
	}
	baseMeta, ok := baseCD["metadata"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("policy evidence has no metadata object")
	}
	fragmentMeta, ok := fragmentCD["metadata"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("FIPS fragment has no metadata object")
	}
	baseComponents, ok := baseCD["components"].([]any)
	if !ok {
		return nil, fmt.Errorf("policy evidence has no components array")
	}
	fragmentComponents, ok := fragmentCD["components"].([]any)
	if !ok {
		return nil, fmt.Errorf("FIPS fragment has no components array")
	}
	fragmentProps, ok := fragmentMeta["props"].([]any)
	if !ok {
		return nil, fmt.Errorf("FIPS fragment has no metadata props array")
	}
	baseProps, _ := baseMeta["props"].([]any)

	baseCD["components"] = append(baseComponents, fragmentComponents...)
	baseMeta["props"] = append(baseProps, fragmentProps...)
	baseMeta["oscal-version"] = mergedOscalVersion

	out, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
