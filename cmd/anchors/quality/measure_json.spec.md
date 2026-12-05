<!-- @anchors
  code: MSJSM
  updated_at: 2026-12-05
  layer: comando
-->
# MeasureJSON — what check and doctor found, as versioned contracts

> **Code**: `MSJSM`

## Overview

An orchestrator that shows a project's health read the text of `anchors check` and `anchors
doctor`, whose wording changes. With `--json`, each writes one versioned document in the envelope
the board's protocol uses (BRDPS): the contract's name and version and the time it was made. Each
has its own schema — `anchors.check/v1` is a measurement of gates over a scope, `anchors.doctor/v1`
a diagnosis of the map and the project —, and neither is the board. The text a person reads goes
to stderr, so stdout holds the document alone; the check's exit code is still 1 when a blocking
gate failed.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the check's profile | the verdicts of a run, aggregated by gate | — | the gate run |
| the doctor's report | the map's size and the findings of the diagnosis | — | the doctor |

## Effects

| Effect | Description |
| --- | --- |
| `MSJSM-B01` | A check's report names `anchors.check/v1`, the time, the scope and whether the blocking gates passed; each gate's verdicts by level, ordered by name; and every verdict that is neither a pass nor indeterminate — its gate, rule, target, verdict, whether it blocks, the waiver that matched and the detail —, ordered by gate and target. (`checkReport`, `verdictName`) |
| `MSJSM-B02` | The doctor's report names `anchors.doctor/v1`, the time, the map's nodes, edges and layers, and every finding with its check, severity, subject and detail; no finding is an empty list. (`doctorReport`) |
| `MSJSM-B03` | `check --json` and `doctor --json` write their report on stdout, and the table, the notes and what a repair says go to stderr. (`writeJSON`) |

## Errors

none — a report holds what the run measured; a check that cannot run fails as it does without
`--json`.
