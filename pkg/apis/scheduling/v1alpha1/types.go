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

// ClassSchedulingInfo stores per-class node scheduling information for a given AppClass classification.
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
// Either SingleMap or DoubleMap must be present.
// +protobuf=true
type ClassSchedulingInfoSpec struct {
	// Classification is the name of the AppClass CR this resource refers to.
	// +required
	Classification string `json:"classification" protobuf:"bytes,1,opt,name=classification"`

	// SingleMap maps class keys of the AppClass CR to node scheduling topology information.
	// Mutually exclusive with DoubleMap.
	// +optional
	SingleMap map[string]TopologyInfo `json:"singlemap,omitempty" protobuf:"bytes,2,rep,name=singlemap"`

	// DoubleMap maps class keys of the AppClass CR to per-peer scheduling topology information.
	// Mutually exclusive with SingleMap.
	// +optional
	DoubleMap map[string]DoubleMapEntry `json:"doublemap,omitempty" protobuf:"bytes,3,rep,name=doublemap"`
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

// DoubleMapEntry holds per-peer topology information for a class key.
// +protobuf=true
type DoubleMapEntry struct {
	// Peers maps peer AppClass classification names to their class-to-topology mappings.
	// +required
	Peers map[string]PeerClassInfo `json:"peers" protobuf:"bytes,1,rep,name=peers"`
}

// PeerClassInfo holds the classification and singlemap for a peer AppClass.
// +protobuf=true
type PeerClassInfo struct {
	// Classification is the peer AppClass CR name.
	// +required
	Classification string `json:"classification" protobuf:"bytes,1,opt,name=classification"`

	// SingleMap maps class keys of the peer AppClass CR to node scheduling topology information.
	// +required
	SingleMap map[string]TopologyInfo `json:"singlemap" protobuf:"bytes,2,rep,name=singlemap"`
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
