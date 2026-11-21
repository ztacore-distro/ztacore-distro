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
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	v1alpha1 "github.com/ztacore-distro/ztacore-distro/operators/classification-labeler/api/v1alpha1"
)

// ClassificationPolicyReconciler reconciles a ClassificationPolicy object
type ClassificationPolicyReconciler struct {
	Client   client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=ztacore.io,resources=classificationpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ztacore.io,resources=classificationpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ztacore.io,resources=classificationpolicies/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch;update;patch

// Reconcile is part of the main reconciliation loop for ClassificationPolicy.
func (r *ClassificationPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Reconciling ClassificationPolicy", "name", req.Name, "namespace", req.Namespace)

	// Fetch the ClassificationPolicy instance
	policy := &v1alpha1.ClassificationPolicy{}
	if err := r.Client.Get(ctx, req.NamespacedName, policy); err != nil {
		if errors.IsNotFound(err) {
			logger.Info("ClassificationPolicy resource not found. Ignoring since object must be deleted.")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get ClassificationPolicy")
		return ctrl.Result{}, err
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(policy, v1alpha1.ClassificationPolicyFinalizer) {
		controllerutil.AddFinalizer(policy, v1alpha1.ClassificationPolicyFinalizer)
		if err := r.Client.Update(ctx, policy); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	// Handle deletion
	if !policy.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, policy)
	}

	// Reconcile the policy
	return r.reconcilePolicy(ctx, policy)
}

func (r *ClassificationPolicyReconciler) reconcilePolicy(ctx context.Context, policy *v1alpha1.ClassificationPolicy) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// List all namespaces that match the policy selectors
	namespaceList := &corev1.NamespaceList{}
	if err := r.Client.List(ctx, namespaceList); err != nil {
		logger.Error(err, "Failed to list namespaces")
		return ctrl.Result{}, err
	}

	matchedNamespaces := 0
	var effectiveClassifications []string

	for _, ns := range namespaceList.Items {
		// Skip system namespaces
		if isSystemNamespace(ns.Name) {
			continue
		}

		matched := false
		if len(policy.Spec.NamespaceSelectors) == 0 {
			// No selectors means apply to all non-system namespaces
			matched = true
		} else {
			for _, selector := range policy.Spec.NamespaceSelectors {
				if namespaceMatchesLabelSelector(&ns, &selector) {
					matched = true
					break
				}
			}
		}

		if matched {
			matchedNamespaces++
			classification := applyClassification(policy, &ns)
			effectiveClassifications = append(effectiveClassifications, fmt.Sprintf("%s=%s", ns.Name, classification))

			// Apply classification label to namespace
			if err := r.applyClassificationLabel(ctx, &ns, classification); err != nil {
				logger.Error(err, "Failed to apply classification label", "namespace", ns.Name)
				r.Recorder.Eventf(policy, corev1.EventTypeWarning, "LabelFailed", "Failed to label namespace %s: %v", ns.Name, err)
				continue
			}
			r.Recorder.Eventf(policy, corev1.EventTypeNormal, "NamespaceLabeled", "Applied classification %s to namespace %s", classification, ns.Name)
		}
	}

	// Update status
	policy.Status.EffectiveClassification = policy.Spec.DefaultClassification
	if len(effectiveClassifications) > 0 {
		// For status, we just show the default classification applied
		policy.Status.EffectiveClassification = policy.Spec.DefaultClassification
	}
	policy.Status.NamespaceCount = int32(matchedNamespaces)
	now := metav1.Now()
	policy.Status.LastUpdated = &now

	if err := r.Client.Status().Update(ctx, policy); err != nil {
		logger.Error(err, "Failed to update ClassificationPolicy status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled ClassificationPolicy",
		"matchedNamespaces", matchedNamespaces,
		"defaultClassification", policy.Spec.DefaultClassification)

	// Requeue periodically to catch new namespaces
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

func (r *ClassificationPolicyReconciler) applyClassificationLabel(ctx context.Context, ns *corev1.Namespace, classification string) error {
	// Check if label already exists and matches
	if ns.Labels["classification"] == classification {
		return nil
	}

	// Apply the classification label
	if ns.Labels == nil {
		ns.Labels = make(map[string]string)
	}
	ns.Labels["classification"] = classification

	return r.Client.Update(ctx, ns)
}

func (r *ClassificationPolicyReconciler) handleDeletion(ctx context.Context, policy *v1alpha1.ClassificationPolicy) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Handling deletion of ClassificationPolicy", "name", policy.Name)

	// Remove classification labels from managed namespaces
	namespaceList := &corev1.NamespaceList{}
	if err := r.Client.List(ctx, namespaceList); err != nil {
		logger.Error(err, "Failed to list namespaces during deletion")
		return ctrl.Result{}, err
	}

	for _, ns := range namespaceList.Items {
		if isSystemNamespace(ns.Name) {
			continue
		}

		matched := false
		if len(policy.Spec.NamespaceSelectors) == 0 {
			matched = true
		} else {
			for _, selector := range policy.Spec.NamespaceSelectors {
				if namespaceMatchesLabelSelector(&ns, &selector) {
					matched = true
					break
				}
			}
		}

		if matched && ns.Labels["classification"] != "" {
			delete(ns.Labels, "classification")
			if err := r.Client.Update(ctx, &ns); err != nil {
				logger.Error(err, "Failed to remove classification label during deletion", "namespace", ns.Name)
				continue
			}
			logger.Info("Removed classification label from namespace", "namespace", ns.Name)
		}
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(policy, v1alpha1.ClassificationPolicyFinalizer)
	if err := r.Client.Update(ctx, policy); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully handled deletion")
	return ctrl.Result{}, nil
}

// isSystemNamespace returns true for Kubernetes system namespaces that should not be managed
func isSystemNamespace(name string) bool {
	systemNamespaces := map[string]bool{
		"kube-system":     true,
		"kube-public":     true,
		"kube-node-lease": true,
		"default":         true,
	}
	return systemNamespaces[name]
}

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
		return false // MatchExpressions not implemented in this simplified version
	}
	return true
}

// SetupWithManager sets up the controller with the Manager.
func (r *ClassificationPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.ClassificationPolicy{}).
		Owns(&corev1.Namespace{}).
		Complete(r)
}
