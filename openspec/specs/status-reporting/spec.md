# status-reporting

## Purpose

TBD: Define how the controller reports reconciliation status via Ready conditions, readyPodIPs, and GenerationChangePredicate to prevent infinite reconcile loops.

## Requirements

### Requirement: Ready condition tracks reconciliation
The controller SHALL maintain a `Ready` condition of type `metav1.Condition` in the CR status, updated each reconciliation cycle.

#### Scenario: Ready condition set on successful reconcile
- **WHEN** the controller successfully creates or updates the Deployment and all expected pods are ready
- **THEN** the status SHALL contain a `Ready` condition with `status: "True"`, `observedGeneration` matching `.metadata.generation`, and `reason: "DeploymentReady"`

#### Scenario: Ready condition set to False on error
- **WHEN** the controller encounters an error during reconciliation (e.g., Deployment creation fails)
- **THEN** the status SHALL contain a `Ready` condition with `status: "False"`, `reason` indicating the error, and `message` providing details

### Requirement: Ready pod IPs in status
The controller SHALL populate `status.readyPodIPs` with the IP addresses of all pods in the owned Deployment that are in Ready condition, updated every reconciliation.

#### Scenario: Pod IPs reflected in status
- **WHEN** the Deployment has 2 pods with IPs `10.0.0.1` and `10.0.0.2`, both in Ready condition
- **THEN** `status.readyPodIPs` SHALL contain `["10.0.0.1", "10.0.0.2"]`

#### Scenario: Pod IP list updates dynamically
- **WHEN** the Deployment scales from 2 to 5, and all 5 pods become Ready
- **THEN** `status.readyPodIPs` SHALL contain 5 IP addresses

#### Scenario: Zero replicas results in empty IP list
- **WHEN** the Deployment has `replicas: 0`
- **THEN** `status.readyPodIPs` SHALL be an empty list `[]`

### Requirement: Status updates use GenerationChangePredicate
The controller's watch predicate SHALL filter out events where only the status changed (generation unchanged) to prevent infinite reconcile loops from status updates.

#### Scenario: Status-only update does not trigger reconcile
- **WHEN** the controller updates the CR status (which does not increment generation)
- **THEN** this update SHALL NOT trigger a new reconcile cycle for the same CR