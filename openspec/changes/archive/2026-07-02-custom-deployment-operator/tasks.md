## 1. Scaffold API and Controller

- [x] 1.1 Run `kubebuilder create api --group ldhq.io --version v1alpha1 --kind NginxDeployment --resource --controller` to scaffold CRD types and controller
- [x] 1.2 Verify scaffolded files: `api/v1alpha1/nginxdeployment_types.go`, `internal/controller/nginxdeployment_controller.go`

## 2. Define CRD Types

- [x] 2.1 Add `Spec` fields to `NginxDeploymentSpec`: `Image string` with `+kubebuilder:default="nginx:latest"`, `Replicas int32` with `+kubebuilder:default=2` and `+kubebuilder:validation:Minimum=0`
- [x] 2.2 Add `Status` fields to `NginxDeploymentStatus`: `Conditions []metav1.Condition` with patch strategy markers and `ReadyPodIPs []string`
- [x] 2.3 Add kubebuilder markers on the type: `+kubebuilder:object:root=true`, `+kubebuilder:subresource:status`, `+kubebuilder:resource:scope=Namespaced`
- [x] 2.4 Add printer column markers for `Image`, `Replicas`, and `Ready` condition status
- [x] 2.5 Run `make manifests` and `make generate` to regenerate CRDs, RBAC, and DeepCopy

## 3. Implement Controller

- [x] 3.1 Add RBAC markers for Deployment, Pod, and Event resources (get/list/watch/create/update/delete for Deployments, list/watch for Pods, create/patch for Events)
- [x] 3.2 Add RBAC markers for NginxDeployment status and finalizer subresources
- [x] 3.3 Configure controller SetupWithManager: watch NginxDeployment with `GenerationChangePredicate` (or custom predicate checking generation + finalizers), watch Deployments with `EnqueueRequestForOwner`
- [x] 3.4 Implement reconciliation logic: re-fetch CR, check deletion timestamp for finalizer cleanup, add finalizer if missing, construct desired Deployment, create or update Deployment
- [x] 3.5 Implement `deploymentForNginxDeployment` helper: build Deployment spec with owner reference via `controllerutil.SetControllerReference`, container from spec.image, replicas from spec.replicas, label selector matching CR name
- [x] 3.6 Implement status update: list pods with Deployment's label selector, filter Ready pods, set `status.ReadyPodIPs`, update `Ready` condition with `metav1.ConditionTrue`/`False` and `observedGeneration`
- [x] 3.7 Implement finalizer cleanup: on deletion, delete the owned Deployment, remove finalizer from CR
- [x] 3.8 Add structured logging following K8s conventions throughout the controller
- [x] 3.9 Run `make manifests` to regenerate RBAC from new markers

## 4. Create Sample CR

- [x] 4.1 Create or update `config/samples/ldhq.io_v1alpha1_nginxdeployment.yaml` with default values (image: nginx:latest, replicas: 2)

## 5. Verify

- [x] 5.1 Run `make lint-fix` and fix any issues
- [x] 5.2 Run `make test` and ensure all tests pass
- [x] 5.3 Run `make install` to install CRDs
- [x] 5.4 Run `make run` and verify the operator starts without errors
- [x] 5.5 Deploy sample CR with `kubectl apply -f config/samples/ldhq.io_v1alpha1_nginxdeployment.yaml` and verify Deployment and Pods are created
- [x] 5.6 Test scaling: update replicas to 5, verify status pod IPs grow; scale to 1, verify IPs shrink; scale to 0, verify IPs empty; scale back to 2, verify IPs repopulate
- [x] 5.7 Test deletion: delete the CR and verify Deployment, Pods, and finalizer are all cleaned up
- [x] 5.8 Test concurrent modifications: edit CR while operator is reconciling to verify conflict error handling
- [x] 5.9 Run `make test-e2e` for built-in e2e tests
- [x] 5.10 Stop the operator after all tests pass