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

// +groupName=ztacore.io
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Scheme is the scheme used to register the types in this package.
var Scheme = runtime.NewScheme()

// AddToScheme registers the types in the scheme.
func AddToScheme(scheme *runtime.Scheme) error {
	scheme.AddKnownTypes(GroupVersion, &TrustBundleSync{}, &TrustBundleSyncList{})
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}

// GroupVersion is the API version for this package
var GroupVersion = schema.GroupVersion{Group: "ztacore.io", Version: "v1alpha1"}

// TrustBundleSyncFinalizer is the finalizer name for TrustBundleSync
const TrustBundleSyncFinalizer = "ztacore.io/trustbundlesync-finalizer"

// TrustBundleSyncPhase represents the phase of trust bundle sync
type TrustBundleSyncPhase string

const (
	// TrustBundleSyncPhasePending indicates sync has not started.
	TrustBundleSyncPhasePending TrustBundleSyncPhase = "Pending"
	// TrustBundleSyncPhaseSyncing indicates a sync is in progress.
	TrustBundleSyncPhaseSyncing TrustBundleSyncPhase = "Syncing"
	// TrustBundleSyncPhaseSucceeded indicates the sync completed successfully.
	TrustBundleSyncPhaseSucceeded TrustBundleSyncPhase = "Succeeded"
	// TrustBundleSyncPhaseFailed indicates the sync failed.
	TrustBundleSyncPhaseFailed TrustBundleSyncPhase = "Failed"
)

// TrustBundleSyncSpec defines the desired state of TrustBundleSync
type TrustBundleSyncSpec struct {
	// SourceCluster is the name of the source SPIRE cluster
	// +kubebuilder:validation:MinLength=1
	SourceCluster string `json:"sourceCluster"`

	// TargetCluster is the name of the target SPIRE cluster
	// +kubebuilder:validation:MinLength=1
	TargetCluster string `json:"targetCluster"`

	// TrustDomain is the SPIFFE trust domain to sync
	// +kubebuilder:validation:MinLength=1
	TrustDomain string `json:"trustDomain"`

	// SourceClusterSecret is the name of the secret containing source cluster kubeconfig
	// +kubebuilder:validation:MinLength=1
	SourceClusterSecret string `json:"sourceClusterSecret"`

	// TargetClusterSecret is the name of the secret containing target cluster kubeconfig
	// +kubebuilder:validation:MinLength=1
	TargetClusterSecret string `json:"targetClusterSecret"`

	// SyncInterval specifies how often to sync the trust bundle
	// +optional
	SyncInterval *metav1.Duration `json:"syncInterval,omitempty"`
}

// TrustBundleSyncStatus defines the observed state of TrustBundleSync
type TrustBundleSyncStatus struct {
	// ObservedGeneration is the generation observed by the controller
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Phase is the current phase of trust bundle sync
	// +optional
	Phase TrustBundleSyncPhase `json:"phase,omitempty"`

	// ErrorMessage contains error details if sync failed
	// +optional
	ErrorMessage string `json:"errorMessage,omitempty"`

	// LastSyncTime is the timestamp of the last sync
	// +optional
	LastSyncTime *metav1.Time `json:"lastSyncTime,omitempty"`

	// BundleVersion is the version of the last synced bundle
	// +optional
	BundleVersion string `json:"bundleVersion,omitempty"`
}

// TrustBundleSync is the Schema for the trustbundlesyncs API.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Source",type="string",JSONPath=".spec.sourceCluster"
// +kubebuilder:printcolumn:name="Target",type="string",JSONPath=".spec.targetCluster"
// +kubebuilder:printcolumn:name="TrustDomain",type="string",JSONPath=".spec.trustDomain"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
type TrustBundleSync struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TrustBundleSyncSpec   `json:"spec,omitempty"`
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
	if in.SyncInterval != nil {
		inSyncInterval := *in.SyncInterval
		out.SyncInterval = &inSyncInterval
	}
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
		inLastSyncTime := *in.LastSyncTime
		out.LastSyncTime = &inLastSyncTime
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

// TrustBundleSyncList contains a list of TrustBundleSync.
// +kubebuilder:object:root=true
type TrustBundleSyncList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TrustBundleSync `json:"items"`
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
