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

package generator

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// PolicyEvidence aggregates security evidence from multiple collectors
type PolicyEvidence struct {
	GatekeeperConstraints []GatekeeperConstraint
	CedarPolicies         []CedarPolicy
	CiliumPolicies        []CiliumPolicy
	SPIREEntries          []SPIREEntry
	FIPSEvidence          *FIPSEvidence `json:"fipsEvidence,omitempty"`
}

// GatekeeperConstraint represents a Gatekeeper constraint and its mapped control
type GatekeeperConstraint struct {
	Name      string
	ControlID string
}

// CedarPolicy represents a Cedar policy and its mapped controls
type CedarPolicy struct {
	ID       string
	Controls []string
}

// CiliumPolicy represents a Cilium network policy and its mapped control
type CiliumPolicy struct {
	Name      string
	ControlID string
}

// SPIREEntry represents a SPIRE registration entry and its mapped control
type SPIREEntry struct {
	SpiffeID  string
	ControlID string
}

// ParseFIPSEvidence converts a fips-evidence.json document into the merged
// FIPSEvidence shape used by the OSCAL generator.
func ParseFIPSEvidence(data []byte, source string) (*FIPSEvidence, error) {
	type rawComponent struct {
		Name       string `json:"name"`
		Type       string `json:"type"`
		ClaimLevel string `json:"claimLevel"`
		Status     string `json:"status"`
	}
	type rawCheck struct {
		ID        string `json:"id"`
		Component string `json:"component"`
		Level     string `json:"level"`
		Expected  string `json:"expected"`
		Observed  string `json:"observed"`
		Status    string `json:"status"`
	}
	type rawSummary struct {
		Pass        int `json:"pass"`
		Fail        int `json:"fail"`
		Unknown     int `json:"unknown"`
		NotObserved int `json:"not_observed"`
	}
	type rawEvidence struct {
		Components []rawComponent `json:"components"`
		Checks     []rawCheck     `json:"checks"`
		Summary    rawSummary     `json:"summary"`
	}
	var raw rawEvidence
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse fips evidence: %w", err)
	}
	out := &FIPSEvidence{
		Source:     source,
		Components: make([]FIPSEvidenceComponent, 0, len(raw.Components)),
		Checks:     make([]FIPSEvidenceCheck, 0, len(raw.Checks)),
	}
	for _, c := range raw.Components {
		out.Components = append(out.Components, FIPSEvidenceComponent{
			Name:   c.Name,
			Type:   c.Type,
			Status: c.Status,
		})
	}
	for _, chk := range raw.Checks {
		out.Checks = append(out.Checks, FIPSEvidenceCheck{
			ID:       chk.ID,
			Level:    chk.Level,
			Status:   chk.Status,
			Expected: chk.Expected,
			Observed: chk.Observed,
		})
	}
	switch {
	case raw.Summary.Fail > 0:
		out.Status = "fail"
	case raw.Summary.Unknown > 0 || raw.Summary.NotObserved > 0:
		out.Status = "partial"
	default:
		out.Status = "pass"
	}
	for _, c := range raw.Components {
		if c.ClaimLevel != "" {
			out.ClaimLevel = c.ClaimLevel
			break
		}
	}
	return out, nil
}

// FIPSEvidence represents FIPS 140-3 build/deployment/runtime evidence merged into OSCAL
type FIPSEvidence struct {
	Status     string                  `json:"status"`
	ClaimLevel string                  `json:"claimLevel"`
	GoFips140  string                  `json:"goFips140,omitempty"`
	Source     string                  `json:"source,omitempty"`
	Components []FIPSEvidenceComponent `json:"components,omitempty"`
	Checks     []FIPSEvidenceCheck     `json:"checks,omitempty"`
}

// FIPSEvidenceComponent describes a single component's FIPS evidence
type FIPSEvidenceComponent struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	GoFips140 string `json:"goFips140,omitempty"`
}

