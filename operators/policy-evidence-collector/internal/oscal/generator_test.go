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
	"strings"
	"testing"
)

func TestNewUUID(t *testing.T) {
	first := newUUID("policy-evidence")
	if again := newUUID("policy-evidence"); first != again {
		t.Errorf("expected deterministic UUID for identical seeds, got %q and %q", first, again)
	}
	if other := newUUID("other-seed"); first == other {
		t.Errorf("expected different UUIDs for different seeds, both were %q", first)
	}
	if len(first) != 36 {
		t.Fatalf("expected RFC 4122 UUID length 36, got %d (%q)", len(first), first)
	}
	parts := strings.Split(first, "-")
	if len(parts) != 5 || len(parts[0]) != 8 || len(parts[1]) != 4 || len(parts[2]) != 4 || len(parts[3]) != 4 || len(parts[4]) != 12 {
		t.Fatalf("expected 8-4-4-4-12 UUID shape, got %q", first)
	}
	if parts[2][0] != '4' {
		t.Errorf("expected version-4 UUID, got version nibble %q in %q", parts[2][0], first)
	}
	if !strings.ContainsRune("89ab", rune(parts[3][0])) {
		t.Errorf("expected RFC 4122 variant bits in %q, got %q", first, parts[3][0])
	}
}

func TestOSCALGenerator_Generate(t *testing.T) {
	evidence := PolicyEvidence{
		GatekeeperConstraints: []GatekeeperConstraint{{Name: "no-privileged", ControlID: "SC-7"}},
		CedarPolicies:         []CedarPolicy{{ID: "workload-read", Controls: []string{"IA-2", "AC-3"}}},
		CiliumPolicies:        []CiliumPolicy{{Name: "microsegment", ControlID: "SC-7"}},
		SPIREEntries:          []SPIREEntry{{SpiffeID: "spiffe://example.mil/ns/default/sa/app", ControlID: "IA-2"}},
	}

	oscal := GenerateComponentDefinition(evidence)
	if oscal == "" {
		t.Fatal("expected OSCAL component definition to be generated")
	}

	var doc map[string]interface{}
	if err := json.Unmarshal([]byte(oscal), &doc); err != nil {
		t.Fatalf("generated OSCAL component definition is not valid JSON: %v", err)
	}

	root, ok := doc["component-definition"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected top-level OSCAL key 'component-definition', got %v", doc)
	}
	if root["uuid"] == nil {
		t.Error("expected component-definition uuid to be set")
	}

	metadata, ok := root["metadata"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected component-definition metadata, got %v", root["metadata"])
	}
	if metadata["oscal-version"] != "1.1.2" {
		t.Errorf("expected metadata 'oscal-version' of 1.1.2, got %v", metadata["oscal-version"])
	}

	components, ok := root["components"].([]interface{})
	if !ok || len(components) == 0 {
		t.Fatalf("expected non-empty components array in component-definition, got %v", root["components"])
	}
	component, ok := components[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected first component to be an object, got %v", components[0])
	}
	if component["type"] != "software" {
		t.Errorf("expected component type 'software', got %v", component["type"])
	}

	controlImplementations, ok := component["control-implementations"].([]interface{})
	if !ok || len(controlImplementations) == 0 {
		t.Fatalf("expected non-empty control-implementations array, got %v", component["control-implementations"])
	}
	impl, ok := controlImplementations[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected first control implementation to be an object, got %v", controlImplementations[0])
	}

	requirements, ok := impl["implemented-requirements"].([]interface{})
	if !ok || len(requirements) == 0 {
		t.Fatalf("expected non-empty implemented-requirements array, got %v", impl["implemented-requirements"])
	}
	first, ok := requirements[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected first implemented requirement to be an object, got %v", requirements[0])
	}
	if first["control-id"] != "SC-7" {
		t.Errorf("expected implemented requirement control-id 'SC-7', got %v", first["control-id"])
	}
	status, ok := first["status"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected implemented requirement status object, got %v", first["status"])
	}
	if status["state"] != "implemented" {
		t.Errorf("expected implemented requirement status.state 'implemented', got %v", status["state"])
	}
}

func TestOSCALGenerator_GenerateOSCALComponentDefinition(t *testing.T) {
	oscal := GenerateOSCALComponentDefinition(nil)
	if oscal == "" {
		t.Fatal("expected OSCAL component definition to be generated")
	}

	var doc map[string]interface{}
	if err := json.Unmarshal([]byte(oscal), &doc); err != nil {
		t.Fatalf("generated OSCAL component definition is not valid JSON: %v", err)
	}
	if _, ok := doc["component-definition"]; !ok {
		t.Errorf("expected top-level OSCAL key 'component-definition', got %v", doc)
	}
}
