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


package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Scheme is the scheme used to register the types in this package.
var Scheme = runtime.NewScheme()

// AddToScheme registers the types in the scheme.
func AddToScheme(scheme *runtime.Scheme) error {
	return nil
}

// TrustBundleSyncSpec defines the desired state of TrustBundleSync
// +kubebuilder:object:root=true
type TrustBundleSyncSpec struct {
	// SourceCluster is the kubeconfig secret name for the source SPIRE server
	// +kubebuilder:validation:Required
	SourceCluster string `json:"sourceCluster"`

	// TargetCluster is the kubeconfig secret name for the target SPIRE server
	// +kubebuilder:validation:Required
	TargetCluster string `json:"targetCluster"`

	// TrustDomain is the SPIFFE trust domain being federated
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?\.mil$`
	TrustDomain string `json:"trustDomain"`

	// SyncInterval is how often to sync trust bundles
	// +kubebuilder:default=5m
	SyncInterval string `json:"syncInterval"`
}

// TrustBundleSyncStatus defines the observed state of TrustBundleSync
// +kubebuilder:object:root=true
type TrustBundleSyncStatus struct {
	// LastSyncTime is the timestamp of the last successful sync
	// +optional
	LastSyncTime *metav1.Time `json:"lastSyncTime,omitempty"`

	// BundleGeneration is the SPIRE bundle generation hash
	// +optional
	BundleGeneration string `json:"bundleGeneration,omitempty"`

	// Healthy indicates whether the sync is healthy
	// +optional
	Healthy bool `json:"healthy,omitempty"`
}

// +kubebuilder:object:root=true
type TrustBundleSync struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +optional
	Spec TrustBundleSyncSpec `json:"spec,omitempty"`

	// +optional
	Status TrustBundleSyncStatus `json:"status,omitempty"`
}

// DeepCopyObject implements the runtime.Object interface
func (in *TrustBundleSync) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := &TrustBundleSync{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *TrustBundleSync) DeepCopyInto(out *TrustBundleSync) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy returns a copy of the TrustBundleSync
func (in *TrustBundleSync) DeepCopy() *TrustBundleSync {
	if in == nil {
		return nil
	}
	out := &TrustBundleSync{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *TrustBundleSyncSpec) DeepCopyInto(out *TrustBundleSyncSpec) {
	*out = *in
}

// DeepCopy returns a copy of the TrustBundleSyncSpec
func (in *TrustBundleSyncSpec) DeepCopy() *TrustBundleSyncSpec {
	if in == nil {
		return nil
	}
	out := &TrustBundleSyncSpec{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *TrustBundleSyncStatus) DeepCopyInto(out *TrustBundleSyncStatus) {
	*out = *in
	if in.LastSyncTime != nil {
		inLastSyncTime := in.LastSyncTime
		inLastSyncTime.DeepCopy()
		out.LastSyncTime = inLastSyncTime
	}
}

// DeepCopy returns a copy of the TrustBundleSyncStatus
func (in *TrustBundleSyncStatus) DeepCopy() *TrustBundleSyncStatus {
	if in == nil {
		return nil
	}
	out := &TrustBundleSyncStatus{}
	in.DeepCopyInto(out)
	return out
}

// +kubebuilder:object:root=true
type TrustBundleSyncList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// +kubebuilder:validation:MinItems=1
	Items []TrustBundleSync `json:"items"`
}

// DeepCopyObject implements the runtime.Object interface
func (in *TrustBundleSyncList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := &TrustBundleSyncList{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *TrustBundleSyncList) DeepCopyInto(out *TrustBundleSyncList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	out.ListMeta = in.ListMeta
	out.Items = make([]TrustBundleSync, len(in.Items))
	copy(out.Items, in.Items)
}

// DeepCopy returns a copy of the TrustBundleSyncList
func (in *TrustBundleSyncList) DeepCopy() *TrustBundleSyncList {
	if in == nil {
		return nil
	}
	out := &TrustBundleSyncList{}
	in.DeepCopyInto(out)
	return out
}
