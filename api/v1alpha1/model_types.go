// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ModelSpec defines the desired state of Model
type ModelSpec struct {
	Replicas             *int32                `json:"replicas,omitempty"`
	Weights              string                `json:"weights"`
	WeightsPullSecretRef *LocalObjectReference `json:"weightsPullSecretRef,omitempty"`
	Engine               Engine                `json:"engine"`
	// ProviderRef references the Provider that runs this Model.
	ProviderRef LocalObjectReference `json:"providerRef"`
}

type LocalObjectReference struct {
	Name string `json:"name"`
}

type Engine struct {
	Image              string                `json:"image"`
	ImagePullSecretRef *LocalObjectReference `json:"imagePullSecretRef,omitempty"`
	Args               []string              `json:"args,omitempty"`
	// Env is appended to the engine container environment.
	// Entries whose name matches a default variable override its value.
	// +listType=map
	// +listMapKey=name
	// +optional
	Env []EnvVar `json:"env,omitempty"`
}

// EnvVar represents an environment variable present in the engine container.
type EnvVar struct {
	// Name is the name of the environment variable.
	// May consist of any printable ASCII characters except '='.
	// +required
	Name string `json:"name"`

	// Value is the value of the environment variable. Variable references $(VAR_NAME) are expanded
	// using the previously defined environment variables in the container. If a variable cannot
	// be resolved, the reference in the input string will be unchanged. Double $$ are reduced
	// to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e.
	// "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)".
	// Escaped references will never be expanded, regardless of whether the variable
	// exists or not.
	// At most one of Value or ValueFrom may be set.
	// Defaults to "".
	// +optional
	Value string `json:"value,omitempty"`

	// ValueFrom references the source of the environment variable value,
	// e.g. a key in a Secret.
	// At most one of Value or ValueFrom may be set.
	// +optional
	ValueFrom *EnvVarSource `json:"valueFrom,omitempty"`
}

// EnvVarSource represents the source of an environment variable value.
type EnvVarSource struct {
	// SecretKeyRef selects a key of a Secret in the same namespace
	// as the Model.
	// +optional
	SecretKeyRef *SecretKeySelector `json:"secretKeyRef,omitempty"`
}

// SecretKeySelector selects a key of a Secret.
type SecretKeySelector struct {
	// Name of the Secret.
	// +required
	Name string `json:"name"`

	// Key of the Secret to select from.
	// +required
	Key string `json:"key"`
}

type ModelPhase string

const (
	ModelPhasePending  ModelPhase = "Pending"
	ModelPhaseRunning  ModelPhase = "Running"
	ModelPhaseInactive ModelPhase = "Inactive"
	ModelPhaseFailed   ModelPhase = "Failed"
)

// ModelStatus defines the observed state of Model.
type ModelStatus struct {
	// Phase denotes the phase the model is currently in.
	Phase ModelPhase `json:"phase,omitempty"`

	// ServiceRef references the service object that exposes
	// the model.
	ServiceRef *LocalObjectReference `json:"serviceRef,omitempty"`

	// Conditions represent the current state of the Model resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Provider",type="string",JSONPath=".spec.providerRef.name"
// +kubebuilder:printcolumn:name="Weights",type="string",JSONPath=".spec.weights"
// +kubebuilder:printcolumn:name="Engine",type="string",JSONPath=".spec.engine.image"
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// Model is the Schema for the models API
type Model struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Model
	// +required
	Spec ModelSpec `json:"spec"`

	// status defines the observed state of Model
	// +optional
	Status ModelStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ModelList contains a list of Model
type ModelList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Model `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Model{}, &ModelList{})
		return nil
	})
}
