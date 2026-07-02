/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"reflect"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	ldhqiov1alpha1 "ldhq.io/operator/api/v1alpha1"
)

const nginxDeploymentFinalizer = "nginxdeployment.ldhq.io/finalizer"

// +kubebuilder:rbac:groups=ldhq.io.ldhq.io,resources=nginxdeployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ldhq.io.ldhq.io,resources=nginxdeployments/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ldhq.io.ldhq.io,resources=nginxdeployments/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups=core,resources=events,verbs=create;patch

// NginxDeploymentReconciler reconciles a NginxDeployment object
type NginxDeploymentReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// generationOrFinalizerChangedPredicate filters events where neither generation
// nor finalizers changed, preventing infinite reconcile loops from status updates.
type generationOrFinalizerChangedPredicate struct {
	predicate.Funcs
}

func (generationOrFinalizerChangedPredicate) Update(e event.UpdateEvent) bool {
	if e.ObjectNew.GetGeneration() == e.ObjectOld.GetGeneration() &&
		reflect.DeepEqual(e.ObjectNew.GetFinalizers(), e.ObjectOld.GetFinalizers()) {
		return false
	}
	return true
}

// Reconcile implements the reconciliation loop for NginxDeployment.
func (r *NginxDeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	logger.Info("Starting reconciliation", "namespace", req.Namespace, "name", req.Name)

	var nginxDeploy ldhqiov1alpha1.NginxDeployment
	if err := r.Get(ctx, req.NamespacedName, &nginxDeploy); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("NginxDeployment resource not found, ignoring since it must have been deleted")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get NginxDeployment")
		return ctrl.Result{}, err
	}

	if nginxDeploy.Spec.Replicas == nil {
		defaultReplicas := int32(2)
		nginxDeploy.Spec.Replicas = &defaultReplicas
		if err := r.Update(ctx, &nginxDeploy); err != nil {
			logger.Error(err, "Failed to set default replicas")
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	if !nginxDeploy.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, &nginxDeploy)
	}

	if !controllerutil.ContainsFinalizer(&nginxDeploy, nginxDeploymentFinalizer) {
		return r.addFinalizer(ctx, &nginxDeploy)
	}

	if err := r.reconcileDeployment(ctx, &nginxDeploy); err != nil {
		_ = r.updateStatus(ctx, &nginxDeploy, metav1.ConditionFalse, "ReconcileFailed", err.Error())
		return ctrl.Result{}, err
	}

	if err := r.updateStatus(ctx, &nginxDeploy, metav1.ConditionTrue, "DeploymentReady", ""); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *NginxDeploymentReconciler) addFinalizer(ctx context.Context, nginxDeploy *ldhqiov1alpha1.NginxDeployment) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	logger.Info("Adding finalizer", "NginxDeployment", nginxDeploy.Name)
	controllerutil.AddFinalizer(nginxDeploy, nginxDeploymentFinalizer)
	if err := r.Update(ctx, nginxDeploy); err != nil {
		logger.Error(err, "Failed to add finalizer")
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *NginxDeploymentReconciler) handleDeletion(ctx context.Context, nginxDeploy *ldhqiov1alpha1.NginxDeployment) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	if !controllerutil.ContainsFinalizer(nginxDeploy, nginxDeploymentFinalizer) {
		return ctrl.Result{}, nil
	}

	logger.Info("Deleting owned Deployment", "NginxDeployment", nginxDeploy.Name)

	deploy := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{
		Name:      nginxDeploy.Name,
		Namespace: nginxDeploy.Namespace,
	}, deploy)

	if err == nil {
		if err := r.Delete(ctx, deploy); err != nil {
			logger.Error(err, "Failed to delete Deployment")
			return ctrl.Result{}, err
		}
		logger.Info("Deleted Deployment", "name", deploy.Name)
	} else if !apierrors.IsNotFound(err) {
		logger.Error(err, "Failed to get Deployment for deletion")
		return ctrl.Result{}, err
	}

	controllerutil.RemoveFinalizer(nginxDeploy, nginxDeploymentFinalizer)
	if err := r.Update(ctx, nginxDeploy); err != nil {
		logger.Error(err, "Failed to remove finalizer")
		return ctrl.Result{}, err
	}
	logger.Info("Removed finalizer", "NginxDeployment", nginxDeploy.Name)
	return ctrl.Result{}, nil
}

