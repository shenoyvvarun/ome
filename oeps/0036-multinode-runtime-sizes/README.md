# OEP-0036 Supported node counts for MultiNode runtimes

## Summary

Allow a runtime author to restrict the size of one MultiNode engine or
decoder replica. The same constraint applies during automatic selection,
explicit runtime validation and resolution of a pinned runtime revision.

## Motivation

Two services can request the same model, eight GPUs per node and the same
MultiNode deployment mode. One requests a leader and one worker (16 GPUs).
The other requests a leader and three workers (32 GPUs). A runtime tested
only on four nodes can currently win both selections because the service
can override the runtime's default worker count.

### Goals

- Filter incompatible candidates before scoring so another runtime can win.
- Preserve flexible sizing for existing runtimes.
- Explain the requested and supported sizes when a match fails.

### Non-goals

GPU availability, pod placement and the number of replicas remain separate
scheduling and scaling concerns. This proposal leaves the model catalog and
accelerator class names unchanged.

## Proposal

An author can set `runtime.ome.io/supported-nodes-per-replica` alongside
`ome.io/deploymentMode: MultiNode` in `spec.engineConfig.annotations` or
`spec.decoderConfig.annotations`. A value of `"4"` allows exactly four nodes.
A value of `"2,4"` allows two or four. Each role has its own constraint.

## Design details

1. Runtime admission checks the list of positive node counts and any
   declared default. A runtime may leave the size for the service to supply.
2. For each active role, take the service's explicit `worker.size` or inherit
   the runtime value. A constrained role needs a known size at selection
   time. Check one leader plus that size against the runtime's list.
3. Exclude mismatches from automatic selection. For a named runtime,
   reject the mismatch even when the caller permits model-format warnings.
4. When a service uses a recorded revision, check the resolved snapshot
   before rendering. The current live runtime may have different limits.

### Risks and rollout

Older selectors ignore the annotation. Upgrade the operator and any
independent consumers of the selector before relying on it. Adding a limit
to a live runtime can block updates for existing services with incompatible
sizes. Check those services first. Removing the annotation restores the
previous behavior for live references.

### Test plan

Exercise automatic selection, explicit admission and pinned resolution with
one and three workers. Verify that two two-node replicas still fail a
four-node requirement, that a compatible lower-priority candidate wins,
and that an omitted limit preserves the service's override.

## Alternatives

Treating every default worker count as fixed would break runtimes that
support several sizes. A typed field could provide schema validation, but
would require a CRD upgrade and a way to distinguish runtime constraints
from service overrides in the shared engine and decoder types.
