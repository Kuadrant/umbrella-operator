package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// HTTPRouteManagementPolicy defines how the operator manages the gateway HTTPRoute
// +kubebuilder:validation:Enum=Enabled;Disabled
type HTTPRouteManagementPolicy string

// KeyGenerationPolicy defines whether the operator generates an ECDSA P-256 key pair
// +kubebuilder:validation:Enum=Enabled;Disabled
type KeyGenerationPolicy string

// URLElicitationPolicy controls whether URL-based token elicitation is enabled
// +kubebuilder:validation:Enum=Enabled;Disabled
type URLElicitationPolicy string

const (
	ConditionTypeReady               = "Ready"
	ConditionReasonSuccess           = "ValidMCPGatewayExtension"
	ConditionReasonInvalid           = "InvalidMCPGatewayExtension"
	ConditionReasonDeploymentNotReady = "DeploymentNotReady"

	HTTPRouteManagementEnabled  HTTPRouteManagementPolicy = "Enabled"
	HTTPRouteManagementDisabled HTTPRouteManagementPolicy = "Disabled"

	KeyGenerationEnabled  KeyGenerationPolicy = "Enabled"
	KeyGenerationDisabled KeyGenerationPolicy = "Disabled"

	URLElicitationEnabled  URLElicitationPolicy = "Enabled"
	URLElicitationDisabled URLElicitationPolicy = "Disabled"
)

// MCPGatewayExtensionSpec defines the desired state of MCPGatewayExtension.
type MCPGatewayExtensionSpec struct {
	// +required
	TargetRef MCPGatewayExtensionTargetReference `json:"targetRef,omitzero"`

	// +optional
	PublicHost string `json:"publicHost,omitempty"`

	// +optional
	PrivateHost string `json:"privateHost,omitempty"`

	// +optional
	// +kubebuilder:validation:Minimum=10
	// +kubebuilder:validation:Maximum=7200
	// +default=60
	BackendPingIntervalSeconds *int32 `json:"backendPingIntervalSeconds,omitempty"`

	// +optional
	TrustedHeadersKey *TrustedHeadersKey `json:"trustedHeadersKey,omitempty"`

	// +optional
	// +default="Enabled"
	HTTPRouteManagement HTTPRouteManagementPolicy `json:"httpRouteManagement,omitempty"`

	// +optional
	SessionStore *SessionStore `json:"sessionStore,omitempty"`

	// +optional
	// +default="Disabled"
	URLElicitation URLElicitationPolicy `json:"urlElicitation,omitempty"`

	// +optional
	OAuthProtectedResource *OAuthProtectedResource `json:"oauthProtectedResource,omitempty"`
}

type OAuthProtectedResource struct {
	// +required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=10
	// +listType=atomic
	AuthorizationServers []string `json:"authorizationServers,omitempty"`

	// +optional
	// +kubebuilder:validation:MaxLength=253
	ResourceName string `json:"resourceName,omitempty"`

	// +optional
	// +kubebuilder:validation:MaxLength=2048
	Resource string `json:"resource,omitempty"`

	// +optional
	// +kubebuilder:validation:MaxItems=10
	// +listType=atomic
	BearerMethodsSupported []string `json:"bearerMethodsSupported,omitempty"`

	// +optional
	// +kubebuilder:validation:MaxItems=50
	// +listType=atomic
	ScopesSupported []string `json:"scopesSupported,omitempty"`
}

type SessionStore struct {
	// +required
	// +kubebuilder:validation:MinLength=1
	SecretName string `json:"secretName,omitempty"`
}

type TrustedHeadersKey struct {
	// +required
	// +kubebuilder:validation:MinLength=1
	SecretName string `json:"secretName,omitempty"`

	// +optional
	// +default="Disabled"
	Generate KeyGenerationPolicy `json:"generate,omitempty"`
}

// MCPGatewayExtensionStatus defines the observed state of MCPGatewayExtension.
type MCPGatewayExtensionStatus struct {
	// +listType=map
	// +listMapKey=type
	// +patchStrategy=merge
	// +patchMergeKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type" protobuf:"bytes,1,rep,name=conditions"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status",description="Ready status"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// MCPGatewayExtension extends a Gateway API Gateway to handle the Model Context Protocol (MCP).
type MCPGatewayExtension struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// +required
	Spec MCPGatewayExtensionSpec `json:"spec,omitzero"`

	// +optional
	Status MCPGatewayExtensionStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// MCPGatewayExtensionList contains a list of MCPGatewayExtension.
type MCPGatewayExtensionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []MCPGatewayExtension `json:"items"`
}

// MCPGatewayExtensionTargetReference identifies a Gateway listener to extend with MCP protocol support.
type MCPGatewayExtensionTargetReference struct {
	// +optional
	// +default="gateway.networking.k8s.io"
	// +kubebuilder:validation:Enum=gateway.networking.k8s.io
	Group string `json:"group,omitempty"`

	// +optional
	// +default="Gateway"
	// +kubebuilder:validation:Enum=Gateway
	Kind string `json:"kind,omitempty"`

	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// +optional
	Namespace string `json:"namespace,omitempty"`

	// +required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	SectionName string `json:"sectionName,omitempty"`
}

func init() {
	SchemeBuilder.Register(&MCPGatewayExtension{}, &MCPGatewayExtensionList{})
}

// SetReadyCondition sets the Ready condition on the MCPGatewayExtension status.
func (m *MCPGatewayExtension) SetReadyCondition(status metav1.ConditionStatus, reason, message string) {
	meta.SetStatusCondition(&m.Status.Conditions, metav1.Condition{
		Type:               ConditionTypeReady,
		Status:             status,
		ObservedGeneration: m.Generation,
		Reason:             reason,
		Message:            message,
	})
}
