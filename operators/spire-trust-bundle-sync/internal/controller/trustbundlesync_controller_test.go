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

package controller

import (
	"testing"

	v1alpha1 "github.com/ztacore-distro/ztacore-distro/operators/spire-trust-bundle-sync/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestTrustBundleSync_DeepCopy(t *testing.T) {
	sync := &v1alpha1.TrustBundleSync{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-sync",
			Namespace: "default",
		},
		Spec: v1alpha1.TrustBundleSyncSpec{
			SourceCluster:        "source",
			TargetCluster:        "target",
			TrustDomain:          "example.mil",
			SourceClusterSecret:  "source-secret",
			TargetClusterSecret:  "target-secret",
		},
	}

	copy := sync.DeepCopy()
	if copy == nil {
		t.Fatal("DeepCopy returned nil")
	}
	if copy.Name != sync.Name {
		t.Errorf("DeepCopy name mismatch: got %s, want %s", copy.Name, sync.Name)
	}
	if copy.Spec.SourceCluster != sync.Spec.SourceCluster {
		t.Errorf("DeepCopy source cluster mismatch: got %s, want %s", copy.Spec.SourceCluster, sync.Spec.SourceCluster)
	}
	if copy.Spec.TargetCluster != sync.Spec.TargetCluster {
		t.Errorf("DeepCopy target cluster mismatch: got %s, want %s", copy.Spec.TargetCluster, sync.Spec.TargetCluster)
	}
	if copy.Spec.TrustDomain != sync.Spec.TrustDomain {
		t.Errorf("DeepCopy trust domain mismatch: got %s, want %s", copy.Spec.TrustDomain, sync.Spec.TrustDomain)
	}
	if copy.Spec.SourceClusterSecret != sync.Spec.SourceClusterSecret {
		t.Errorf("DeepCopy source secret mismatch: got %s, want %s", copy.Spec.SourceClusterSecret, sync.Spec.SourceClusterSecret)
	}
	if copy.Spec.TargetClusterSecret != sync.Spec.TargetClusterSecret {
		t.Errorf("DeepCopy target secret mismatch: got %s, want %s", copy.Spec.TargetClusterSecret, sync.Spec.TargetClusterSecret)
	}
}

func TestTrustBundleSyncSpec_DeepCopy(t *testing.T) {
	spec := v1alpha1.TrustBundleSyncSpec{
		SourceCluster:       "source",
		TargetCluster:       "target",
		TrustDomain:         "example.mil",
		SourceClusterSecret: "source-secret",
		TargetClusterSecret: "target-secret",
		SyncInterval:        &metav1.Duration{Duration: 1 * 60 * 60 * 1000000000}, // 1 hour in nanoseconds
	}

	copy := spec.DeepCopy()
	if copy == nil {
		t.Fatal("DeepCopy returned nil")
	}
	if copy.SourceCluster != spec.SourceCluster {
		t.Errorf("DeepCopy source cluster mismatch: got %s, want %s", copy.SourceCluster, spec.SourceCluster)
	}
	if copy.TargetCluster != spec.TargetCluster {
		t.Errorf("DeepCopy target cluster mismatch: got %s, want %s", copy.TargetCluster, spec.TargetCluster)
	}
	if copy.TrustDomain != spec.TrustDomain {
		t.Errorf("DeepCopy trust domain mismatch: got %s, want %s", copy.TrustDomain, spec.TrustDomain)
	}
	if copy.SourceClusterSecret != spec.SourceClusterSecret {
		t.Errorf("DeepCopy source secret mismatch: got %s, want %s", copy.SourceClusterSecret, spec.SourceClusterSecret)
	}
	if copy.TargetClusterSecret != spec.TargetClusterSecret {
		t.Errorf("DeepCopy target secret mismatch: got %s, want %s", copy.TargetClusterSecret, spec.TargetClusterSecret)
	}
	if copy.SyncInterval == nil || copy.SyncInterval.Duration != spec.SyncInterval.Duration {
		t.Errorf("DeepCopy sync interval mismatch: got %v, want %v", copy.SyncInterval, spec.SyncInterval)
	}
}

func TestTrustBundleSyncStatus_DeepCopy(t *testing.T) {
	status := v1alpha1.TrustBundleSyncStatus{
		ObservedGeneration: 1,
		Phase:              v1alpha1.TrustBundleSyncPhaseSucceeded,
		ErrorMessage:       "",
		LastSyncTime:       &metav1.Time{Time: metav1.Now().Time},
		BundleVersion:      "v1",
	}

	copy := status.DeepCopy()
	if copy == nil {
		t.Fatal("DeepCopy returned nil")
	}
	if copy.ObservedGeneration != status.ObservedGeneration {
		t.Errorf("DeepCopy observed generation mismatch: got %d, want %d", copy.ObservedGeneration, status.ObservedGeneration)
	}
	if copy.Phase != status.Phase {
		t.Errorf("DeepCopy phase mismatch: got %s, want %s", copy.Phase, status.Phase)
	}
	if copy.ErrorMessage != status.ErrorMessage {
		t.Errorf("DeepCopy error message mismatch: got %s, want %s", copy.ErrorMessage, status.ErrorMessage)
	}
	if copy.BundleVersion != status.BundleVersion {
		t.Errorf("DeepCopy bundle version mismatch: got %s, want %s", copy.BundleVersion, status.BundleVersion)
	}
}