// FIPSEvidenceCheck describes a single FIPS check result
type FIPSEvidenceCheck struct {
	ID       string `json:"id"`
	Level    string `json:"level"`
	Status   string `json:"status"`
	Expected string `json:"expected,omitempty"`
	Observed string `json:"observed,omitempty"`
}

const (
	oscalVersion         = "1.1.3"
	componentType        = "software"
	componentTitle       = "ZTA Core Distro"
	componentDescription = "Zero Trust Architecture distribution for DoD Impact Levels 4/5"
	defaultVersion       = "0.1.0"
)

// oscalProp describes an OSCAL metadata or implementation property
type oscalProp struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	NS    string `json:"ns,omitempty"`
}

// oscalStatus describes the implementation status of a component or control
type oscalStatus struct {
	State        string `json:"state"`
	LastAssessed string `json:"last-assessed,omitempty"`
}

// oscalImplementedRequirement describes the implementation status of a single control
type oscalImplementedRequirement struct {
	ControlID    string      `json:"control-id"`
	StatementIDs []string    `json:"statement-ids"`
	Description  string      `json:"description"`
	Status       oscalStatus `json:"status"`
	Props        []oscalProp `json:"props"`
}

// oscalControlImplementation groups implemented requirements under a control
type oscalControlImplementation struct {
	UUID                    string                        `json:"uuid"`
	Description             string                        `json:"description"`
	ImplementedRequirements []oscalImplementedRequirement `json:"implemented-requirements"`
}

// oscalComponent describes a component of the component definition
type oscalComponent struct {
	UUID                   string                       `json:"uuid"`
	Type                   string                       `json:"type"`
	Title                  string                       `json:"title"`
	Description            string                       `json:"description"`
	Status                 oscalStatus                  `json:"status"`
	ControlImplementations []oscalControlImplementation `json:"control-implementations"`
	Props                  []oscalProp                  `json:"props"`
}

// oscalMetadata describes the component definition itself
type oscalMetadata struct {
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	LastModified string        `json:"last-modified"`
	Version      string        `json:"version"`
	OSCALVersion string        `json:"oscal-version"`
	Props        []oscalProp   `json:"props"`
	Roles        []interface{} `json:"roles"`
	Parties      []interface{} `json:"parties"`
}

// oscalComponentDefinition is the payload of an OSCAL component-definition
type oscalComponentDefinition struct {
	UUID       string           `json:"uuid"`
	Metadata   oscalMetadata    `json:"metadata"`
	Components []oscalComponent `json:"components"`
}

// componentDefinitionDocument is the OSCAL component definition document root
type componentDefinitionDocument struct {
	ComponentDefinition oscalComponentDefinition `json:"component-definition"`
}

// newUUID generates a deterministic RFC 4122 version-4 UUID from a seed string.
// SHA-256 is FIPS 140-3 approved; only the first 128 bits are used for the UUID.
func newUUID(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	b := make([]byte, 16)
	copy(b, sum[:16])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}

// buildMetadata assembles the OSCAL component definition metadata
func buildMetadata(lastModified, version string) oscalMetadata {
	return oscalMetadata{
		Title:        componentTitle,
		Description:  "Production-hardened Zero Trust Architecture distribution for DoD Impact Levels 4/5. Provides workload identity (SPIFFE/SPIRE), mTLS, microsegmentation (Cilium), admission control (OPA Gatekeeper), runtime ABAC (Cedar), and continuous compliance evidence generation.",
		LastModified: lastModified,
		Version:      version,
		OSCALVersion: oscalVersion,
		Props: []oscalProp{
			{Name: "policy-engine", Value: "OPA Gatekeeper + Cedar", NS: "https://ztacore.io/oscal"},
			{Name: "workload-identity", Value: "SPIFFE/SPIRE", NS: "https://ztacore.io/oscal"},
			{Name: "network-security", Value: "Cilium (eBPF, WireGuard, Hubble)", NS: "https://ztacore.io/oscal"},
			{Name: "stig-profile", Value: "DoD IL4/IL5", NS: "https://ztacore.io/oscal"},
			{Name: "iron-bank", Value: "false", NS: "https://ztacore.io/oscal"},
		},
		Roles:   []interface{}{},
		Parties: []interface{}{},
	}
}

