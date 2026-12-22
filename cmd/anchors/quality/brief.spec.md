<!-- @anchors
  code: BRFIE
  updated_at: 2026-12-22
  layer: comando
-->
# Brief — where a session stands, in a few lines

> **Code**: `BRFIE`

## Overview

An agent starting work on a branch rediscovered, each time, what the project already knew: that
its branch runs two gates and its merge runs a hundred, which branch it merges into, and that the
binary on the machine, the one that wrote the map and the one in the CI are three different
versions. `anchors brief` says it in a few lines, without running anything: the configuration,
the map's header and the local CI notes answer.

It is what a session hook shows at the start, and `--json` gives the same to a tool.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project | a root with or without `anchors.yaml`, a map, CI notes | — | this unit: what is missing is said as unknown |

## Effects

| Effect | Description |
| --- | --- |
| `BRFIE-B01` | The branch is the one the check would take (CGPCH-B103); with a `branch_overrides` entry for it, the brief says the pattern and how many of the declared gates run there, else that all of them do; a detached HEAD is said as such. (`briefOf`, `printBrief`) |
| `BRFIE-B02` | The branches the `branch_flow` merges the branch into are named, with `anchors ready <the first>` as the command that checks it as the merge will. |
| `BRFIE-B03` | The versions are this binary's, the map header's `generated_by`, the project's `min_version` and the CI's — the `anchorsVersion` of the newest CI note along the last 50 first-parent commits, read locally, with its commit; one unknown is said as `?`. When the binary, the map and the CI name more than one release, a dev build left out, the brief warns that the map oscillates and how to align them. (`mapWriter`, `ciVersion`, `versionsDiffer`) |
| `BRFIE-B04` | With `$ANCHORS_SESSION` unset, the brief says to name each agent. |
| `BRFIE-B05` | `--json` writes the same in the contract `anchors.brief/v1`. |
| `BRFIE-B06` | The brief says where the work in this worktree last was — the step of the newest journaled run here, narrowed to the flow the work was in —, after which command, with what result and when, and where to ask what bars and the ways out; with no run, nothing. |

## Errors

none — the brief reads and runs nothing; what it cannot read it says as unknown

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
