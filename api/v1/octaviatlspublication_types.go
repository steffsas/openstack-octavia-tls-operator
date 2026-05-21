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

package v1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OctaviaTLSPublicationSpec defines the desired state of OctaviaTLSPublication
type OctaviaTLSPublicationSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// TLS is a reference to the secret containing the TLS certificate and key information.
	TLS TLS `json:"tls"`

	// openstack contains the OpenStack configuration necessary for the operator to interact with OpenStack services.
	Openstack Openstack `json:"openstack"`

	// RefreshPolicy defines the conditions under which the operator should refresh the TLS information from OpenStack.
	RefreshPolicy *RefreshPolicy `json:"refreshPolicy,omitempty"`

	// DeletionPolicy defines the behavior of the operator when the OctaviaTLSPublication resource is deleted.
	DeletionPolicy *DeletionPolicy `json:"deletionPolicy,omitempty"`
}

type TLS struct {
	// SecretRef is a reference to the Kubernetes Secret that contains the TLS certificate and key information.
	SecretRef corev1.LocalObjectReference `json:"secretRef"`
}

type Openstack struct {
	// Cloud contains the OpenStack authentication and connection information.
	Cloud OpenstackCloud `json:"cloud"`
	// Barbican contains the configuration for integrating with OpenStack Barbican for TLS secret management.
	Barbican OpenstackBarbican `json:"barbican"`
	// Octavia contains the configuration for integrating with OpenStack Octavia for TLS certificate management.
	Octavia OpenstackOctavia `json:"octavia"`
}

type OpenstackCloud struct {
	// AuthSecretRef is a reference to the Kubernetes Secret that contains the OpenStack authentication information.
	AuthSecretRef corev1.LocalObjectReference `json:"authSecretRef"`
	// Region is the OpenStack region to which the operator should connect.
	Region string `json:"region"`
}

type OpenstackBarbican struct {
	// SecretContainerName is the name of the secret container in Barbican.
	SecretContainerName string `json:"secretContainerName"`
	// RotationPolicy defines the policy for rotating the TLS secrets in Barbican.
	// Valid values are:
	// - "Rotate": The operator will create a new secret container in Barbican whenever the referenced Kubernetes Secret changes, and will not modify existing secret containers.
	// - "InPlace": The operator will swap the internal secret references inside the existing secret container in Barbican whenever the referenced Kubernetes Secret changes, without creating new secret containers.
	// +kubebuilder:validation:Enum=Rotate;InPlace
	RotationPolicy RotationPolicy `json:"rotationPolicy"`
}

type RotationPolicy string

const (
	RotationPolicyRotate  RotationPolicy = "Rotate"
	RotationPolicyInPlace RotationPolicy = "InPlace"
)

type OpenstackOctavia struct {
	// Listeners is a list of OpenStack Octavia listeners that should be associated with the TLS certificate managed by this operator.
	Listeners []OpenstackOctaviaListener `json:"listeners"`
}

type OpenstackOctaviaListener struct {
	// Name is the name of the OpenStack Octavia listener to which the TLS certificate should be associated.
	Name string `json:"name"`
	// ID is the unique identifier of the OpenStack Octavia listener to which the TLS certificate should be associated.
	ID string `json:"id"`
}

type RefreshPolicy struct {
	// OnSecretChange specifies whether the operator should refresh the TLS information from OpenStack whenever the referenced Kubernetes Secret changes.
	OnSecretChange bool `json:"onSecretChange,omitempty"`
	// PeriodicSync specifies the duration for periodic synchronization of TLS information from OpenStack, even if there are no changes to the referenced Kubernetes Secret. This can help ensure that the TLS information remains up-to-date in case of external changes in OpenStack.
	PeriodicSync *metav1.Duration `json:"periodicResync,omitempty"`
}

type DeletionPolicy struct {
	// OnDelete specifies the behavior when the OctaviaTLSPublication resource is deleted.
	// Valid values are:
	// - "Delete": The operator will delete the associated TLS resources in OpenStack when the OctaviaTLSPublication resource is deleted.
	// - "Retain": The operator will retain the associated TLS resources in OpenStack when the OctaviaTLSPublication resource is deleted.
	// +kubebuilder:validation:Enum=Delete;Retain
	OnDelete string `json:"onDelete,omitempty"`
}

