// Copyright 2026 NVIDIA CORPORATION
// SPDX-License-Identifier: Apache-2.0

// +kubebuilder:object:generate:=true
package v1alpha1

// QueueResourcesConfig defines resource allocations for GPU, CPU, and Memory
type QueueResourcesConfig struct {
	// GPU resources in fractions (e.g. 0.7 = 70% of a GPU)
	GPU SystemResource `json:"gpu,omitempty"`

	// CPU resources in millicpus (e.g. 1000 = 1 CPU)
	CPU SystemResource `json:"cpu,omitempty"`

	// Memory resources in megabytes (1 MB = 10^6 bytes)
	Memory SystemResource `json:"memory,omitempty"`
}

// SystemResource defines resource limits and quotas
type SystemResource struct {
	// Amount the queue is guaranteed: it can always reclaim up to this from queues that
	// borrowed it. In the resource's unit: GPUs, millicpus or megabytes.
	// -1 means unlimited. 0, the default, guarantees nothing.
	// +optional
	Deserved float64 `json:"deserved"`

	// The queue's share of spare capacity above deserved, relative to its sibling queues:
	// weights 2 and 1 split it two-to-one. Unitless. 0, the default, means the queue never
	// borrows.
	// +optional
	OverQuotaWeight float64 `json:"overQuotaWeight"`

	// Hard ceiling on what the queue may hold, however idle the cluster is. In the
	// resource's unit: GPUs, millicpus or megabytes. -1 means no ceiling. 0, the default,
	// allows nothing, not even the deserved amount.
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
