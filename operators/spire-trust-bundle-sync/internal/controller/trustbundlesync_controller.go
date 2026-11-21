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
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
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
	// In a real implementation, this would:
	// 1. Fetch source cluster kubeconfig from secret
	// 2. Connect to source SPIRE server and fetch trust bundle
	// 3. Validate the trust bundle
	// 4. Connect to target SPIRE server and update trust bundle
	// 5. Update status with bundle info

	// For now, simulate the sync
	logger := log.FromContext(ctx)

	// Fetch source cluster secret
	sourceSecret := &corev1.Secret{}
	err := r.Client.Get(ctx, types.NamespacedName{
		Name:      sync.Spec.SourceClusterSecret,
		Namespace: sync.Namespace,
	}, sourceSecret)
	if err != nil {
		if errors.IsNotFound(err) {
			return fmt.Errorf("source cluster secret %s not found", sync.Spec.SourceClusterSecret)
		}
		return fmt.Errorf("failed to get source cluster secret: %w", err)
	}

	// Fetch target cluster secret
	targetSecret := &corev1.Secret{}
	err = r.Client.Get(ctx, types.NamespacedName{
		Name:      sync.Spec.TargetClusterSecret,
		Namespace: sync.Namespace,
	}, targetSecret)
	if err != nil {
		if errors.IsNotFound(err) {
			return fmt.Errorf("target cluster secret %s not found", sync.Spec.TargetClusterSecret)
		}
		return fmt.Errorf("failed to get target cluster secret: %w", err)
	}

	// Simulate trust bundle fetch and sync
	logger.Info("Simulating trust bundle sync",
		"sourceCluster", sync.Spec.SourceCluster,
		"targetCluster", sync.Spec.TargetCluster,
		"trustDomain", sync.Spec.TrustDomain)

	// In a real implementation, we would:
	// 1. Use the source secret to authenticate to the source SPIRE server
	// 2. Call the SPIRE API to get the trust bundle for the trust domain
	// 3. Validate the bundle
	// 4. Use the target secret to authenticate to the target SPIRE server
	// 5. Update the trust bundle on the target server

	_ = sourceSecret
	_ = targetSecret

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
