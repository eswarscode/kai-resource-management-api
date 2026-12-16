// Copyright 2026 NVIDIA CORPORATION
// SPDX-License-Identifier: Apache-2.0

// +kubebuilder:object:generate:=true
package v1alpha1

// QueueResourcesConfig defines resource allocations for GPU, CPU, and Memory
type QueueResourcesConfig struct {
	// GPU quota for the queue, in GPUs. Fractions are allowed: 0.5 is
	// half a GPU.
	GPU SystemResource `json:"gpu,omitempty"`

	// CPU quota for the queue, in millicpus: 1000 is one CPU.
	CPU SystemResource `json:"cpu,omitempty"`

	// Memory quota for the queue, in megabytes of 10^6 bytes: 1000 is
	// 1 GB.
	Memory SystemResource `json:"memory,omitempty"`
}

// SystemResource defines resource limits and quotas
type SystemResource struct {
	// Amount the queue is guaranteed, in this resource's unit. It can
	// always reclaim it from queues that borrowed it. -1 means
	// unlimited. 0, the default, guarantees none.
	// +optional
	Deserved float64 `json:"deserved"`

	// The queue's share of spare capacity above deserved, relative to
	// its sibling queues: weights 2 and 1 split it two-to-one. 0, the
	// default, means the queue never borrows.
	// +optional
	OverQuotaWeight float64 `json:"overQuotaWeight"`

	// Most the queue may hold, in this resource's unit, however idle
	// the cluster is. -1 means no limit. 0, the default, allows none,
	// not even the deserved amount.
	// +optional
	Limit float64 `json:"limit"`
}

type QueueConfig struct {
	// Queue name
	Name string `json:"name"`

	// Nodepool associated with the queue
	Nodepool string `json:"nodepool"`

	// Queue resources definition
	Resources *QueueResourcesConfig `json:"resources,omitempty"`

	// Queue priority
	Priority *int32 `json:"priority,omitempty"`

	// Minimum runtime of a workload in this queue before it can be preempted or reclaimed.
	// +optional
	MinRuntime *QueueMinRuntime `json:"minRuntime,omitempty"`
}

// QueueMinRuntime sets how long a workload runs before it can be interrupted.
// Values use the node pool's duration format, where d is 24h and w is 7d.
type QueueMinRuntime struct {
	// How long a workload runs before a higher-priority workload may preempt it, such as "5m" or "2d".
	// Unset, the value comes from the parent department's queue, then from the node pool.
	// +optional
	// +kubebuilder:validation:Pattern=`^(0|([0-9]+(\.[0-9]+)?(ns|us|ms|s|m|h|d|w))+)$`
	PreemptMinRuntime *string `json:"preemptMinRuntime,omitempty"`

	// How long a workload runs before another queue may reclaim the quota it borrowed, such as "10m".
	// With KAI Scheduler's default "lca" resolution, a project's value applies only when a sibling
	// project in the same department reclaims; a reclaim from another department uses the
	// department's value. Unset, the value comes from the parent queues, then from the node pool.
	// +optional
	// +kubebuilder:validation:Pattern=`^(0|([0-9]+(\.[0-9]+)?(ns|us|ms|s|m|h|d|w))+)$`
	ReclaimMinRuntime *string `json:"reclaimMinRuntime,omitempty"`
}
