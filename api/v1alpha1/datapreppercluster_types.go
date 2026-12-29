/*
Copyright 2026 Gabia, Inc.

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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DataPrepperClusterSpec defines the desired state of DataPrepperCluster
type DataPrepperClusterSpec struct {
	// classRef is the name of a DataPrepperClass to use as a template.
	// When set, the class provides the default image and resource requirements.
	// Spec fields on DataPrepperCluster override values from the class.
	// +optional
	ClassRef string `json:"classRef,omitempty"`

	// image is the Data Prepper container image. It overrides the referenced class image.
	// If both image and classRef are omitted, the operator uses its bundled default image.
	// +optional
	Image string `json:"image,omitempty"`

	// replicas is the desired number of DataPrepper instances.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	Replicas int32 `json:"replicas"`

	// resources are the compute resource requirements for the DataPrepper container.
	// When set, these override the resources defined on the referenced DataPrepperClass.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// serverConfigMap is the name of a ConfigMap (in the same namespace) holding
	// a single key 'data-prepper-config.yaml'. When set, the operator mounts that
	// key over /usr/share/data-prepper/config/data-prepper-config.yaml via subPath.
	// +optional
	ServerConfigMap string `json:"serverConfigMap,omitempty"`

	// assetsConfigMap is the name of a ConfigMap (in the same namespace) whose
	// entries are mounted into /usr/share/data-prepper/assets/. Use this for
	// index templates and ISM policy JSON files referenced from pipeline YAML.
	// +optional
	AssetsConfigMap string `json:"assetsConfigMap,omitempty"`

	// extraVolumes are additional pod-level volumes (ConfigMap, Secret, etc.)
	// merged with the operator-managed pipelines volume.
	// +optional
	ExtraVolumes []corev1.Volume `json:"extraVolumes,omitempty"`

	// extraVolumeMounts are additional volume mounts for the data-prepper container,
	// merged with the operator-managed pipelines mount.
	// +optional
	ExtraVolumeMounts []corev1.VolumeMount `json:"extraVolumeMounts,omitempty"`

	// extraPorts are additional container ports to expose on the data-prepper container,
	// merged with the operator-managed http (4900) port.
	// +optional
	ExtraPorts []corev1.ContainerPort `json:"extraPorts,omitempty"`

	// envFrom populates environment variables in the data-prepper container from
	// ConfigMaps or Secrets. Use this to inject sink credentials or other values
	// that pipeline YAML references via ${VAR_NAME} substitution.
	// +optional
	EnvFrom []corev1.EnvFromSource `json:"envFrom,omitempty"`

	// podAnnotations are merged into the annotations of every pod generated for
	// this cluster. They override podAnnotations from the referenced
	// DataPrepperClass on key collision. Operator-managed annotations win.
	// +optional
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`

	// metrics configures observability for the cluster.
	// +optional
	Metrics *MetricsSpec `json:"metrics,omitempty"`

	// autoscaling reconciles a HorizontalPodAutoscaler against the cluster's
	// Deployment. When set, spec.replicas is used as the initial replica count
	// only; the HPA owns the running value afterwards.
	// +optional
	Autoscaling *AutoscalingSpec `json:"autoscaling,omitempty"`
}

// AutoscalingSpec configures a HorizontalPodAutoscaler for a DataPrepperCluster.
type AutoscalingSpec struct {
	// minReplicas is the lower bound of replicas the autoscaler may scale to.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	MinReplicas *int32 `json:"minReplicas,omitempty"`

	// maxReplicas is the upper bound of replicas the autoscaler may scale to.
	// +kubebuilder:validation:Minimum=1
	MaxReplicas int32 `json:"maxReplicas"`

	// targetCPUUtilizationPercentage triggers scaling when the average CPU
	// utilization across pods exceeds this percentage.
	// +optional
	// +kubebuilder:default=70
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	TargetCPUUtilizationPercentage *int32 `json:"targetCPUUtilizationPercentage,omitempty"`
}

// MetricsSpec configures observability features for a DataPrepperCluster.
type MetricsSpec struct {
	// serviceMonitor creates a Prometheus Operator ServiceMonitor pointing at
	// the DataPrepper /metrics/prometheus endpoint. Requires the
	// monitoring.coreos.com/v1 ServiceMonitor CRD to be installed in the
	// cluster; when absent, this field is silently ignored.
	// +optional
	ServiceMonitor bool `json:"serviceMonitor,omitempty"`
}

// DataPrepperClusterPhase represents the high-level state of a DataPrepperCluster.
type DataPrepperClusterPhase string

const (
	DataPrepperClusterPhasePending  DataPrepperClusterPhase = "Pending"
	DataPrepperClusterPhaseReady    DataPrepperClusterPhase = "Ready"
	DataPrepperClusterPhaseDegraded DataPrepperClusterPhase = "Degraded"
)

// DataPrepperClusterStatus defines the observed state of DataPrepperCluster.
type DataPrepperClusterStatus struct {
	// phase is the high-level state of the cluster: Pending, Ready, or Degraded.
	// +optional
	Phase DataPrepperClusterPhase `json:"phase,omitempty"`

	// readyReplicas is the number of DataPrepper pods that are ready.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// pipelines is the number of DataPrepperPipeline resources targeting this cluster.
	// +optional
	Pipelines int32 `json:"pipelines,omitempty"`

	// observedGeneration is the most recent generation observed for this DataPrepperCluster.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// conditions represent the current state of the DataPrepperCluster resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Desired",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Pipelines",type=integer,JSONPath=`.status.pipelines`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// DataPrepperCluster is the Schema for the dataprepperclusters API
type DataPrepperCluster struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of DataPrepperCluster
	// +required
	Spec DataPrepperClusterSpec `json:"spec"`

	// status defines the observed state of DataPrepperCluster
	// +optional
	Status DataPrepperClusterStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// DataPrepperClusterList contains a list of DataPrepperCluster
type DataPrepperClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []DataPrepperCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DataPrepperCluster{}, &DataPrepperClusterList{})
}
