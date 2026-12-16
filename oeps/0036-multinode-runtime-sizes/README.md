# OEP-0036 Minimum worker counts for MultiNode runtimes

## Summary

Use the runtime's `worker.size` as both the default and the minimum worker
count for each MultiNode engine or decoder replica. A service can request
more workers or inherit the runtime value.

## Motivation

An accelerator class identifies the hardware on a node. With eight GPUs per
node, a service with one leader and one worker has 16 GPUs per replica. A
runtime that needs one leader and three workers needs 32 GPUs per replica.
Both request the same accelerator class and deployment mode. Today the
selector can match them and the service override replaces the runtime's
worker count. Adding a second replica still leaves each group with 16 GPUs.

## Proposal

Compare the service and runtime worker counts before merging their role
specs. Each replica has one leader, so comparing workers directly gives the
same result as comparing nodes per replica. Repeat the check independently
for each declared MultiNode role.

| Runtime workers | Service workers | Replicas | Result |
| --- | --- | --- | --- |
| 3 | 1 | 1 or 2 | Reject |
| 3 | 3 | 1 | Accept |
| 3 | omitted | 1 | Inherit 3 |
| 1 | 1 or 3 | 1 | Accept |

If the runtime omits `worker.size`, it sets no lower bound. Existing worker
defaults and validation still apply. Other deployment modes keep their
current behavior.

## Design details

- Filter undersized requests before ranking candidates. A lower-priority
  compatible runtime can still win.
- Reject undersized requests for a named runtime, including services that
  omit the model. An advisory model-format warning cannot waive this check.
- For a pinned revision, check the resolved snapshot before merging. The
  live runtime may have a different worker count.

This rule sets no maximum. Runtime authors remain responsible for the
parallelism settings their templates support. Cluster capacity, placement
and model catalog eligibility remain separate concerns.

## Compatibility and rollout

Before upgrading, check for MultiNode services that override a runtime
with fewer workers. These services can fail admission or reconciliation
under the new rule. Set each runtime's worker count to the smallest group
it supports and explicitly request larger groups on services that need
them. Review services that inherit the runtime default before lowering it.
Upgrade independent consumers of the selector as well as the operator.

## Test plan

Check Kimi and GLM with one and three workers. Exercise multiple replicas,
a compatible fallback, omitted sizes, independent decoder checks, named
runtimes and pinned revisions. Verify that other deployment modes are
unchanged.

## Alternatives

Exact equality would exclude larger groups that a runtime supports. A
separate list of allowed sizes could express gaps, but would duplicate
configuration for runtimes that only need a lower bound.
