# graceful-cleanup

## Purpose

TBD: Define finalizer lifecycle management — adding a finalizer on CR creation, blocking deletion until Deployment cleanup completes, and removing only the controller's own finalizer.

## Requirements

### Requirement: Finalizer is added on CR initialization
The controller SHALL add a finalizer string (e.g., `nginxdeployment.ldhq.io/finalizer`) to the CR during the first reconciliation cycle, before creating the Deployment.

#### Scenario: Finalizer present after first reconcile
- **WHEN** an `NginxDeployment` CR is created and the controller reconciles it for the first time
- **THEN** the CR SHALL have the finalizer `nginxdeployment.ldhq.io/finalizer` in its metadata

### Requirement: Finalizer blocks deletion until cleanup
When an `NginxDeployment` CR is deleted (deletion timestamp is set), the controller SHALL detect the deletion, delete the owned Deployment, remove the finalizer, and then allow the CR to be removed.

#### Scenario: CR deletion triggers Deployment cleanup
- **WHEN** a user deletes an `NginxDeployment` CR
- **THEN** the controller SHALL delete the owned Deployment
- **AND** the finalizer SHALL be removed from the CR
- **AND** the CR, Deployment, and all Pods SHALL be removed from the cluster

#### Scenario: Finalizer prevents premature CR removal
- **WHEN** an `NginxDeployment` CR has a deletion timestamp but the finalizer has not been removed
- **THEN** the CR SHALL NOT be removed from etcd until the controller removes the finalizer

### Requirement: Controller only manages its own finalizer
The controller SHALL only add and remove its own finalizer (`nginxdeployment.ldhq.io/finalizer`) and SHALL ignore any other finalizers present on the CR.

#### Scenario: Other finalizers preserved
- **WHEN** another controller adds a different finalizer to the CR
- **THEN** this controller SHALL NOT interfere with or remove the other finalizer