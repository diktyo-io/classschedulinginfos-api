package v1alpha1

import (
	schedulingapi "github.com/diktyo-io/classschedulinginfos-api/pkg/apis/scheduling"
	_ "github.com/gogo/protobuf/gogoproto"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Constants for ClassSchedulingInfo
const (
	// classSchedulingInfoLabel is the default label of the ClassSchedulingInfo
	classSchedulingInfoLabel = schedulingapi.GroupName
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:scope=Cluster,shortName=csi

// ClassSchedulingInfo stores per-class node scheduling information for scheduling decisions.
// +protobuf=true
type ClassSchedulingInfo struct {
	metav1.TypeMeta `json:",inline"`

	// Standard object's metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Spec defines the node topology information per class.
	// +optional
	Spec ClassSchedulingInfoSpec `json:"spec,omitempty" protobuf:"bytes,2,opt,name=spec"`

	// Status defines the observed state of ClassSchedulingInfo.
	// +optional
	Status ClassSchedulingInfoStatus `json:"status,omitempty" protobuf:"bytes,3,opt,name=status"`
}

// ClassSchedulingInfoSpec represents the spec of a ClassSchedulingInfo resource.
// At least one of SingleMap or DoubleMap must be present.
// +protobuf=true
type ClassSchedulingInfoSpec struct {
	// ConstrainedClasses lists the "classification:class@scope" keys present in SingleMap.
	// Used as a scheduler index.
	// +optional
	ConstrainedClasses []string `json:"constrainedClasses,omitempty" protobuf:"bytes,1,rep,name=constrainedClasses"`

	// ConstrainedInterClasses lists the "class@scope" keys present at any level in DoubleMap.
	// This is an overapproximation: it includes both primary (outer doublemap key) and secondary
	// (peer/inner) classes. Secondary classes have no outer doublemap entry by design.
	// Used as a scheduler index.
	// +optional
	ConstrainedInterClasses []string `json:"constrainedInterClasses,omitempty" protobuf:"bytes,2,rep,name=constrainedInterClasses"`

	// UnconstrainedClasses lists "classification:class@scope" keys that have been observed but
	// are not covered by any constraint (neither singlemap nor doublemap entry). A pod whose
	// class-keys are all in this set is unconditionally schedulable by ClassScheduling.
	// +optional
	UnconstrainedClasses []string `json:"unconstrainedClasses,omitempty" protobuf:"bytes,5,rep,name=unconstrainedClasses"`

	// SingleMap maps "classification:class@scope" keys to node scheduling topology information.
	// +optional
	SingleMap map[string]TopologyInfo `json:"singlemap,omitempty" protobuf:"bytes,3,rep,name=singlemap"`

	// DoubleMap maps "scope_class@scope" keys to a map of "peer_class@scope" keys to topology info.
	// +optional
	DoubleMap map[string]map[string]TopologyInfo `json:"doublemap,omitempty" protobuf:"bytes,4,rep,name=doublemap"`
}

// TopologyInfo holds node lists describing scheduling preferences for a given class.
// +protobuf=true
type TopologyInfo struct {
	// Scheduled lists nodes where this class is currently scheduled.
	// +required
	Scheduled []string `json:"scheduled" protobuf:"bytes,1,rep,name=scheduled"`

	// Allowed lists nodes where this class may be scheduled.
	// +required
	Allowed []string `json:"allowed" protobuf:"bytes,2,rep,name=allowed"`

	// Denied lists nodes where this class must not be scheduled (inverse of Allowed).
	// +required
	Denied []string `json:"denied" protobuf:"bytes,3,rep,name=denied"`

	// Preferred lists nodes where this class should be scheduled (subset of Allowed).
	// +required
	Preferred []string `json:"preferred" protobuf:"bytes,4,rep,name=preferred"`

	// Discouraged lists nodes where this class should not be scheduled (superset of Denied, inverse of Preferred).
	// +required
	Discouraged []string `json:"discouraged" protobuf:"bytes,5,rep,name=discouraged"`
}

// ClassSchedulingInfoStatus defines the observed state of ClassSchedulingInfo.
// +protobuf=true
type ClassSchedulingInfoStatus struct {
	// Conditions holds the latest available observations of the ClassSchedulingInfo's state.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty" protobuf:"bytes,1,rep,name=conditions"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// ClassSchedulingInfoList is a collection of ClassSchedulingInfo resources.
type ClassSchedulingInfoList struct {
	metav1.TypeMeta `json:",inline"`
	// Standard list metadata.
	// +optional
	metav1.ListMeta `json:"metadata,omitempty"`

	// Items is the list of ClassSchedulingInfo resources.
	Items []ClassSchedulingInfo `json:"items"`
}