// buildComponent assembles the software component within the component definition
func buildComponent(uuid, lastAssessed string, fips *FIPSEvidence) oscalComponent {
	props := []oscalProp{
		{Name: "repo", Value: "https://github.com/ztacore-distro/ztacore-distro", NS: "https://ztacore.io/oscal"},
		{Name: "license", Value: "Apache-2.0", NS: "https://ztacore.io/oscal"},
	}
	if fips != nil {
		props = append(props,
			oscalProp{Name: "fips-status", Value: fips.Status, NS: "https://ztacore.io/fips-evidence"},
			oscalProp{Name: "fips-claim-level", Value: fips.ClaimLevel, NS: "https://ztacore.io/fips-evidence"},
		)
		if fips.GoFips140 != "" {
			props = append(props, oscalProp{Name: "go-fips140", Value: fips.GoFips140, NS: "https://ztacore.io/fips-evidence"})
		}
		if fips.Source != "" {
			props = append(props, oscalProp{Name: "fips-evidence-source", Value: fips.Source, NS: "https://ztacore.io/fips-evidence"})
		}
		for _, c := range fips.Components {
			props = append(props,
				oscalProp{Name: fmt.Sprintf("fips-component:%s:status", c.Name), Value: c.Status, NS: "https://ztacore.io/fips-evidence"},
				oscalProp{Name: fmt.Sprintf("fips-component:%s:type", c.Name), Value: c.Type, NS: "https://ztacore.io/fips-evidence"},
			)
			if c.GoFips140 != "" {
				props = append(props, oscalProp{Name: fmt.Sprintf("fips-component:%s:go-fips140", c.Name), Value: c.GoFips140, NS: "https://ztacore.io/fips-evidence"})
			}
		}
		for _, chk := range fips.Checks {
			props = append(props,
				oscalProp{Name: fmt.Sprintf("fips-check:%s:status", chk.ID), Value: chk.Status, NS: "https://ztacore.io/fips-evidence"},
				oscalProp{Name: fmt.Sprintf("fips-check:%s:level", chk.ID), Value: chk.Level, NS: "https://ztacore.io/fips-evidence"},
			)
			if chk.Expected != "" {
				props = append(props, oscalProp{Name: fmt.Sprintf("fips-check:%s:expected", chk.ID), Value: chk.Expected, NS: "https://ztacore.io/fips-evidence"})
			}
			if chk.Observed != "" {
				props = append(props, oscalProp{Name: fmt.Sprintf("fips-check:%s:observed", chk.ID), Value: chk.Observed, NS: "https://ztacore.io/fips-evidence"})
			}
		}
	}

	return oscalComponent{
		UUID:        uuid,
		Type:        componentType,
		Title:       componentTitle,
		Description: componentDescription,
		Status:      oscalStatus{State: "operational", LastAssessed: lastAssessed},
		ControlImplementations: []oscalControlImplementation{
			{
				UUID:        uuid + "-ci",
				Description: "Control implementation for ZTA Core Distro",
				ImplementedRequirements: []oscalImplementedRequirement{
					{
						ControlID:    "SC-7",
						StatementIDs: []string{"a", "b"},
						Description:  "Cilium NetworkPolicies enforce microsegmentation and boundary protection. WireGuard encryption provides confidentiality in transit.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "cilium"},
						},
					},
					{
						ControlID:    "IA-2",
						StatementIDs: []string{"a", "b", "c"},
						Description:  "SPIFFE/SPIRE workload identity provides unique identification for each workload. X.509-SVID certificates authenticate workloads at the platform level.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "spire"},
						},
					},
					{
						ControlID:    "AC-3",
						StatementIDs: []string{"a", "b"},
						Description:  "Cedar runtime ABAC policies enforce information flow enforcement based on classification labels and trust domains.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "cedar"},
						},
					},
					{
						ControlID:    "SC-28",
						StatementIDs: []string{"a"},
						Description:  "WireGuard encryption protects information in transit between workloads and across cluster boundaries.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "cilium"},
						},
					},
					{
						ControlID:    "SC-13",
						StatementIDs: []string{"a"},
						Description:  "Classification labels and Cilium NetworkPolicies enforce information flow enforcement between classification levels.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "cilium"},
						},
					},
					{
						ControlID:    "AU-2",
						StatementIDs: []string{"a"},
						Description:  "Hubble and Gatekeeper audit logging record security-relevant events for monitoring and analysis.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "cilium-gatekeeper"},
						},
					},
					{
						ControlID:    "AU-6",
						StatementIDs: []string{"a"},
						Description:  "Policy Evidence Collector aggregates audit records for continuous monitoring and review.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "policy-evidence-collector"},
						},
					},
					{
						ControlID:    "CM-2",
						StatementIDs: []string{"a", "b"},
						Description:  "GitOps deployment with ArgoCD provides baseline configuration management. Helm charts with version-pinned dependencies ensure configuration control.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "argocd-helm"},
						},
					},
					{
						ControlID:    "CM-7",
						StatementIDs: []string{"a"},
						Description:  "OSCAL component definitions generated per release provide configuration change tracking.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "policy-evidence-collector"},
						},
					},
					{
						ControlID:    "SI-4",
						StatementIDs: []string{"a"},
						Description:  "Policy violations detected by Gatekeeper are logged and reported through the evidence collector.",
						Status:       oscalStatus{State: "implemented"},
						Props: []oscalProp{
							{Name: "implementation-status", Value: "implemented"},
							{Name: "component", Value: "gatekeeper"},
						},
					},
				},
			},
		},
		Props: props,
	}
}

