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
	"os"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	v1alpha1 "github.com/ztacore-distro/ztacore-distro/operators/policy-evidence-collector/api/v1alpha1"
	generator "github.com/ztacore-distro/ztacore-distro/operators/policy-evidence-collector/internal/oscal"
)

// PolicyEvidenceCollectorReconciler reconciles a PolicyEvidenceCollector object
type PolicyEvidenceCollectorReconciler struct {
	Client    client.Client
	Scheme    *runtime.Scheme
	Recorder  record.EventRecorder
	OutputDir string
}

// +kubebuilder:rbac:groups=ztacore.io,resources=policyevidencecollectors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ztacore.io,resources=policyevidencecollectors/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ztacore.io,resources=policyevidencecollectors/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile is part of the main reconciliation loop for PolicyEvidenceCollector.
func (r *PolicyEvidenceCollectorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Reconciling PolicyEvidenceCollector", "name", req.Name, "namespace", req.Namespace)

	// Fetch the PolicyEvidenceCollector instance
	collector := &v1alpha1.PolicyEvidenceCollector{}
	if err := r.Client.Get(ctx, req.NamespacedName, collector); err != nil {
		if errors.IsNotFound(err) {
			logger.Info("PolicyEvidenceCollector resource not found. Ignoring since object must be deleted.")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get PolicyEvidenceCollector")
		return ctrl.Result{}, err
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(collector, v1alpha1.PolicyEvidenceCollectorFinalizer) {
		controllerutil.AddFinalizer(collector, v1alpha1.PolicyEvidenceCollectorFinalizer)
		if err := r.Client.Update(ctx, collector); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	// Handle deletion
	if !collector.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, collector)
	}

	// Reconcile the collector
	return r.reconcileCollector(ctx, collector)
}

func (r *PolicyEvidenceCollectorReconciler) reconcileCollector(ctx context.Context, collector *v1alpha1.PolicyEvidenceCollector) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Check if generation changed
	if collector.Status.ObservedGeneration != collector.Generation {
		logger.Info("Generation changed, triggering evidence collection", "generation", collector.Generation)
		collector.Status.ObservedGeneration = collector.Generation
		collector.Status.Phase = v1alpha1.EvidenceCollectionPhaseCollecting
		now := metav1.Now()
		collector.Status.LastCollectionTime = &now
		if err := r.Client.Status().Update(ctx, collector); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	// Collect evidence based on spec
	evidence, err := r.collectEvidence(ctx, collector)
	if err != nil {
		logger.Error(err, "Failed to collect evidence")
		collector.Status.Phase = v1alpha1.EvidenceCollectionPhaseFailed
		collector.Status.ErrorMessage = err.Error()
		now := metav1.Now()
		collector.Status.LastCollectionTime = &now
		if updateErr := r.Client.Status().Update(ctx, collector); updateErr != nil {
			return ctrl.Result{}, updateErr
		}
		r.Recorder.Eventf(collector, corev1.EventTypeWarning, "CollectionFailed", "Evidence collection failed: %v", err)
		return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
	}

	// Store evidence in ConfigMap
	if err := r.storeEvidence(ctx, collector, evidence); err != nil {
		logger.Error(err, "Failed to store evidence")
		collector.Status.Phase = v1alpha1.EvidenceCollectionPhaseFailed
		collector.Status.ErrorMessage = err.Error()
		if updateErr := r.Client.Status().Update(ctx, collector); updateErr != nil {
			return ctrl.Result{}, updateErr
		}
		return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
	}

	// Update status to success
	collector.Status.Phase = v1alpha1.EvidenceCollectionPhaseSucceeded
	collector.Status.ErrorMessage = ""
	collector.Status.EvidenceConfigMap = collector.Spec.OutputConfigMap
	now := metav1.Now()
	collector.Status.LastCollectionTime = &now

	if err := r.Client.Status().Update(ctx, collector); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully collected and stored evidence",
		"configMap", collector.Spec.OutputConfigMap,
		"evidenceSize", len(evidence))

	r.Recorder.Eventf(collector, corev1.EventTypeNormal, "CollectionSucceeded", "Evidence collected and stored in ConfigMap %s", collector.Spec.OutputConfigMap)

	// Requeue based on schedule
	if collector.Spec.CollectionInterval != nil {
		return ctrl.Result{RequeueAfter: collector.Spec.CollectionInterval.Duration}, nil
	}
	return ctrl.Result{RequeueAfter: 1 * time.Hour}, nil
}

