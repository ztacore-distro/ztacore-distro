package policy

import (
	"fmt"
)

// GenerateEvidence generates OSCAL policy evidence
func GenerateEvidence() (string, error) {
	return `{"component":{"type":"software","title":"ZTA Core Distro"}}`, nil
}

// ListPolicies lists all configured policies
func ListPolicies() ([]string, error) {
	return []string{"noprivileged", "classification-enforcement", "cross-trust-domain-deny"}, nil
}