func (r *NginxDeploymentReconciler) reconcileDeployment(ctx context.Context, nginxDeploy *ldhqiov1alpha1.NginxDeployment) error {
	logger := log.FromContext(ctx)

	desired := r.deploymentForNginxDeployment(nginxDeploy)

	var existing appsv1.Deployment
	err := r.Get(ctx, types.NamespacedName{
		Name:      desired.Name,
		Namespace: desired.Namespace,
	}, &existing)

	if err != nil && apierrors.IsNotFound(err) {
		logger.Info("Creating Deployment", "name", desired.Name, "namespace", desired.Namespace)
		if err := r.Create(ctx, desired); err != nil {
			logger.Error(err, "Failed to create Deployment")
			return err
		}
		logger.Info("Created Deployment", "name", desired.Name)
		return nil
	} else if err != nil {
		logger.Error(err, "Failed to get Deployment")
		return err
	}

	needsUpdate := false
	if existing.Spec.Replicas == nil || *existing.Spec.Replicas != *desired.Spec.Replicas {
		existing.Spec.Replicas = desired.Spec.Replicas
		needsUpdate = true
	}
	if len(existing.Spec.Template.Spec.Containers) > 0 &&
		existing.Spec.Template.Spec.Containers[0].Image != desired.Spec.Template.Spec.Containers[0].Image {
		existing.Spec.Template.Spec.Containers[0].Image = desired.Spec.Template.Spec.Containers[0].Image
		needsUpdate = true
	}

	if needsUpdate {
		logger.Info("Updating Deployment", "name", existing.Name)
		if err := r.Update(ctx, &existing); err != nil {
			logger.Error(err, "Failed to update Deployment")
			return err
		}
		logger.Info("Updated Deployment", "name", existing.Name)
	}

	return nil
}

func (r *NginxDeploymentReconciler) deploymentForNginxDeployment(nginxDeploy *ldhqiov1alpha1.NginxDeployment) *appsv1.Deployment {
	lbls := map[string]string{
		"app":                          "nginx",
		"nginxdeployment.ldhq.io/name": nginxDeploy.Name,
	}

	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      nginxDeploy.Name,
			Namespace: nginxDeploy.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: nginxDeploy.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: lbls,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: lbls,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "nginx",
							Image: nginxDeploy.Spec.Image,
						},
					},
				},
			},
		},
	}

	if err := controllerutil.SetControllerReference(nginxDeploy, deploy, r.Scheme); err != nil {
		return deploy
	}

	return deploy
}

func (r *NginxDeploymentReconciler) updateStatus(ctx context.Context, nginxDeploy *ldhqiov1alpha1.NginxDeployment, status metav1.ConditionStatus, reason, message string) error {
	logger := log.FromContext(ctx)

	podIPs, err := r.getReadyPodIPs(ctx, nginxDeploy)
	if err != nil {
		return fmt.Errorf("failed to get ready pod IPs: %w", err)
	}

	if !reflect.DeepEqual(nginxDeploy.Status.ReadyPodIPs, podIPs) {
		nginxDeploy.Status.ReadyPodIPs = podIPs
	}

	condition := metav1.Condition{
		Type:               "Ready",
		Status:             status,
		ObservedGeneration: nginxDeploy.Generation,
		LastTransitionTime: metav1.Now(),
		Reason:             reason,
		Message:            message,
	}

	meta.SetStatusCondition(&nginxDeploy.Status.Conditions, condition)

	if err := r.Status().Update(ctx, nginxDeploy); err != nil {
		logger.Error(err, "Failed to update status")
		return err
	}

	logger.Info("Updated status", "NginxDeployment", nginxDeploy.Name, "readyPodIPs", podIPs)
	return nil
}

func (r *NginxDeploymentReconciler) getReadyPodIPs(ctx context.Context, nginxDeploy *ldhqiov1alpha1.NginxDeployment) ([]string, error) {
	labelSelector := labels.Set{
		"nginxdeployment.ldhq.io/name": nginxDeploy.Name,
	}

	var podList corev1.PodList
	if err := r.List(ctx, &podList, &client.ListOptions{
		Namespace:     nginxDeploy.Namespace,
		LabelSelector: labelSelector.AsSelector(),
	}); err != nil {
		return nil, err
	}

	var ips []string
	for _, pod := range podList.Items {
		if pod.Status.Phase == corev1.PodRunning && pod.Status.PodIP != "" {
			isReady := false
			for _, cond := range pod.Status.Conditions {
				if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
					isReady = true
					break
				}
			}
			if isReady {
				ips = append(ips, pod.Status.PodIP)
			}
		}
	}

	if ips == nil {
		ips = []string{}
	}

	return ips, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *NginxDeploymentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&ldhqiov1alpha1.NginxDeployment{}, builder.WithPredicates(generationOrFinalizerChangedPredicate{})).
		Owns(&appsv1.Deployment{}).
		Named("nginxdeployment").
		Complete(r)
}
