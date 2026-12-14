<!-- @anchors
  code: WRCMA
  updated_at: 2026-12-14
  layer: comando
-->
# WorkflowCommand — `anchors workflow`

> **Code**: `WRCMA`

## Overview

`anchors workflow` prints the board's flows (FLWSO): each column by id and name with its roles,
each move with who may make it and what it requires. `--json` writes them in
`anchors.workflow/v1`; `--yaml` writes them as the block to paste under `workflow:` in
anchors.yaml — how a project makes Anchors' own flow its own.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project | a configuration, or none | a broken one | this unit: refused naming the cause (`WRCMA-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `WRCMA-B01` | It prints each flow with its columns' roles and its moves' who and requirements, and, when the project declares none, that the flow is Anchors' own and how to make it the project's. (`printFlows`, `columnRoles`, `requirementText`) |
| `WRCMA-B02` | `--json` writes the flows in `anchors.workflow/v1`, saying whether the project declared them. (`newWorkflowCmd`) |
| `WRCMA-B03` | `--yaml` writes the flows as a `flows:` block that, pasted under `workflow:`, loads as the project's declared flows. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `WRCMA-E01` | The root cannot be resolved or the configuration does not load. | The command fails naming the cause. | A flow printed from a configuration Anchors cannot read would be Anchors' own, and look like the project's. |
