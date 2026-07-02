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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// NginxDeploymentSpec defines the desired state of NginxDeployment
type NginxDeploymentSpec struct {
	// +kubebuilder:default="nginx:latest"
	Image string `json:"image,omitempty"`

	// +kubebuilder:default=2
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`
}

// NginxDeploymentStatus defines the observed state of NginxDeployment.
type NginxDeploymentStatus struct {
	// conditions represent the current state of the NginxDeployment resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Ready": the resource is fully functional
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +patchStrategy=merge
	// +patchMergeKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`

	// readyPodIPs contains the IP addresses of all pods in Ready condition.
	// +optional
	ReadyPodIPs []string `json:"readyPodIPs,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="Image",type="string",JSONPath=".spec.image"
// +kubebuilder:printcolumn:name="Replicas",type="integer",JSONPath=".spec.replicas"
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"

// NginxDeployment is the Schema for the nginxdeployments API
type NginxDeployment struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of NginxDeployment
	// +required
	Spec NginxDeploymentSpec `json:"spec"`

	// status defines the observed state of NginxDeployment
	// +optional
	Status NginxDeploymentStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// NginxDeploymentList contains a list of NginxDeployment
type NginxDeploymentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []NginxDeployment `json:"items"`
}

func init() {
	SchemeBuilder.Register(&NginxDeployment{}, &NginxDeploymentList{})
}
