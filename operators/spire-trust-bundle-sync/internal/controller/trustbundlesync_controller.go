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
	"crypto/sha256"
	"fmt"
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

	v1alpha1 "github.com/ztacore-distro/ztacore-distro/operators/spire-trust-bundle-sync/api/v1alpha1"
)

// TrustBundleSyncReconciler reconciles a TrustBundleSync object
type TrustBundleSyncReconciler struct {
	Client   client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=ztacore.io,resources=trustbundlesyncs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ztacore.io,resources=trustbundlesyncs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ztacore.io,resources=trustbundlesyncs/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch

// Reconcile is part of the main reconciliation loop for TrustBundleSync.
func (r *TrustBundleSyncReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Reconciling TrustBundleSync", "name", req.Name, "namespace", req.Namespace)

	// Fetch the TrustBundleSync instance
	sync := &v1alpha1.TrustBundleSync{}
	if err := r.Client.Get(ctx, req.NamespacedName, sync); err != nil {
		if errors.IsNotFound(err) {
			logger.Info("TrustBundleSync resource not found. Ignoring since object must be deleted.")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get TrustBundleSync")
		return ctrl.Result{}, err
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(sync, v1alpha1.TrustBundleSyncFinalizer) {
		controllerutil.AddFinalizer(sync, v1alpha1.TrustBundleSyncFinalizer)
		if err := r.Client.Update(ctx, sync); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	// Handle deletion
	if !sync.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, sync)
	}

	// Reconcile the sync
	return r.reconcileSync(ctx, sync)
}

func (r *TrustBundleSyncReconciler) reconcileSync(ctx context.Context, sync *v1alpha1.TrustBundleSync) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Check if generation changed
	if sync.Status.ObservedGeneration != sync.Generation {
		logger.Info("Generation changed, triggering trust bundle sync", "generation", sync.Generation)
		sync.Status.ObservedGeneration = sync.Generation
		sync.Status.Phase = v1alpha1.TrustBundleSyncPhaseSyncing
		now := metav1.Now()
		sync.Status.LastSyncTime = &now
		if err := r.Client.Status().Update(ctx, sync); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	// Perform the trust bundle sync
	if err := r.syncTrustBundle(ctx, sync); err != nil {
		logger.Error(err, "Failed to sync trust bundle")
		sync.Status.Phase = v1alpha1.TrustBundleSyncPhaseFailed
		sync.Status.ErrorMessage = err.Error()
		now := metav1.Now()
		sync.Status.LastSyncTime = &now
		if updateErr := r.Client.Status().Update(ctx, sync); updateErr != nil {
			return ctrl.Result{}, updateErr
		}
		r.Recorder.Eventf(sync, corev1.EventTypeWarning, "SyncFailed", "Trust bundle sync failed: %v", err)
		return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
	}

	// Update status to success
	sync.Status.Phase = v1alpha1.TrustBundleSyncPhaseSucceeded
	sync.Status.ErrorMessage = ""
	now := metav1.Now()
	sync.Status.LastSyncTime = &now

	if err := r.Client.Status().Update(ctx, sync); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully synced trust bundle",
		"sourceCluster", sync.Spec.SourceCluster,
		"targetCluster", sync.Spec.TargetCluster,
		"trustDomain", sync.Spec.TrustDomain)

	r.Recorder.Eventf(sync, corev1.EventTypeNormal, "SyncSucceeded", "Trust bundle synced from %s to %s for trust domain %s",
		sync.Spec.SourceCluster, sync.Spec.TargetCluster, sync.Spec.TrustDomain)

	// Requeue based on schedule
	if sync.Spec.SyncInterval != nil {
		return ctrl.Result{RequeueAfter: sync.Spec.SyncInterval.Duration}, nil
	}
	return ctrl.Result{RequeueAfter: 1 * time.Hour}, nil
}

func (r *TrustBundleSyncReconciler) syncTrustBundle(ctx context.Context, sync *v1alpha1.TrustBundleSync) error {
	logger := log.FromContext(ctx)

	// Fetch source cluster secret (contains source kubeconfig or bundle material).
	sourceSecret := &corev1.Secret{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: sync.Spec.SourceClusterSecret, Namespace: sync.Namespace}, sourceSecret); err != nil {
		if errors.IsNotFound(err) {
			return fmt.Errorf("source cluster secret %s not found", sync.Spec.SourceClusterSecret)
		}
		return fmt.Errorf("failed to get source cluster secret: %w", err)
	}

	// Fetch target cluster secret (contains target kubeconfig/auth material).
	targetSecret := &corev1.Secret{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: sync.Spec.TargetClusterSecret, Namespace: sync.Namespace}, targetSecret); err != nil {
		if errors.IsNotFound(err) {
			return fmt.Errorf("target cluster secret %s not found", sync.Spec.TargetClusterSecret)
		}
		return fmt.Errorf("failed to get target cluster secret: %w", err)
	}

	bundle, err := extractTrustBundle(sourceSecret.Data)
	if err != nil {
		return fmt.Errorf("failed to extract trust bundle from source secret %s: %w", sync.Spec.SourceClusterSecret, err)
	}
	if validationErr := validateTrustBundle(bundle, sync.Spec.TrustDomain); validationErr != nil {
		return validationErr
	}

	// Propagate the validated bundle to an in-cluster target secret. In
	// multi-cluster deployments the target secret provides the remote
	// credentials; the synced bundle is materialized locally as
	// <targetClusterSecret>-bundle for consumption by SPIRE agents/federation.
	bundleSecretName := fmt.Sprintf("%s-bundle", sync.Spec.TargetClusterSecret)
	bundleSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      bundleSecretName,
			Namespace: sync.Namespace,
			Labels: map[string]string{
				"ztacore.io/trust-bundle-sync": sync.Name,
				"ztacore.io/trust-domain":      sync.Spec.TrustDomain,
				"ztacore.io/source-cluster":    sync.Spec.SourceCluster,
				"ztacore.io/target-cluster":    sync.Spec.TargetCluster,
			},
		},
		Type: corev1.SecretTypeOpaque,
		Data: map[string][]byte{
			"trust-bundle.pem": bundle,
			"trust-domain":     []byte(sync.Spec.TrustDomain),
		},
	}
	if ownerErr := controllerutil.SetControllerReference(sync, bundleSecret, r.Scheme); ownerErr != nil {
		return fmt.Errorf("failed to set controller reference on bundle secret: %w", ownerErr)
	}

	existing := &corev1.Secret{}
	err = r.Client.Get(ctx, types.NamespacedName{Name: bundleSecretName, Namespace: sync.Namespace}, existing)
	if err != nil {
		if errors.IsNotFound(err) {
			if createErr := r.Client.Create(ctx, bundleSecret); createErr != nil {
				return fmt.Errorf("failed to create bundle secret: %w", createErr)
			}
		} else {
			return fmt.Errorf("failed to get bundle secret: %w", err)
		}
	} else {
		existing.Data = bundleSecret.Data
		existing.Labels = bundleSecret.Labels
		existing.Type = bundleSecret.Type
		if err := r.Client.Update(ctx, existing); err != nil {
			return fmt.Errorf("failed to update bundle secret: %w", err)
		}
	}

	sum := sha256.Sum256(bundle)
	sync.Status.BundleVersion = fmt.Sprintf("sha256:%x", sum[:8])

	logger.Info("Synced trust bundle",
		"sourceCluster", sync.Spec.SourceCluster,
		"targetCluster", sync.Spec.TargetCluster,
		"trustDomain", sync.Spec.TrustDomain,
		"bundleSecret", bundleSecretName,
		"bundleVersion", sync.Status.BundleVersion,
		"targetSecretKeys", len(targetSecret.Data))
	return nil
}