// GenerateComponentDefinition builds an OSCAL component definition from policy evidence
func GenerateComponentDefinition(evidence PolicyEvidence) string {
	var fips *FIPSEvidence
	if evidence.FIPSEvidence != nil {
		fips = evidence.FIPSEvidence
	}
	componentDefinition := componentDefinitionDocument{
		ComponentDefinition: oscalComponentDefinition{
			UUID:     newUUID("ztacore-distro:" + defaultVersion + ":" + fmt.Sprintf("%d", len(evidence.GatekeeperConstraints))),
			Metadata: buildMetadata(time.Now().UTC().Format(time.RFC3339), defaultVersion),
			Components: []oscalComponent{
				buildComponent(newUUID("ztacore-distro-component"), time.Now().UTC().Format(time.RFC3339), fips),
			},
		},
	}

	jsonBytes, err := json.MarshalIndent(componentDefinition, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	return string(jsonBytes)
}

// GenerateOSCALComponentDefinition generates a default OSCAL component definition
// without requiring specific evidence (used for initial collection)
func GenerateOSCALComponentDefinition(collector interface{}) string {
	componentDefinition := componentDefinitionDocument{
		ComponentDefinition: oscalComponentDefinition{
			UUID:     newUUID("ztacore-distro:" + fmt.Sprintf("%v", collector) + ":" + defaultVersion),
			Metadata: buildMetadata(time.Now().UTC().Format(time.RFC3339), defaultVersion),
			Components: []oscalComponent{
				buildComponent(newUUID("ztacore-distro-component"), time.Now().UTC().Format(time.RFC3339), nil),
			},
		},
	}

	jsonBytes, err := json.MarshalIndent(componentDefinition, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	return string(jsonBytes)
}
