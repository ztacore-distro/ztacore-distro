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
	scheme.AddKnownTypes(GroupVersion, &PolicyEvidenceCollector{}, &PolicyEvidenceCollectorList{})
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}

// GroupVersion is the API version for this package
var GroupVersion = schema.GroupVersion{Group: "ztacore.io", Version: "v1alpha1"}

// PolicyEvidenceCollectorFinalizer is the finalizer name for PolicyEvidenceCollector
const PolicyEvidenceCollectorFinalizer = "ztacore.io/policyevidencecollector-finalizer"

// EvidenceCollectionPhase represents the phase of evidence collection
type EvidenceCollectionPhase string

// Evidence collection phases.
const (
	// EvidenceCollectionPhasePending indicates collection is pending.
	EvidenceCollectionPhasePending EvidenceCollectionPhase = "Pending"
	// EvidenceCollectionPhaseCollecting indicates collection is in progress.
	EvidenceCollectionPhaseCollecting EvidenceCollectionPhase = "Collecting"
	// EvidenceCollectionPhaseSucceeded indicates collection succeeded.
	EvidenceCollectionPhaseSucceeded EvidenceCollectionPhase = "Succeeded"
	// EvidenceCollectionPhaseFailed indicates collection failed.
	EvidenceCollectionPhaseFailed EvidenceCollectionPhase = "Failed"
)

// PolicyEvidenceCollectorSpec defines the desired state of PolicyEvidenceCollector
type PolicyEvidenceCollectorSpec struct {
	// OutputConfigMap is the name of the ConfigMap where evidence will be stored
	// +kubebuilder:validation:MinLength=1
	// +optional
	OutputConfigMap string `json:"outputConfigMap,omitempty"`

	// CollectionInterval specifies how often to collect evidence
	// +optional
	CollectionInterval *metav1.Duration `json:"collectionInterval,omitempty"`

	// IncludeGatekeeperEvidence whether to include Gatekeeper constraint evidence
	// +optional
	IncludeGatekeeperEvidence bool `json:"includeGatekeeperEvidence,omitempty"`

	// IncludeCedarEvidence whether to include Cedar policy evidence
	// +optional
	IncludeCedarEvidence bool `json:"includeCedarEvidence,omitempty"`

	// IncludeCiliumEvidence whether to include Cilium network policy evidence
	// +optional
	IncludeCiliumEvidence bool `json:"includeCiliumEvidence,omitempty"`

	// IncludeSpireEvidence whether to include SPIRE identity evidence
	// +optional
	IncludeSpireEvidence bool `json:"includeSpireEvidence,omitempty"`

	// IncludeFipsEvidence whether to include FIPS 140-3 build/deployment/runtime evidence
	// +optional
	IncludeFipsEvidence bool `json:"includeFipsEvidence,omitempty"`

	// FipsEvidenceSource is the name of the ConfigMap or file path containing
	// the FIPS evidence JSON document (fips-evidence.json).
	// +optional
	FipsEvidenceSource string `json:"fipsEvidenceSource,omitempty"`
}

// PolicyEvidenceCollectorStatus defines the observed state of PolicyEvidenceCollector
type PolicyEvidenceCollectorStatus struct {
	// ObservedGeneration is the generation observed by the controller
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Phase is the current phase of evidence collection
	// +optional
	Phase EvidenceCollectionPhase `json:"phase,omitempty"`

	// ErrorMessage contains error details if collection failed
	// +optional
	ErrorMessage string `json:"errorMessage,omitempty"`

	// EvidenceConfigMap is the name of the ConfigMap containing evidence
	// +optional
	EvidenceConfigMap string `json:"evidenceConfigMap,omitempty"`

	// LastCollectionTime is the timestamp of the last evidence collection
	// +optional
	LastCollectionTime *metav1.Time `json:"lastCollectionTime,omitempty"`
}

// PolicyEvidenceCollector is the Schema for the policyevidencecollectors API.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="ConfigMap",type="string",JSONPath=".status.evidenceConfigMap"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
type PolicyEvidenceCollector struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PolicyEvidenceCollectorSpec   `json:"spec,omitempty"`
	Status PolicyEvidenceCollectorStatus `json:"status,omitempty"`
}

// DeepCopyObject implements the runtime.Object interface
func (in *PolicyEvidenceCollector) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := &PolicyEvidenceCollector{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *PolicyEvidenceCollector) DeepCopyInto(out *PolicyEvidenceCollector) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy returns a copy of the PolicyEvidenceCollector
func (in *PolicyEvidenceCollector) DeepCopy() *PolicyEvidenceCollector {
	if in == nil {
		return nil
	}
	out := &PolicyEvidenceCollector{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *PolicyEvidenceCollectorSpec) DeepCopyInto(out *PolicyEvidenceCollectorSpec) {
	*out = *in
	if in.CollectionInterval != nil {
		inCollectionInterval := *in.CollectionInterval
		out.CollectionInterval = &inCollectionInterval
	}
}

// DeepCopy returns a copy of the PolicyEvidenceCollectorSpec
func (in *PolicyEvidenceCollectorSpec) DeepCopy() *PolicyEvidenceCollectorSpec {
	if in == nil {
		return nil
	}
	out := &PolicyEvidenceCollectorSpec{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *PolicyEvidenceCollectorStatus) DeepCopyInto(out *PolicyEvidenceCollectorStatus) {
	*out = *in
	if in.LastCollectionTime != nil {
		inLastCollectionTime := *in.LastCollectionTime
		out.LastCollectionTime = &inLastCollectionTime
	}
}

// DeepCopy returns a copy of the PolicyEvidenceCollectorStatus
func (in *PolicyEvidenceCollectorStatus) DeepCopy() *PolicyEvidenceCollectorStatus {
	if in == nil {
		return nil
	}
	out := &PolicyEvidenceCollectorStatus{}
	in.DeepCopyInto(out)
	return out
}

// PolicyEvidenceCollectorList contains a list of PolicyEvidenceCollector.
// +kubebuilder:object:root=true
type PolicyEvidenceCollectorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PolicyEvidenceCollector `json:"items"`
}

// DeepCopyObject implements the runtime.Object interface
func (in *PolicyEvidenceCollectorList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := &PolicyEvidenceCollectorList{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *PolicyEvidenceCollectorList) DeepCopyInto(out *PolicyEvidenceCollectorList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	out.ListMeta = in.ListMeta
	out.Items = make([]PolicyEvidenceCollector, len(in.Items))
	copy(out.Items, in.Items)
}

// DeepCopy returns a copy of the PolicyEvidenceCollectorList
func (in *PolicyEvidenceCollectorList) DeepCopy() *PolicyEvidenceCollectorList {
	if in == nil {
		return nil
	}
	out := &PolicyEvidenceCollectorList{}
	in.DeepCopyInto(out)
	return out
}
