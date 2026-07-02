# custom-resource

## Purpose

TBD: Define the NginxDeployment CRD schema, spec fields with defaults, status subresource, and printer columns for kubectl output.

## Requirements

### Requirement: NginxDeployment CRD schema
The operator SHALL expose a Custom Resource Definition named `NginxDeployment` in API group `ldhq.io` and version `v1alpha1`, scoped to namespaces.

#### Scenario: CRD is registered
- **WHEN** the operator is installed and `make install` is run
- **THEN** a CRD named `nginxdeployments.ldhq.io` SHALL exist in the cluster

### Requirement: Spec fields with defaults
The `NginxDeployment` spec SHALL include:
- `image` (string, optional): container image with tag, defaulting to `nginx:latest` via kubebuilder default marker
- `replicas` (int32, optional): number of replicas, defaulting to `2` via kubebuilder default marker and validated as `Minimum=0`

#### Scenario: CR created without spec fields
- **WHEN** a user creates an `NginxDeployment` CR without specifying `image` or `replicas`
- **THEN** the CR SHALL be stored with `image: nginx:latest` and `replicas: 2` as default values

#### Scenario: Spec validation rejects negative replicas
- **WHEN** a user attempts to create an `NginxDeployment` with `replicas: -1`
- **THEN** the API server SHALL reject the request with a validation error

### Requirement: Status subresource
The `NginxDeployment` SHALL expose a `/status` subresource containing:
- `conditions` (list of `metav1.Condition`): a `Ready` condition type tracking reconciliation state with `observedGeneration`
- `readyPodIPs` ([]string): list of IP addresses from pods in Ready condition

#### Scenario: Status fields are present in schema
- **WHEN** the CRD is installed
- **THEN** the CRD SHALL have `status` as a subresource with `conditions` and `readyPodIPs` fields

### Requirement: Printer columns for kubectl
The CRD SHALL include printer columns so `kubectl get nginxdeployments` shows:
- `Image` column showing `.spec.image`
- `Replicas` column showing `.spec.replicas`
- `Ready` column showing the status of the `Ready` condition

#### Scenario: kubectl get shows columns
- **WHEN** a user runs `kubectl get nginxdeployments`
- **THEN** the output SHALL include `IMAGE`, `REPLICAS`, and `READY` columns