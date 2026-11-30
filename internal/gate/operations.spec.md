<!-- @anchors
  code: OPGTP
  updated_at: 2026-11-30
  layer: gate
-->
# Operations — runbooks for the declared failures, incidents closed by a rule

> **Code**: `OPGTP`

## Overview

What happens in production comes back to the repository as markdown, in layers of their kind: a
runbook (`kind: runbook`) for the failures the specs declare, and an incident record
(`kind: incident`) that names what was seen and the rules or tests added because of it. Their
sections are the project's, required as for any layer (`requires_sections`).

- `runbook-for-failure`: every failure a spec declares (`CODE-E01`) is named by a runbook, when the
  project keeps runbooks.
- `incident-closed`: an incident names a rule of a spec that exists.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the runbooks | the files of the layers of kind `runbook` | none | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `OPGTP-B01` | A spec whose declared failures a runbook names passes; a project with no runbook, or a spec that declares no failure, is skipped. (`checkRunbookForFailure`) |
| `OPGTP-B02` | An incident that names a rule of a spec that exists is closed, naming the rules. (`checkIncidentClosed`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `OPGTP-E01` | A declared failure no runbook names. | The gate fails, naming it. | A failure the team chose to answer by hand, with no runbook, is answered by whoever remembers. |
| `OPGTP-E02` | An incident names no rule of a spec that exists. | The gate fails. | An incident that changed no rule is one that can happen again. |
