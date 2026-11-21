package spire

import (
	"fmt"
)

// RegisterWorkload registers a SPIFFE workload identity
func RegisterWorkload(spiffeID, trustDomain string) error {
	fmt.Printf("Registering workload %s in trust domain %s\n", spiffeID, trustDomain)
	return nil
}

// GetTrustBundle retrieves the SPIFFE trust bundle
func GetTrustBundle(trustDomain string) (string, error) {
	return fmt.Sprintf("trust bundle for %s", trustDomain), nil
}