func (r *PolicyEvidenceCollectorReconciler) collectEvidence(_ context.Context, collector *v1alpha1.PolicyEvidenceCollector) (string, error) {
	// In a real implementation, this would:
	// 1. Query Gatekeeper for constraints and violations
	// 2. Query Cedar policies
	// 3. Query Cilium network policies
	// 4. Query SPIRE entries
	// 5. Generate OSCAL component definition

	// For now, generate a minimal OSCAL component definition
	var oscalEvidence string
	if collector.Spec.IncludeFipsEvidence {
		pe := generator.PolicyEvidence{}
		if collector.Spec.FipsEvidenceSource != "" {
			if data, err := os.ReadFile(collector.Spec.FipsEvidenceSource); err == nil {
				if fips, perr := generator.ParseFIPSEvidence(data, collector.Spec.FipsEvidenceSource); perr == nil {
					pe.FIPSEvidence = fips
				} else {
					return "", fmt.Errorf("failed to parse FIPS evidence: %w", perr)
				}
			} else {
				return "", fmt.Errorf("failed to read FIPS evidence source %q: %w", collector.Spec.FipsEvidenceSource, err)
			}
		}
		oscalEvidence = generator.GenerateComponentDefinition(pe)
	} else {
		oscalEvidence = generator.GenerateOSCALComponentDefinition(collector)
	}
	evidence := oscalEvidence
	if r.OutputDir != "" {
		if err := os.MkdirAll(r.OutputDir, 0o755); err != nil {
			return "", fmt.Errorf("failed to create evidence output directory: %w", err)
		}
		if err := os.WriteFile(filepath.Join(r.OutputDir, "component-definition.json"), []byte(evidence), 0o644); err != nil {
			return "", fmt.Errorf("failed to write OSCAL component definition: %w", err)
		}
	}
	return evidence, nil
}

func (r *PolicyEvidenceCollectorReconciler) storeEvidence(ctx context.Context, collector *v1alpha1.PolicyEvidenceCollector, evidence string) error {
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      collector.Spec.OutputConfigMap,
			Namespace: collector.Namespace,
		},
		Data: map[string]string{
			"evidence.json": evidence,
		},
	}

	// Set controller reference
	if err := controllerutil.SetControllerReference(collector, cm, r.Scheme); err != nil {
		return fmt.Errorf("failed to set controller reference: %w", err)
	}

	// Create or update ConfigMap
	existing := &corev1.ConfigMap{}
	err := r.Client.Get(ctx, types.NamespacedName{Name: cm.Name, Namespace: cm.Namespace}, existing)
	if err != nil {
		if errors.IsNotFound(err) {
			return r.Client.Create(ctx, cm)
		}
		return err
	}

	existing.Data = cm.Data
	return r.Client.Update(ctx, existing)
}

func (r *PolicyEvidenceCollectorReconciler) handleDeletion(ctx context.Context, collector *v1alpha1.PolicyEvidenceCollector) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Handling deletion of PolicyEvidenceCollector", "name", collector.Name)

	// Clean up ConfigMap if it exists
	cm := &corev1.ConfigMap{}
	err := r.Client.Get(ctx, types.NamespacedName{Name: collector.Spec.OutputConfigMap, Namespace: collector.Namespace}, cm)
	if err == nil {
		if err := r.Client.Delete(ctx, cm); err != nil {
			logger.Error(err, "Failed to delete evidence ConfigMap")
			return ctrl.Result{}, err
		}
		logger.Info("Deleted evidence ConfigMap", "name", collector.Spec.OutputConfigMap)
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(collector, v1alpha1.PolicyEvidenceCollectorFinalizer)
	if err := r.Client.Update(ctx, collector); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully handled deletion")
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *PolicyEvidenceCollectorReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.PolicyEvidenceCollector{}).
		Owns(&corev1.ConfigMap{}).
		Complete(r)
}
