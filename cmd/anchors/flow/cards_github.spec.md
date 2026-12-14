<!-- @anchors
  code: CRGTC
  updated_at: 2026-12-14
  layer: comando
-->
# CardsOnGitHub — the flow in github mode: moves by labels, and the guard

> **Code**: `CRGTC`

## Overview

In github mode the forge holds the board: a card is an issue, its column the `anchors:<id>` label
of one of its flow's columns, and a card resolved as done is a closed issue. `anchors move`
checks a move against the flow as anywhere (FLMVE) and makes it by the issue's labels.
`anchors workflow-guard`, run by the seeded anchors-guard pipeline on every label a person adds,
undoes a column label the declared flow has no move to — the label comes off, the column it left
goes back, and the issue is told why.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the issue | a number the repository has | one it does not | this unit: refused with what `gh` answered (`CRGTC-E01`) |
| the label | any label | — | this unit: a label of no column is left as it is |

## Effects

| Effect | Description |
| --- | --- |
| `CRGTC-B01` | An issue's column is the column label it carries, a closed issue the flow's column resolving a card as done, else the initial column. (`issueColumn`, `ghIssue`) |
| `CRGTC-B02` | A move the flow allows takes the old column's label off and puts the new one on, closes the issue when the new column is final, and is recorded as an event; the WIP of a column is counted over the open issues carrying its label. (`transitionOnGitHub`) |
| `CRGTC-B03` | A move the flow refuses changes no label and says why. |
| `CRGTC-B04` | With flows declared, a column label put on an issue in another column with no move to it comes off, the column it left goes back on, and the issue is told why and which moves leave from there; the column it left is the other column label it carries, else the last column label its events took off. A label of no column, a card entering the flow, or a project with no declared flow is left as it is. (`guardLabel`, `lastLeft`, `newWorkflowGuardCmd`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CRGTC-E01` | The issue cannot be read or its labels cannot be changed, or the guard runs outside github mode. | The command fails with what `gh` answered, or saying it runs in github mode. | A move recorded nowhere would look made. |
