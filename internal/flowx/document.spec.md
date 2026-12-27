<!-- @anchors
  code: FLDCF
  updated_at: 2026-12-27
  layer: apoio
-->
# FlowDocument — the flows as a contract, `anchors.process/v1`

> **Code**: `FLDCF`

## Overview

Whoever shows the work — a board, a canvas of the sessions running — needs the process as
data: the flows, their steps, what each step fits, where each result goes. This unit turns the
flows a project follows (`FLBLF`) into one document, `anchors.process/v1`, that `anchors process show
--json` prints, and the document of one step that `anchors process next <step> --json` prints. A
reader draws from it and never parses the markdown.

The fingerprint lets a reader that kept a position on a step know when the definition under it
changed: the same flows and the same `process:` give the same fingerprint.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the reading | the flows and actions a project follows, with their files and fingerprint | — | `FLBLF` |

## Effects

| Code | Effect |
| --- | --- |
| `FLDCF-B01` | The document names its protocol (`anchors.process/v1`) and the reading's fingerprint, and names the process flow (`PROCS`) when the reading has it. (`Describe`) |
| `FLDCF-B02` | Each flow carries its code, short name, title, path, source (`anchors` for the binary's, `project` for the project's), entry step and steps in written order; each action carries the same, its command and its results with what each suggests. |
| `FLDCF-B03` | Each step says what it fits and whether that is an `action`, a `flow` or `missing` (no file declares it), its slot, and its exits, each with destination and its title, the result that takes it and its title, the condition, and what the result suggests. |
| `FLDCF-B04` | The document maps each action's command to the steps that fit the action, so a reader that saw the command run knows the steps it may be at; an action no step fits is not mapped. (`Commands`) |
| `FLDCF-B05` | The document of one step names the protocol, fingerprint and flow, the step as in B03, and whether it is stuck: no exit and not terminal. A code no flow has gives no document. (`DescribeStep`) The end of a flow another one fits names where the work returns (`returns`), each with the fitting step. |
| `FLDCF-B06` | The fingerprint changes when a flow's content or the project's flows before the plan change, and is the same for the same reading. |
| `FLDCF-B07` | `protocols/anchors.process.v1.schema.json` names every field the documents write, and no other. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| — | — | Describing reads nothing from disk and cannot fail. | The reading already holds what it needs. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
