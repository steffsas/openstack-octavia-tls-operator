# Implementation Considerations

Internal implementation checklist and architecture notes for the OpenStack Octavia TLS Operator.

---

# Core Design Principles

- Reconciliation must be idempotent
- Never mutate external state unnecessarily
- Prefer immutable rotations
- Avoid storing sensitive data outside Secrets
- Handle OpenStack async semantics correctly
- Always support safe rollback

---

# CRD Design

## Required Fields

- source.secretRef
- openstack.cloud.authSecretRef
- openstack.octavia.listeners

---

## Optional Fields

- rotationPolicy
- deletionPolicy
- refreshPolicy
- region
- garbageCollection

---

# Status Design

Must include:

- observedGeneration
- observedFingerprint
- current Barbican container UUID
- listener states
- conditions
- lastSuccessfulSyncTime

---

# Conditions

Recommended:

- Ready
- Progressing
- Degraded
- Authenticated
- SecretValid
- ListenerReady

---

# Secret Handling

## Validate

- Secret exists
- Secret type == kubernetes.io/tls
- tls.crt exists
- tls.key exists
- cert/key match
- certificate parses correctly

---

# Certificate Processing

Need to:

- parse certificate chain
- split leaf/intermediate certs if required
- validate chain ordering
- compute SHA256 fingerprint
- extract:
  - serial number
  - SANs
  - expiration
  - issuer

---

# Barbican Design

## Immutable Rotation

Preferred implementation:

New certificate:
- create new Barbican secrets
- create new Barbican container
- update listener
- preserve old container until successful

---

# Barbican Metadata

Add tags/metadata:

- managed-by
- namespace
- publication-name
- generation
- fingerprint

---

# Ownership Tracking

Track:
- secret UUIDs
- container UUIDs
- previous container UUID

Required for:
- rollback
- garbage collection

---

# Octavia Handling

## Listener Validation

Validate:

- listener exists
- protocol supports TLS
- listener mutable
- listener ACTIVE before update

---

# Async Operations

Octavia operations are asynchronous.

Need polling:

States:
- ACTIVE
- PENDING_UPDATE
- ERROR

Implement:
- timeout
- retry
- rollback

---

# Rollback Design

If listener update fails:

- restore previous container reference
- preserve failed container for debugging
- emit warning event
- set degraded condition

Never delete previous working cert before successful activation.

---

# Drift Detection

Compute and store:

- SHA256 fingerprint
- Secret resourceVersion

Skip reconciliation if unchanged.

---

# Retry Strategy

Transient errors:
- Keystone unavailable
- network timeout
- Octavia API temporary failure

Terminal errors:
- invalid listener UUID
- malformed cert
- auth denied

Use:
- exponential backoff
- jitter
- capped retry duration

---

# Concurrency

Avoid custom locking.

Use:
- controller-runtime reconciliation model
- generation checks
- optimistic reconciliation

Need to ensure:
- no duplicate Barbican objects
- no concurrent listener updates

---

# Finalizers

Required for cleanup semantics.

On deletion:
- remove owned Barbican resources (optional)
- remove status references
- clean up temporary state

---

# Garbage Collection

Need policy for:
- old containers
- orphaned secrets
- failed rotations

Potential strategies:
- retain N versions
- retain by age
- manual cleanup only

---

# Security Considerations

## Never Log

- PEM contents
- private keys
- Keystone credentials
- auth tokens

---

# RBAC

Operator should only require:

- read Secrets
- read/write CRDs
- status updates
- events

Avoid cluster-admin permissions.

---

# Namespace Isolation

Strong recommendation:

Disallow arbitrary cross-namespace Secret references.

If supported:
- require explicit allowlist
- validate namespace ownership

---

# Multi-Tenancy

Need to consider:

- namespace-scoped credentials
- OpenStack project isolation
- credential separation
- quota handling

---

# Metrics

Recommended metrics:

- reconciliation_total
- reconciliation_failures_total
- reconciliation_duration_seconds
- certificate_rotations_total
- rollback_total
- barbican_api_requests_total
- octavia_listener_updates_total

---

# Kubernetes Events

Emit events for:

- synchronization success
- auth failure
- rollback
- invalid certificate
- listener update failure
- garbage collection

---

# Webhook Validation

Recommended validating webhook:

Validate:
- required fields
- UUID formats
- rotation policy enum
- deletion policy enum
- listener uniqueness

---

# Testing Strategy

## Unit Tests

- cert parsing
- fingerprint generation
- reconciliation decisions
- rollback logic

---

# Integration Tests

Mock:
- Keystone
- Barbican
- Octavia

Test:
- successful rotation
- failed listener update
- rollback
- GC behavior

---

# E2E Tests

Deploy:
- cert-manager
- kind cluster
- fake OpenStack APIs

Validate:
- real reconciliation flow
- secret rotation
- listener update

---

# Failure Scenarios

Need explicit testing for:

- Keystone unavailable
- Barbican timeout
- Octavia stuck in PENDING_UPDATE
- invalid TLS secret
- partial listener updates
- operator restart during reconciliation

---

# Scalability

Need to consider:

- large number of listeners
- high certificate churn
- rate limits
- API throttling

Potential mitigations:
- worker queues
- batching
- reconcile deduplication

---

# Future Enhancements

Potential future features:

- mTLS support
- wildcard certificate optimization
- listener selectors
- multiple OpenStack clouds
- Vault integration
- ExternalSecret support
- OTel tracing
- leader election HA
- certificate expiration alerts
- dry-run mode

---

# Suggested Packages

```text
api/v1alpha1
controllers/
internal/openstack/
internal/barbican/
internal/octavia/
internal/certificates/
internal/reconcile/
internal/metrics/
internal/events/
```

---

# Suggested Reconciliation Flow

```text
Reconcile()
  |
  +--> Fetch CR
  |
  +--> Validate spec
  |
  +--> Fetch Secret
  |
  +--> Validate cert
  |
  +--> Compute fingerprint
  |
  +--> Compare status
  |
  +--> Authenticate Keystone
  |
  +--> Validate listeners
  |
  +--> Create Barbican resources
  |
  +--> Update listeners
  |
  +--> Wait ACTIVE
  |
  +--> Update status
  |
  +--> GC old resources
```

---

# Important Rule

The operator should always behave safely during:
- retries
- crashes
- restarts
- partial failures
- network partitions

Never assume reconciliation completes atomically.