<!-- @anchors
  code: RSRCP
  updated_at: 2026-12-14
  layer: infra
-->
# Resources — the contracts the perspectives share

> **Code**: `RSRCP`

## Overview

Each piece the perspectives share has a contract of its own, versioned on its own, and a
perspective only composes them: the board (`anchors.board/v1`, BRDPS) and the roadmap
(`anchors.roadmap/v1`, RDMPO) today, and any perspective that appears later, with no new contract
to share what already exists.

| Contract | Resource |
| --- | --- |
| `anchors.plan/v1` | a plan: code, path, title, `needs`, and its dates |
| `anchors.phase/v1` | a phase: code, plan, title, `dependsOn`, and its dates |
| `anchors.task/v1` | a task of the progress: weight, estimate, unplanned, state, started and done days |
| `anchors.ticket/v1` | a card of the board |
| `anchors.dependency/v1` | `{from, to, type: FS/SS/FF/SF, lagDays}` |
| `anchors.release/v1` | a release: name, start, target, shipped, its plans |
| `anchors.milestone/v1` | a milestone: name, date, release, kind |
| `anchors.calendar/v1` | the working weekdays and the blocked windows |
| `anchors.forecast/v1` | the inputs of a forecast and the linear one |
| `anchors.date/v1` | a date as precise as it is known: a day, month, quarter, half or year |
| `anchors.workflow/v1` | a board's flow: columns by id and name, their roles, the moves and what they require (FLWCF) |

The resources keep the shape the board already had — camelCase, the same identifiers —, so the
board is a composition of them with nothing changed for its readers. A resource grows by optional
fields; only a change that breaks a reader gives it a new version. A document names, in
`contracts`, every resource it carries and its version: what a reader gates on.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a resource | the fields its contract declares | — | the perspective that builds it |

## Effects

| Effect | Description |
| --- | --- |
| `RSRCP-B01` | The board names the resources it carries — plan, phase, ticket, date, workflow, each at v1 — in `contracts`, and carries its flows once, under `workflows`. (`BoardContracts`) |
| `RSRCP-B03` | Every resource contract and both perspectives have a JSON Schema in `protocols/`, named `<contract>.<version>.schema.json`, whose properties are the fields the resource writes. |
| `RSRCP-B02` | A plan or phase with no date writes exactly the fields the board wrote before; its dates, baseline, slip, actual dates and work are written only when known. (`Dates`) |
