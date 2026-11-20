package controller

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1alpha1 "github.com/ztacore-distro/ztacore-distro/operators/classification-labeler/api/v1alpha1"
)

// applyClassification computes the effective classification for a namespace
// based on the classification policy and namespace labels.
func applyClassification(policy *v1alpha1.ClassificationPolicy, ns *corev1.Namespace) string {
	// If no selectors, use default classification
	if len(policy.Spec.NamespaceSelectors) == 0 {
		return policy.Spec.DefaultClassification
	}

	// Check if namespace matches any selector
	for _, selector := range policy.Spec.NamespaceSelectors {
		if namespaceMatchesLabelSelector(ns, &selector) {
			// Use namespace classification label if present
			if class, ok := ns.Labels["classification"]; ok {
				return class
			}
		}
	}

	// Fall back to default classification
	return policy.Spec.DefaultClassification
}

// namespaceMatchesLabelSelector checks if a namespace matches a label selector
func namespaceMatchesLabelSelector(ns *corev1.Namespace, selector *metav1.LabelSelector) bool {
	if selector.MatchLabels != nil {
		for key, value := range selector.MatchLabels {
			if ns.Labels[key] != value {
				return false
			}
		}
	}
	if len(selector.MatchExpressions) > 0 {
		return false
	}
	return true
}
