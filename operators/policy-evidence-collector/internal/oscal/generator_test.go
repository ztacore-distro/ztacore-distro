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

// componentProps decodes an OSCAL component definition and returns the first
// component's props keyed by prop name.
func componentProps(t *testing.T, oscal string) map[string]map[string]interface{} {
	t.Helper()

	var doc struct {
		ComponentDefinition struct {
			Components []struct {
				Props []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
					NS    string `json:"ns"`
				} `json:"props"`
			} `json:"components"`
		} `json:"component-definition"`
	}
	if err := json.Unmarshal([]byte(oscal), &doc); err != nil {
		t.Fatalf("generated OSCAL component definition is not valid JSON: %v", err)
	}
	if len(doc.ComponentDefinition.Components) == 0 {
		t.Fatal("expected at least one component in component definition")
	}

	props := map[string]map[string]interface{}{}
	for _, p := range doc.ComponentDefinition.Components[0].Props {
		props[p.Name] = map[string]interface{}{"value": p.Value, "ns": p.NS}
	}
	return props
}

func TestGenerateComponentDefinitionFIPSProps(t *testing.T) {
	evidence := PolicyEvidence{
		FIPSEvidence: &FIPSEvidence{
			Status:     "pass",
			ClaimLevel: "L1",
			GoFips140:  "GOFIPS140=latest",
			Source:     "fips-evidence.json",
			Components: []FIPSEvidenceComponent{
				{Name: "ztactl", Type: "owned", Status: "pass", GoFips140: "GOFIPS140=latest"},
				{Name: "etcd", Type: "upstream", Status: "not_observed"},
			},
			Checks: []FIPSEvidenceCheck{
				{ID: "ztactl.build.gofips140", Level: "L1", Status: "pass", Expected: "GOFIPS140=latest", Observed: "GOFIPS140=latest"},
				{ID: "etcd.tls.cipher", Level: "L2", Status: "not_observed"},
			},
		},
	}

	props := componentProps(t, GenerateComponentDefinition(evidence))

	for name, want := range map[string]string{
		"fips-status":                                "pass",
		"fips-claim-level":                           "L1",
		"go-fips140":                                 "GOFIPS140=latest",
		"fips-evidence-source":                       "fips-evidence.json",
		"fips-component:ztactl:status":               "pass",
		"fips-component:ztactl:type":                 "owned",
		"fips-component:ztactl:go-fips140":           "GOFIPS140=latest",
		"fips-component:etcd:status":                 "not_observed",
		"fips-component:etcd:type":                   "upstream",
		"fips-check:ztactl.build.gofips140:status":   "pass",
		"fips-check:ztactl.build.gofips140:level":    "L1",
		"fips-check:ztactl.build.gofips140:expected": "GOFIPS140=latest",
		"fips-check:ztactl.build.gofips140:observed": "GOFIPS140=latest",
		"fips-check:etcd.tls.cipher:status":          "not_observed",
		"fips-check:etcd.tls.cipher:level":           "L2",
	} {
		got, ok := props[name]
		if !ok {
			t.Errorf("expected FIPS prop %q, not found in %v", name, props)
			continue
		}
		if got["value"] != want {
			t.Errorf("prop %q = %v, want %q", name, got["value"], want)
		}
		if got["ns"] != "https://ztacore.io/fips-evidence" {
			t.Errorf("prop %q ns = %v, want fips evidence namespace", name, got["ns"])
		}
	}

	if _, ok := props["fips-check:etcd.tls.cipher:expected"]; ok {
		t.Error("expected omitted optional expected prop to not be emitted")
	}
	if _, ok := props["fips-component:etcd:go-fips140"]; ok {
		t.Error("expected omitted optional component go-fips140 prop to not be emitted")
	}
}

func TestGenerateComponentDefinitionWithoutFIPSProps(t *testing.T) {
	props := componentProps(t, GenerateComponentDefinition(PolicyEvidence{}))
	for name, prop := range props {
		if strings.HasPrefix(name, "fips-") || prop["ns"] == "https://ztacore.io/fips-evidence" {
			t.Errorf("did not expect FIPS prop %q without FIPS evidence", name)
		}
	}

	props = componentProps(t, GenerateOSCALComponentDefinition(nil))
	for name, prop := range props {
		if strings.HasPrefix(name, "fips-") || prop["ns"] == "https://ztacore.io/fips-evidence" {
			t.Errorf("did not expect FIPS prop %q in default component definition", name)
		}
	}
}
