package api

import "time"

type NodeStatus string

const (
	NodeReady    NodeStatus = "Ready"
	NodeNotReady NodeStatus = "NotReady"
)

type Node struct {
	Name    string     `json:"name"`
	Address string     `json:"address"`
	Status  NodeStatus `json:"status"`
}

type PodPhase string

const (
	PodPending     PodPhase = "Pending"
	PodScheduled   PodPhase = "Scheduled"
	PodRunning     PodPhase = "Running"
	PodDeleted     PodPhase = "Deleted"
	PodSucceeded   PodPhase = "Succeeded"
	PodFailed      PodPhase = "Failed"
	PodDeleting    PodPhase = "Deleting"
	PodTerminating PodPhase = "Terminating"
)

type Pod struct {
	Name              string     `json:"name"`
	Namespace         string     `json:"namespace"`
	Image             string     `json:"image"`
	NodeName          string     `json:"nodeName,omitempty"`
	Phase             PodPhase   `json:"phase"`
	HostIP            string     `json:"hostIP,omitempty"`
	PodIP             string     `json:"podIP,omitempty"`
	DeletionTimestamp *time.Time `json:"deletionTimestamp,omitempty"`
}
