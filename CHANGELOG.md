# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Record user-visible changes under `## [Unreleased]` as part of the pull request that makes
them. The release workflow moves them under a new `## [vX.Y.Z] - YYYY-MM-DD` heading.

## [Unreleased]

### Added

- Descriptions for the queue quota fields shown by `kubectl explain`: the unit of `gpu`, `cpu`
  and `memory`, and what `deserved`, `limit` and `overQuotaWeight` do, including `-1` and the
  default `0`.

## [v0.1.10] - 2026-12-14

### Added

- `GlobalConfig.prometheusRule` — create a PrometheusRule with recording rules for node pool,
  project and department metrics, with labels for a Prometheus `ruleSelector`.

### Changed

- `NodePool.spec.labelValue` must not be empty when set (`minLength: 1`). A node with an
  empty nodepool label is unassigned, so such a pool could never match a node.

## [v0.1.9] - 2026-11-05

### Added

- `QueueConfig.minRuntime` — set `preemptMinRuntime` and `reclaimMinRuntime` on a project's or
  department's queue, overriding the node pool's minimum runtime.

### Changed

- `SchedulingShardConfig.minRuntime` rejects a `preemptMinRuntime` or `reclaimMinRuntime` that is not
  a duration such as `5m` or `2d`, for example `5 minutes` or `-5m`. KAI Scheduler used to ignore such a
  value and fall back to 0s.

## [v0.1.8] - 2026-10-25

### Added

- `DepartmentSpec.parent` — nest a department under another department. A department cannot
  be its own parent.

## [v0.1.7] - 2026-10-19

### Added

- `NodePoolControllerArgs.schedulerNamespace` — write per-shard ServiceMonitors into the
  KAI Scheduler's namespace when it differs from `spec.namespace`.

## [v0.1.6] - 2026-10-15

### Added

- `TimeBasedFairShare.connectionString` and `TimeBasedFairShare.extraParams` — set the
  usage-DB Prometheus address and client parameters (such as custom metric queries) per
  node pool.

## [v0.1.5] - 2026-10-05

### Changed

- Embedded KAI Scheduler types now come from `github.com/kai-scheduler/api` (v0.1.4) instead of
  `github.com/kai-scheduler/KAI-scheduler`. CRD manifests are unchanged; Go consumers must
  import the same types from the api module.

## [v0.1.4] - 2026-10-04

### Added

- `GlobalConfig.allowExternalQueues` — leave Queues that no Project or Department owns,
  and the PodGroups that use them, untouched.

## [v0.1.3] - 2026-09-20

### Added

- `ProjectRoleBinding.bindProjectServiceAccount` — bind the service account of the
  project's own namespace instead of the installation namespace.

## [v0.1.2] - 2026-09-01

### Removed

- The unused `clusterWideSecret`, `clusterWideConfigMap` and `clusterWidePvc` fields from
  `ProjectControllerFeatures`.

## [v0.1.1] - 2026-08-24

### Added

- `KRMConfig` — the cluster-scoped singleton that configures the KRM operator and the
  services it deploys — together with the `NodePoolController`, `ProjectController` and
  `PodGroupAssigner` types nested in its spec, and the generated
  `config/crd/kai.resources_krmconfigs.yaml` manifest.
- `kai/v1alpha1/schedulingshardargs` — the KAI Scheduler CLI flag names used as keys in
  `SchedulingShardConfig.Args`, mirrored here because KAI Scheduler does not export them.

## [v0.1.0] - 2026-08-06

### Added

- Initial release of the `kai.resources/v1alpha1` API types — `Project`, `Department`,
  `NodePool` and `ManagedNodesConfig` — with generated DeepCopy implementations and CRD
  manifests.
