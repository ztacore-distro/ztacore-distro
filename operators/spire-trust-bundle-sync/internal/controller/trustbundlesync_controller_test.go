package controller

import (
	"testing"
)

func TestSyncTrustBundle(t *testing.T) {
	err := SyncTrustBundle("source-cluster", "target-cluster", "source.mil")
	if err == nil {
		t.Error("expected error when source cluster kubeconfig is not configured")
	}
}
