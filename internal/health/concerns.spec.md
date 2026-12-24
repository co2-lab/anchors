<!-- @anchors
  code: CNHLC
  updated_at: 2026-12-24
  layer: infra
-->
# ConcernsHealth — the doctor tells a project with plans that no concern is declared

> **Code**: `CNHLC`

## Overview

A project that writes plans and declares no `concerns:` has nothing asking its plans about
security, performance or any subject that cuts across them. The doctor says so once, as
information, with the block to declare and the gate that then asks every open plan.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the configuration | any, or none | — | the configuration's load (`CNCRN`) |
| the map | a built graph, or none | — | this unit: with no map nothing is said |

## Effects

| Effect | Description |
| --- | --- |
| `CNHLC-B02` | A project that declares no board flow yields one Info finding `workflow-undeclared`, naming `anchors workflow --yaml` and `anchors guide workflow`; a project that declares one is told nothing. (`checkFlowDeclared`) |
| `CNHLC-B03` | A project whose anchors.yaml declares no `workflow.mode` yields the Info `workflow-mode-undeclared`; one where more than half of its enabled gates — those measuring an ingested report left out — only inform yields the Info `gates-mostly-informing`, counting them; both name `anchors guide setup` and bar nothing. (`checkSetupDecided`) |
| `CNHLC-B04` | With `codes.unique_stem` on and a blocking code-conforms whose divergence does not bar, doctor says it once (Info `unique-stem-informs`): the shared stems are reported and inform, `anchors code fix` rewrites them, and `severity: { divergence: block }` bars the rest. |
| `CNHLC-B01` | A map holding a plan, with no `concerns:` declared, yields one Info finding `concerns-undeclared` showing how to declare them and naming `plan-concerns`; with concerns declared, with no plan or with no map, nothing is said. (`checkConcerns`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CNHLC-E01` | There is no configuration to read. | The setup check yields no finding. | With no configuration there is no mode nor gate to judge undecided. (`checkSetupDecided`) <!-- @resilient: no configuration is not a failure of this check — there is nothing to report on, and nothing to log --> |
