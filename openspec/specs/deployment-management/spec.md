# deployment-management

## Purpose

TBD: Define controller reconciliation logic for creating, updating, and watching Deployments owned by NginxDeployment CRs, with idempotent behavior.

## Requirements

### Requirement: Controller creates Deployment on CR creation
When an `NginxDeployment` CR is created, the controller SHALL create a Kubernetes Deployment in the same namespace with:
- Name matching the CR name
- Container image from `spec.image`
- Replicas from `spec.replicas`
- Pod template with an `app` label matching the CR name for selection

#### Scenario: Deployment created with correct spec
- **WHEN** an `NginxDeployment` CR is created with `image: nginx:1.25` and `replicas: 3`
- **THEN** a Deployment named `<cr-name>` SHALL exist in the same namespace with container image `nginx:1.25` and `replicas: 3`

### Requirement: Controller updates Deployment on spec change
When the `NginxDeployment` spec changes, the controller SHALL update the owned Deployment to match the new spec (image and/or replicas).

#### Scenario: Replicas scaled up
- **WHEN** a user updates an existing `NginxDeployment` CR changing `replicas` from 3 to 5
- **THEN** the owned Deployment SHALL be updated to have `replicas: 5`
- **AND** the status SHALL eventually reflect 5 ready pod IPs

#### Scenario: Image updated
- **WHEN** a user updates an existing `NginxDeployment` CR changing `image` from `nginx:1.25` to `nginx:1.26`
- **THEN** the owned Deployment SHALL be updated to use image `nginx:1.26`

### Requirement: Owner reference on Deployment
The Deployment created by the controller SHALL have an owner reference pointing to the `NginxDeployment` CR using `controllerutil.SetControllerReference`, enabling automatic garbage collection.

#### Scenario: Deployment has owner reference
- **WHEN** the controller creates a Deployment for an `NginxDeployment` CR
- **THEN** the Deployment SHALL have an `ownerReferences` entry with `controller: true` pointing to the CR

### Requirement: Controller watches owned Deployments
The controller SHALL watch Deployment events using `EnqueueRequestForOwner` so that changes to the owned Deployment (e.g., pod lifecycle events) trigger reconciliation of the parent CR.

#### Scenario: Pod becomes ready triggers reconcile
- **WHEN** a Pod owned by the Deployment transitions to Ready state
- **THEN** the controller SHALL reconcile the parent `NginxDeployment` CR and update its status with the new pod IP

### Requirement: Reconcile is idempotent
The reconciliation loop SHALL be idempotent — running it multiple times against the same CR state SHALL produce the same result without errors or duplicate resources.

#### Scenario: Repeated reconcile does not create duplicates
- **WHEN** the reconcile function is invoked multiple times for the same CR without spec changes
- **THEN** exactly one Deployment SHALL exist (no duplicates created)
- **AND** no conflict errors SHALL be returned