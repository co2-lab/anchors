<!-- @anchors
  code: RCGTR
  updated_at: 2026-11-30
  layer: gate
-->
# Record gates — the decisions confronted with one another and with what cites them

> **Code**: `RCGTR`

## Overview

The records of the project's decisions (DCRCD) are confronted with one another and with the files
that cite them:

- `record-code-unique`: each code declared once.
- `record-shape`: each record has a status the vocabulary knows, and a superseded one its successor.
- `record-cited-exists`: each record a file cites is declared.
- `record-cited-superseded`: no file cites a superseded record — it cites the successor; a record's
  own file may cite the one it supersedes.
- `record-history-kept`: no record a file had at the base — HEAD for a commit, the merge base in CI
  — is gone: a decision is revised or superseded, never erased.
- `decision-realised`: each accepted ADR or decision is cited by a file that is no record, or says
  it is a process one with the no-code mark and its reason; one nothing realises is pending.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a node | one with records, or one citing records | another | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `RCGTR-B01` | Records in shape, each code declared once, each citation of a declared and standing record, and each accepted decision realised by a citing file or a process one pass. (`checkRecordCodeUnique`, `checkRecordShape`, `checkRecordCitedExists`, `checkRecordCitedSuperseded`, `checkDecisionRealised`) |
| `RCGTR-B02` | A record file that keeps every record it had at the base passes, a record revised, superseded or added included. (`checkRecordHistoryKept`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RCGTR-E01` | A code declared twice, a record with no status or one the vocabulary lacks, a superseded one with no successor, a citation of a record no file declares or of a superseded one; an accepted decision nothing realises is pending. | The gate fails or is pending, naming each. | A decision nobody can find, or one replaced and still followed, is the drift between what was decided and what the code does. |
| `RCGTR-E02` | A record the file had at the base and no longer has. | The gate fails, naming it and the base. | An erased decision takes its reasons with it; revising or superseding keeps them. |
