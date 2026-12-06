<!-- @anchors
  code: BRJSS
  updated_at: 2026-12-06
  layer: comando
-->
# BranchJSON — the branch flow and a pair's verdict, as versioned contracts

> **Code**: `BRJSS`

## Overview

A reader that never opens anchors.yaml — a portal drawing a project's branches — needs the flow
and where each branch sits in it, and the flow's verdict on a pull request. `anchors branch flow
--json` writes the flow as declared with the branches the copy knows placed in it, and `anchors
branch check --head X --base Y --json` the verdict on the pair, each a versioned document in the
envelope the board's protocol uses (BRDPS): the contract's name and version and the time it was
made.

The meaning of a pattern is part of the contract (BFSBR-B03): a glob whose `*` does not cross
`/`, or a regular expression after `re:`, matched whole. A reader may match branches it learns
elsewhere against the declared patterns itself.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the flow | the project's `branch_flow:`, or none | — | the configuration (BFSBR) |
| the known branches | the copy's local branches and remote-tracking refs, as they are | a remote's `HEAD` | this unit: leaves it out |
| the pair | a head and a base branch name | an empty side | this unit: refuses, naming the flags |

## Effects

| Effect | Description |
| --- | --- |
| `BRJSS-B01` | The flow's report names `anchors.branchflow/v1`, the time, whether a flow is declared, that nothing was fetched, and the default branch (`origin/HEAD`); every `merges` entry by base, sorted, with its heads, `protected` and `transitions` in the order written, each pattern with its kind, `glob` or `re`. (`branchFlowReport`, `patternOf`) |
| `BRJSS-B02` | Each known branch, by name, says whether it is local and the remotes that track it, whether it is the default, the entry that rules it as a base with the heads it takes, the entries that take it as a head, the bases it merges into (BFSBR-B04), and the protected patterns that match it. With no flow, every branch is placed in none. (`branchFlowReport`, `listBranches`) |
| `BRJSS-B03` | The pair's verdict names `anchors.branchcheck/v1`, the time, head and base, whether the merge is allowed, the rule — `entry` (the base's entry ruled), `protected` (a protected base no entry rules) or `unguarded` —, the entry and its heads, and the transition's label. (`branchCheckReport`) |
| `BRJSS-B04` | `branch check --json` writes the verdict and exits 0 whether the pair is allowed or not; it confronts the flow only, not the stages, and refuses `--push` or a missing side. `branch flow` without `--json` lists the same for a person. (`newBranchFlowCmd`, `branchFlowText`) |
| `BRJSS-B05` | `anchors.branchflow/v1` carries `propagation`: for each pair `propagate` declares, what the destination lacks of the source, as `anchors.propagation/v1`'s pairs; empty with none declared. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `BRJSS-E01` | REF[BRJSS-B04]: `--json` with `--push`, or with a side missing | the command fails naming what it takes | a push has no pair to judge, and half a pair is no verdict |
