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

import "testing"

func TestOSCALGenerator_Generate(t *testing.T) {
	evidence := PolicyEvidence{
		GatekeeperConstraints: []GatekeeperConstraint{{Name: "no-privileged", ControlID: "SC-7"}},
		CedarPolicies:        []CedarPolicy{{ID: "workload-read", Controls: []string{"IA-2", "AC-3"}}},
		CiliumPolicies:       []CiliumPolicy{{Name: "microsegment", ControlID: "SC-7"}},
		SPIREEntries:         []SPIREEntry{{SpiffeID: "spiffe://example.mil/ns/default/sa/app", ControlID: "IA-2"}},
	}
	
	oscal := GenerateComponentDefinition(evidence)
	if oscal == "" {
		t.Error("expected OSCAL component definition to be generated")
	}
}