// OctaviaTLSPublicationStatus defines the observed state of OctaviaTLSPublication.
//
// This status represents the last known reconciliation state as observed by the controller.
// It is continuously updated during reconciliation and may lag behind spec changes.
type OctaviaTLSPublicationStatus struct {
	// Conditions represent the latest available observations of the resource state.
	//
	// Each condition represents a specific aspect of reconciliation (e.g. Secret validity,
	// authentication, Barbican sync, or Octavia listener updates).
	//
	// Conditions follow the standard Kubernetes condition model:
	//   - type: stable identifier of the condition
	//   - status: True, False, or Unknown
	//   - reason: machine-readable short string
	//   - message: human-readable explanation
	//
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ObservedGeneration is the most recent generation of the spec that has been fully processed
	// by the controller.
	//
	// It is set only after a successful reconciliation loop.
	// If ObservedGeneration < metadata.generation, the controller has pending work to do.
	//
	// This field is used to detect whether the status reflects the latest desired state.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// CurrentRevision describes the certificate currently active in Barbican and referenced
	// by Octavia listeners.
	//
	// This is the authoritative runtime certificate in use by load balancers.
	CurrentRevision *CertificateRevisionStatus `json:"currentRevision,omitempty"`

	// PreviousRevision holds the last successfully active certificate revision.
	//
	// It is retained to enable rollback in case Octavia listener updates fail or degrade.
	PreviousRevision *CertificateRevisionStatus `json:"previousRevision,omitempty"`

	Barbican *BarbicanStatus `json:"barbican,omitempty"`

	Octavia *OctaviaStatus `json:"octavia,omitempty"`

	// LastSuccessfulSyncTime is the last time a full successful reconciliation completed.
	LastSuccessfulSyncTime *metav1.Time `json:"lastSuccessfulSyncTime,omitempty"`

	// LastAttemptedSyncTime is the last time reconciliation was attempted,
	// regardless of success or failure.
	LastAttemptedSyncTime *metav1.Time `json:"lastAttemptedSyncTime,omitempty"`

	// FailureMessage contains the last error encountered during reconciliation.
	//
	// This is a human-readable summary only and should NOT be parsed programmatically.
	// For structured error handling, use Conditions.
	FailureMessage string `json:"failureMessage,omitempty"`
}

// CertificateRevisionStatus represents a single deployed certificate version
// as it exists across Kubernetes, Barbican, and Octavia.
//
// It is immutable once written to status and is used for audit, rollback,
// and drift detection purposes.
type CertificateRevisionStatus struct {

	// Fingerprint is the SHA256 hash of the certificate content.
	//
	// It is used to detect certificate changes and prevent unnecessary rotations.
	Fingerprint string `json:"fingerprint"`

	SerialNumber string `json:"serialNumber,omitempty"`

	NotBefore *metav1.Time `json:"notBefore,omitempty"`

	NotAfter *metav1.Time `json:"notAfter,omitempty"`

	// SecretResourceVersion is the Kubernetes resourceVersion of the source Secret
	// at the time this revision was created.
	//
	// It is used to detect changes in the cert-manager-managed Secret.
	SecretResourceVersion string `json:"secretResourceVersion,omitempty"`

	CreatedAt metav1.Time `json:"createdAt"`

	// BarbicanContainerID is the identifier of the Barbican container storing this certificate revision.
	BarbicanContainerID string `json:"barbicanContainerId"`

	BarbicanSecretIDs []string `json:"barbicanSecretIds"`
}

// BarbicanStatus represents the current state of Barbican resources managed
// by this controller.
//
// It reflects the last successfully applied state in Barbican.
type BarbicanStatus struct {

	// ContainerID is the active Barbican container currently used by Octavia listeners.
	ContainerID string `json:"containerId"`

	// SecretIDs maps Barbican secret types to their corresponding Barbican UUIDs.
	//
	// Example keys:
	//   - certificate
	//   - privateKey
	//   - intermediate
	SecretIDs map[string]string `json:"secretIds,omitempty"`

	Region string `json:"region,omitempty"`

	LastOperation string `json:"lastOperation,omitempty"`

	LastError string `json:"lastError,omitempty"`
}

// OctaviaStatus represents the state of all Octavia listeners managed
// by this TLSPublication.
//
// Each listener entry reflects the last known provisioning state.
type OctaviaStatus struct {
	Listeners []ListenerStatus `json:"listeners,omitempty"`
}

// ListenerStatus represents the TLS configuration state of a single Octavia listener.
//
// It tracks both desired and actual container references to enable drift detection,
// rollback, and debugging of asynchronous updates.
type ListenerStatus struct {

	// ID is the Octavia listener UUID.
	ID string `json:"id"`

	// ProvisioningStatus represents the Octavia provisioning state.
	//
	// Common values:
	//   - ACTIVE
	//   - PENDING_UPDATE
	//   - ERROR
	ProvisioningStatus string `json:"provisioningStatus,omitempty"`

	OperatingStatus string `json:"operatingStatus,omitempty"`

	// CurrentContainerID is the Barbican container currently attached to the listener.
	CurrentContainerID string `json:"currentContainerId"`

	// PreviousContainerID is the last successfully active container before the most recent update.
	// It is used for rollback in case of failure.
	PreviousContainerID string `json:"previousContainerId,omitempty"`

	LastUpdateTime *metav1.Time `json:"lastUpdateTime,omitempty"`

	LastError string `json:"lastError,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// OctaviaTLSPublication is the Schema for the OctaviaTLSPublications API
type OctaviaTLSPublication struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of OctaviaTLSPublication
	// +required
	Spec OctaviaTLSPublicationSpec `json:"spec"`

	// status defines the observed state of OctaviaTLSPublication
	// +optional
	Status OctaviaTLSPublicationStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// OctaviaTLSPublicationList contains a list of OctaviaTLSPublication
type OctaviaTLSPublicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []OctaviaTLSPublication `json:"items"`
}

func init() {
	SchemeBuilder.Register(&OctaviaTLSPublication{}, &OctaviaTLSPublicationList{})
}
