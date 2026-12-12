<!-- @anchors
  code: RDHLT
  updated_at: 2026-12-12
  layer: infra
-->
# RoadmapHealth — the doctor warns of a plan date that is no date

> **Code**: `RDHLT`

## Overview

`anchors roadmap` leaves out a plan's `@start:` or `@target:` that is no roadmap date, so the plan
is drawn with no target its author thinks it has. The doctor says so, naming the plan, the phase
and the precisions a date may have.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the map | a built graph, or none | — | this unit: with no map nothing is said |
| a plan | any text | an unreadable file | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `RDHLT-B01` | A plan's or phase's `@start:` or `@target:` of no precision is a Warn finding `roadmap-date-invalid` naming the plan, the phase and the mark; a valid date says nothing. (`checkRoadmapDates`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RDHLT-E01` | A plan of the map that cannot be read. | It is skipped. <!-- @resilient: an unreadable plan is the map's and the scan's to report; the doctor checks the dates of the plans it can read --> | One unreadable file must not stop the diagnosis. |
