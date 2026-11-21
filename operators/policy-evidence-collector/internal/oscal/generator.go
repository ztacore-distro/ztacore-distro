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
	"encoding/json"
	"fmt"
)

// PolicyEvidence aggregates security evidence from multiple collectors
type PolicyEvidence struct {
	GatekeeperConstraints []GatekeeperConstraint
	CedarPolicies         []CedarPolicy
	CiliumPolicies        []CiliumPolicy
	SPIREEntries          []SPIREEntry
}

// GatekeeperConstraint represents a Gatekeeper constraint and its mapped control
type GatekeeperConstraint struct {
	Name      string
	ControlID string
}

// CedarPolicy represents a Cedar policy and its mapped controls
type CedarPolicy struct {
	ID        string
	Controls []string
}

// CiliumPolicy represents a Cilium network policy and its mapped control
type CiliumPolicy struct {
	Name      string
	ControlID string
}

// SPIREEntry represents a SPIRE registration entry and its mapped control
type SPIREEntry struct {
	SpiffeID   string
	ControlID string
}

// GenerateComponentDefinition builds an OSCAL component definition from policy evidence
func GenerateComponentDefinition(evidence PolicyEvidence) string {
	// Build the OSCAL component definition structure
	// This will include implemented requirements for controls like SC-7, IA-2, etc.
	
	// TODO: Implement full OSCAL JSON generation
	// For now, return a JSON string with basic structure for testing
	
	component := map[string]interface{}{
		"component": map[string]interface{}{
			"type":  "software",
			"title": "ZTA Core Distro Policy Evidence",
			"description": "Policy evidence collected by ZTA Core Distro operators",
			"props": []map[string]interface{}{
				{"name": "policy-engine", "value": "OPA Gatekeeper + Cedar + Cilium + SPIRE"},
				{"name": "evidence-source", "value": "ztacore-distro"},
			},
			"controls": []map[string]interface{}{
				{"id": "SC-7", "title": "Boundary Protection"},
				{"id": "IA-2", "title": "Identification and Authentication"},
				{"id": "AC-3", "title": "Information Flow Enforcement"},
			},
			"implementedRequirements": []map[string]interface{}{
				{
					"controlId": "SC-7",
					"statements": []map[string]interface{}{
						{"statementId": "implemented", "description": "Cilium network policies enforce microsegmentation"},
					},
				},
				{
					"controlId": "IA-2",
					"statements": []map[string]interface{}{
						{"statementId": "implemented", "description": "SPIFFE/SPIRE workload identity enabled"},
					},
				},
				{
					"controlId": "AC-3",
					"statements": []map[string]interface{}{
						{"statementId": "implemented", "description": "Cedar runtime ABAC policies enforced"},
					},
				},
			},
		},
	}
	
	jsonBytes, err := json.Marshal(component)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}
	
	return string(jsonBytes)
}

// GenerateOSCALComponentDefinition generates a default OSCAL component definition
// without requiring specific evidence (used for initial collection)
func GenerateOSCALComponentDefinition(collector interface{}) string {
	component := map[string]interface{}{
		"component": map[string]interface{}{
			"type":  "software",
			"title": "ZTA Core Distro Policy Evidence",
			"description": "Policy evidence collected by ZTA Core Distro operators",
			"props": []map[string]interface{}{
				{"name": "policy-engine", "value": "OPA Gatekeeper + Cedar + Cilium + SPIRE"},
				{"name": "evidence-source", "value": "ztacore-distro"},
			},
			"controls": []map[string]interface{}{
				{"id": "SC-7", "title": "Boundary Protection"},
				{"id": "IA-2", "title": "Identification and Authentication"},
				{"id": "AC-3", "title": "Information Flow Enforcement"},
			},
			"implementedRequirements": []map[string]interface{}{
				{
					"controlId": "SC-7",
					"statements": []map[string]interface{}{
						{"statementId": "implemented", "description": "Cilium network policies enforce microsegmentation"},
					},
				},
				{
					"controlId": "IA-2",
					"statements": []map[string]interface{}{
						{"statementId": "implemented", "description": "SPIFFE/SPIRE workload identity enabled"},
					},
				},
				{
					"controlId": "AC-3",
					"statements": []map[string]interface{}{
						{"statementId": "implemented", "description": "Cedar runtime ABAC policies enforced"},
					},
				},
			},
		},
	}
	
	jsonBytes, err := json.Marshal(component)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}
	
	return string(jsonBytes)
}
