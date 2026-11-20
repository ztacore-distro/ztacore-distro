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
