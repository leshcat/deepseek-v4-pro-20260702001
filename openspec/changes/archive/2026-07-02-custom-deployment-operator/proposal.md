## Why

Users currently need to write full Deployment manifests with labels, selectors, and pod templates to deploy nginx. This operator simplifies deployment by allowing users to create a lightweight Custom Resource specifying only an image and replica count — removing boilerplate and reducing the chance of misconfiguration.

## What Changes

- Introduce a new CRD `NginxDeployment` under `ldhq.io/v1alpha1` with `spec.image` (default: `nginx:latest`) and `spec.replicas` (default: `2`)
- Implement a controller that creates and manages a Kubernetes Deployment owned by the CR via owner reference
- Expose a status subresource with `metav1.Condition` (Ready condition) and a list of ready pod IPs
- Add a finalizer on the CR for graceful cleanup of the Deployment when the CR is deleted
- Create/update a sample CR file in `config/samples/` for testing
- Structured logging following Kubernetes logging conventions (capital letter, no final period, past tense, object types specified)

## Capabilities

### New Capabilities

- `custom-resource`: CRD schema definition for `NginxDeployment` with `spec.image`, `spec.replicas`, and status fields including conditions and pod IPs
- `deployment-management`: Controller reconciliation that creates, updates, and deletes a Kubernetes Deployment owned by the CR, with owner reference for garbage collection
- `status-reporting`: Status subresource with `Ready` condition (tracking `observedGeneration`) and a dynamic list of ready pod IPs, updated each reconciliation
- `graceful-cleanup`: Finalizer on the CR that ensures the owned Deployment and its Pods are cleaned up before the CR is removed from etcd

### Modified Capabilities

<!-- No existing capabilities to modify -->

## Impact

- New files: `api/v1alpha1/nginxdeployment_types.go`, `internal/controller/nginxdeployment_controller.go`
- New/modified files: `config/samples/ldhq.io_v1alpha1_nginxdeployment.yaml` (sample CR)
- Regenerated files: `config/crd/bases/`, `config/rbac/role.yaml`, `zz_generated.*.go`
- Dependencies: kubebuilder v4.14.0, controller-runtime, existing `ldhq.io/operator` module