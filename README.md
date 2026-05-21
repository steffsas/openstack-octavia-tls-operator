# OpenStack Octavia TLS Operator

A Kubernetes operator that integrates cert-manager-managed TLS certificates with OpenStack Barbican and OpenStack Octavia to automate TLS certificate publication, rotation, and lifecycle management for OpenStack load balancers.

The operator watches Kubernetes TLS Secrets, synchronizes certificate material into Barbican secret containers, and updates Octavia listeners for automated TLS termination.

---

# Features

- Automatic TLS certificate synchronization from Kubernetes Secrets
- Integration with cert-manager certificate rotation
- Automatic Barbican secret + container management
- Automatic Octavia listener TLS updates
- Immutable certificate rotation support
- Rollback support on listener update failures
- Multi-listener support
- Kubernetes-native declarative API

---

# Architecture

```text
cert-manager
    |
    v
Kubernetes TLS Secret
    |
    v
OpenStack Octavia TLS Operator
    |
    +--> Keystone Authentication
    |
    +--> Barbican Secret + Container Management
    |
    +--> Octavia Listener Updates
```

---

# Motivation

Managing TLS certificates for OpenStack Octavia load balancers manually is operationally expensive and error-prone.

This operator enables:
- automated certificate rotation
- declarative infrastructure management
- Kubernetes-native TLS workflows
- integration with cert-manager
- safer certificate lifecycle handling

---

# Custom Resource

## TLSPublication

Example:

```yaml
apiVersion: sync.openstackedge.io/v1
kind: OctaviaTLSPublication
metadata:
  name: public-api
spec:
  tls:
    secretRef:
      name: public-api-tls
      namespace: ingress-system
  openstack:
    cloud:
      authSecretRef:
        name: openstack-credentials
        namespace: infrastructure
      region: regionOne
    barbican:
      containerName: public-api
      rotationPolicy: Immutable
    octavia:
      listeners:
        - id: 4a2b7c...
        - id: c8d91f...
  refreshPolicy:
    onSecretChange: true
    periodicResync: 1h
  deletionPolicy: Retain
```

---

# How It Works

The operator continuously reconciles the desired state defined in `TLSPublication`.

## Reconciliation Flow

```text
Watch Secret or TLSPublication
        |
        v
Fetch referenced Secret
        |
        v
Validate certificate + key
        |
        v
Authenticate to Keystone
        |
        v
Validate Octavia listener(s)
        |
        v
Compute certificate fingerprint
        |
        +--> unchanged -> no-op
        |
        v
Create new Barbican secrets/container
        |
        v
Update Octavia listener(s)
        |
        v
Wait for ACTIVE provisioning state
        |
        +--> failure -> rollback
        |
        v
Update status
```

---

# Rotation Strategy

## Immutable Rotation (Recommended)

Each certificate rotation creates:
- new Barbican secrets
- new Barbican container

Then:
- Octavia listeners are updated atomically
- old resources may be garbage collected later

Benefits:
- safer rollback
- auditability
- avoids stale cache issues
- minimal downtime risk

---

# Installation

## Requirements

- Kubernetes >= 1.27
- (cert-manager)
- OpenStack:
  - Keystone
  - Barbican
  - Octavia

---

## Install CRDs

```bash
kubectl apply -f deploy/crds/
```

---

## Deploy Operator

```bash
kubectl apply -f deploy/operator.yaml
```

---

# OpenStack Credentials

Create a Kubernetes Secret containing Keystone credentials.

Example:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: openstack-credentials
  namespace: infrastructure
type: Opaque
stringData:
  authUrl: https://keystone.example.com:5000/v3
  username: example
  password: supersecret
  projectName: production
  userDomainName: Default
  projectDomainName: Default
```

## Recommended

Prefer Keystone Application Credentials over username/password authentication.

---

# cert-manager Example

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: public-api
spec:
  secretName: public-api-tls
  dnsNames:
    - api.example.com
  issuerRef:
    name: letsencrypt
    kind: ClusterIssuer
```

---

# Status Conditions

The operator exposes reconciliation state through Kubernetes conditions.

Example:

```yaml
status:
  conditions:
    - type: Ready
      status: "True"
      reason: Synchronized
    - type: Authenticated
      status: "True"
    - type: ListenerReady
      status: "True"
```

---

# Security Considerations

- TLS private keys are never stored in CRDs
- Sensitive values are redacted from logs
- Operator requires only minimal Kubernetes RBAC
- Namespace isolation should be enforced
- Cross-namespace Secret references should be disabled unless explicitly allowed

---

# Failure Handling

The operator distinguishes:
- transient errors
- terminal configuration errors

Transient failures use:
- exponential backoff
- retry with jitter

Rollback is attempted automatically if listener updates fail.

---

# Deletion Policies

## Retain (Default)

Leaves Barbican resources intact.

## Delete

Deletes Barbican resources created and owned by the operator.

---

# Roadmap

- [ ] Helm chart
- [ ] Multiple OpenStack cloud support
- [ ] Garbage collection controller
- [ ] mTLS support
- [ ] Listener selector support
- [ ] OpenTelemetry tracing
- [ ] Vault integration
- [ ] External Secret support
- [ ] Prometheus metrics support
- [ ] Multi-tenant capable design

---

# Development

## Run Locally

```bash
make install
make run
```

---

## Generate CRDs

```bash
make manifests
```

---

## Run Tests

```bash
make test
```

---

# Design Principles

- Declarative API design
- Idempotent reconciliation
- Safe certificate rotation
- Operational transparency
- Kubernetes-native patterns
- Minimal privilege security model

---

# Contributing

Contributions are welcome.

Please:
- open issues before major changes
- include tests
- follow Kubernetes controller-runtime conventions
- ensure reconciliation remains idempotent

---

# License

Apache-2.0