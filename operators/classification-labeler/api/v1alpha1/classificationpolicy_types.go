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
	scheme.AddKnownTypes(GroupVersion, &ClassificationPolicy{}, &ClassificationPolicyList{})
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}

// GroupVersion is the API version for this package
var GroupVersion = schema.GroupVersion{Group: "ztacore.io", Version: "v1alpha1"}

// ClassificationPolicyFinalizer is the finalizer name for ClassificationPolicy
const ClassificationPolicyFinalizer = "ztacore.io/classificationpolicy-finalizer"

// ClassificationPolicySpec defines the desired classification configuration
type ClassificationPolicySpec struct {
	// DefaultClassification is the default classification for all resources
	// in the managed scope. Valid values: CUI, SECRET, TS
	// +kubebuilder:validation:Enum=CUI;SECRET;TS
	// +optional
	DefaultClassification string `json:"defaultClassification,omitempty"`

	// NamespaceSelectors is a list of label selectors that identify namespaces
	// to apply this policy to. If empty, the policy applies to all namespaces.
	// +kubebuilder:validation:MinItems=1
	// +optional
	NamespaceSelectors []metav1.LabelSelector `json:"namespaceSelectors,omitempty"`
}

// ClassificationPolicyStatus defines the observed state of ClassificationPolicy
type ClassificationPolicyStatus struct {
	// EffectiveClassification is the computed classification after applying selectors
	// +optional
	EffectiveClassification string `json:"effectiveClassification,omitempty"`

	// NamespaceCount is the number of namespaces matched by selectors
	// +optional
	NamespaceCount int32 `json:"namespaceCount,omitempty"`

	// LastUpdated is the timestamp of the last update
	// +optional
	LastUpdated *metav1.Time `json:"lastUpdated,omitempty"`
}

// ClassificationPolicy is the Schema for the classificationpolicies API.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=cpolicy;cppolicy,scope=Namespaced
// +kubebuilder:printcolumn:name="Default Classification",type=string,JSONPath=`.spec.defaultClassification`
// +kubebuilder:printcolumn:name="Namespace Count",type=integer,JSONPath=`.status.namespaceCount`
// +kubebuilder:printcolumn:name="Effective Classification",type=string,JSONPath=`.status.effectiveClassification`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type ClassificationPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +optional
	Spec ClassificationPolicySpec `json:"spec,omitempty"`

	// +optional
	Status ClassificationPolicyStatus `json:"status,omitempty"`
}

// DeepCopyObject implements the runtime.Object interface
func (in *ClassificationPolicy) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := &ClassificationPolicy{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *ClassificationPolicy) DeepCopyInto(out *ClassificationPolicy) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy returns a copy of the ClassificationPolicy
func (in *ClassificationPolicy) DeepCopy() *ClassificationPolicy {
	if in == nil {
		return nil
	}
	out := &ClassificationPolicy{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *ClassificationPolicySpec) DeepCopyInto(out *ClassificationPolicySpec) {
	*out = *in
	if in.NamespaceSelectors != nil {
		out.NamespaceSelectors = make([]metav1.LabelSelector, len(in.NamespaceSelectors))
		copy(out.NamespaceSelectors, in.NamespaceSelectors)
	}
}

// DeepCopy returns a copy of the ClassificationPolicySpec
func (in *ClassificationPolicySpec) DeepCopy() *ClassificationPolicySpec {
	if in == nil {
		return nil
	}
	out := &ClassificationPolicySpec{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *ClassificationPolicyStatus) DeepCopyInto(out *ClassificationPolicyStatus) {
	*out = *in
	if in.LastUpdated != nil {
		inLastUpdated := in.LastUpdated
		inLastUpdated.DeepCopy()
		out.LastUpdated = inLastUpdated
	}
}

// DeepCopy returns a copy of the ClassificationPolicyStatus
func (in *ClassificationPolicyStatus) DeepCopy() *ClassificationPolicyStatus {
	if in == nil {
		return nil
	}
	out := &ClassificationPolicyStatus{}
	in.DeepCopyInto(out)
	return out
}

// ClassificationPolicyList contains a list of ClassificationPolicy.
// +kubebuilder:object:root=true
type ClassificationPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// +kubebuilder:validation:MinItems=1
	Items []ClassificationPolicy `json:"items"`
}

// DeepCopyObject implements the runtime.Object interface
func (in *ClassificationPolicyList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := &ClassificationPolicyList{}
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into the given location
func (in *ClassificationPolicyList) DeepCopyInto(out *ClassificationPolicyList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	out.ListMeta = in.ListMeta
	out.Items = make([]ClassificationPolicy, len(in.Items))
	copy(out.Items, in.Items)
}

// DeepCopy returns a copy of the ClassificationPolicyList
func (in *ClassificationPolicyList) DeepCopy() *ClassificationPolicyList {
	if in == nil {
		return nil
	}
	out := &ClassificationPolicyList{}
	in.DeepCopyInto(out)
	return out
}