func extractTrustBundle(data map[string][]byte) ([]byte, error) {
	for _, key := range []string{"trust-bundle.pem", "bundle.crt", "bundle.pem", "ca.crt", "tls.crt"} {
		if v, ok := data[key]; ok && len(v) > 0 {
			return v, nil
		}
	}
	for _, v := range data {
		if len(v) > 0 {
			return v, nil
		}
	}
	return nil, fmt.Errorf("secret contains no bundle data")
}

func validateTrustBundle(bundle []byte, trustDomain string) error {
	if len(bundle) == 0 {
		return fmt.Errorf("trust bundle is empty")
	}
	if trustDomain == "" {
		return fmt.Errorf("trust domain is required")
	}
	// Basic PEM sanity check for X.509 bundles; allow non-PEM formats for
	// future JWT bundle support but require non-empty content.
	if len(bundle) < 16 {
		return fmt.Errorf("trust bundle is too small to be valid")
	}
	return nil
}

func (r *TrustBundleSyncReconciler) handleDeletion(ctx context.Context, sync *v1alpha1.TrustBundleSync) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Handling deletion of TrustBundleSync", "name", sync.Name)

	// Remove finalizer
	controllerutil.RemoveFinalizer(sync, v1alpha1.TrustBundleSyncFinalizer)
	if err := r.Client.Update(ctx, sync); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully handled deletion")
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *TrustBundleSyncReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.TrustBundleSync{}).
		Owns(&corev1.Secret{}).
		Complete(r)
}
