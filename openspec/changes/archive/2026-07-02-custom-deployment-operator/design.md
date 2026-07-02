## Context

This is a greenfield Kubebuilder operator project (bootstrapped with `kubebuilder init --domain ldhq.io --repo ldhq.io/operator`, v4.14.0). No existing APIs or controllers exist. The project uses the standard single-group layout with controller-runtime for reconciliation. The operator will manage nginx deployments through a custom resource, following Kubernetes operator best practices including idempotent reconciliation, status conditions, owner references, and finalizers.

## Goals / Non-Goals

**Goals:**
- Provide a simple CR (`NginxDeployment`) that users create instead of writing Deployment manifests
- Automatically create and manage a Kubernetes Deployment with correct labels, selectors, and pod template
- Report reconciliation status via `metav1.Condition` and expose ready pod IPs in status
- Ensure graceful cleanup via finalizer when the CR is deleted
- Follow Kubebuilder and Kubernetes API conventions throughout

**Non-Goals:**
- Container image building or pushing
- Multi-version API (v1alpha1 only)
- Webhooks (validation webhooks, admission webhooks)
- Horizontal pod autoscaling or other advanced workload features
- Support for images other than nginx (though the CR schema allows any image)
- Conversion webhooks for API versioning

## Decisions

### Decision 1: Use kubebuilder scaffolded controller (not deploy-image plugin)
The `deploy-image` plugin scaffolds a more complex controller with extra patterns. We will use the standard `kubebuilder create api` command with a hand-written controller to keep the implementation focused and minimal, matching the specific requirements in `idea.md`.

**Alternatives considered:**
- `deploy-image` plugin: Scaffolds more code (status conditions, events, finalizers) but would require significant modification to fit exact requirements. Skipped for simplicity and control.

### Decision 2: Deployment ownership via `controllerutil.SetControllerReference`
The Deployment will be owned by the CR using the standard controller-runtime helper. This ensures automatic garbage collection — when the CR is deleted, Kubernetes cascades deletion to the Deployment. Combined with the finalizer (which runs before cascade), we have a clean two-phase deletion process.

**Alternatives considered:**
- Manual label-based selection without owner references: No automatic cleanup, requires manual deletion logic. Rejected as less robust.

### Decision 3: Finalizer approach — add on first reconcile, remove on deletion
Following the Red Hat best practices pattern: the finalizer is added during CR initialization (first reconcile). When the CR is deleted, the controller detects `deletionTimestamp` is set, cleans up the Deployment, then removes the finalizer. This is the standard K8s operator pattern.

**Alternatives considered:**
- No finalizer: Relying solely on owner reference cascade. Simpler but riskier — if the Deployment deletion fails, the CR is removed and the Deployment becomes orphaned. Rejected.

### Decision 4: `GenerationChangePredicate` for watch filtering
To prevent infinite reconcile loops from status updates, the controller watch will use a predicate that filters out events where `metadata.generation` and finalizers have not changed. This follows the Red Hat best practices blog pattern.

**Alternatives considered:**
- `GenerationChangePredicate` (built-in): Only checks generation. Would miss finalizer-only updates. Rejected.
- Custom predicate checking both generation and finalizers: Correct pattern as described in the Red Hat blog. Selected.

### Decision 5: Pod IPs fetched by listing pods with label selector
To populate `status.readyPodIPs`, the controller will list pods matching the Deployment's label selector, filter for Ready condition pods, and extract their IPs. This is done on every reconciliation to ensure status stays current.

**Alternatives considered:**
- Watching Pod events with `EnqueueRequestForOwner`: More complex and would still require pod listing for the IP aggregation. Using Deployment `EnqueueRequestForOwner` is sufficient — pod changes trigger Deployment updates which trigger CR reconciliation.

### Decision 6: Structured logging following Kubernetes conventions
All log messages will start with a capital letter, no trailing period, use past tense, and specify object types. Key-value pairs will provide structured context. Example: `log.Info("Created Deployment", "name", deploy.Name)`.

## Risks / Trade-offs

- **Risk**: Status IP list could grow large with many replicas. **Mitigation**: Replicas are user-controlled and typically small for nginx use cases. If needed later, pagination or summary fields could be added.
- **Risk**: Finalizer removal failure could leave CR stuck in Terminating state. **Mitigation**: Follow the best practice of logging the error and requeuing with exponential backoff. The user can manually remove the finalizer in emergencies.
- **Risk**: Concurrent modifications (e.g., `kubectl edit` while reconciling) cause conflict errors. **Mitigation**: Always re-fetch the CR from the API server before updating (fresh `r.Get`) and return errors to trigger requeue with the latest version.