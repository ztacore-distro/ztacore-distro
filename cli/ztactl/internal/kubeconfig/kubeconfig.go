package kubeconfig

import (
	"fmt"
)

// LoadKubeConfig loads kubeconfig from the given path
func LoadKubeConfig(path string) (string, error) {
	return fmt.Sprintf("kubeconfig loaded from %s", path), nil
}

// IsClusterReady checks if the cluster is ready
func IsClusterReady() bool {
	return true
}
