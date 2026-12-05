<!-- @anchors
  code: MSGTR
  updated_at: 2026-12-05
  layer: gate
-->
# Measure gates — requirements evidenced and accepted, triggers, decision values

> **Code**: `MSGTR`

## Overview

The measures, triggers and decision values of the records (MSRSE) are confronted with their
reports, their scenarios and the code:

- `requirement-evidenced`: each record the layer's `measured:` pattern matches carries a measure,
  and each measure's report is there, newer than the last change of the files that realise the
  record, and meets its target.
- `requirement-accepted`: each record the layer's `accepted:` pattern matches is cited by a feature
  of the map.
- `trigger-fired`: a measurable trigger whose condition holds sends its record to be revisited.
- `trigger-judged`: a judgment; the judge reads each judged trigger against the project.
- `decision-parameter`: each value the code marks with `@param` is the value its record says, and
  the one the marked line, or the next, holds — tuning the number and forgetting the record is the
  drift it catches, with no judge.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a node | one with records, measures, triggers or decision marks | another | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `MSGTR-B01` | A measure whose report is there, newer than the last commit of the files citing its record — the report's own commit when it is tracked, else when it was written —, and meeting its target passes. (`checkRequirementEvidenced`, `confrontMeasure`) |
| `MSGTR-B02` | Every record the layer says is accepted by a scenario is cited by a feature of the map, or the gate is pending naming it. (`checkRequirementAccepted`) |
| `MSGTR-B03` | A measurable trigger whose condition holds is pending, its record to revisit; none holding passes; judged and never triggers are not measured, and a file with none is skipped. (`checkTriggerFired`) |
| `MSGTR-B04` | A value the code marks is the record's — its row, or its whole document — and the one the marked line, its mark left out, or the next line with something on it holds. (`checkDecisionParameter`) |
| `MSGTR-B05` | `trigger-judged` is a judgment on the ADRs and decisions whose question reads each judged trigger against the project, a `never` one not asked. |
| `MSGTR-B06` | A measure within its limit past its `fail_at=` fails, and past its `warn_at=` diverges — informing, the limit not yet reached —, each naming the value, how much of the limit it takes and the threshold; the record's verdict is the worst of its measures, a divergence above a pass. (`confrontMeasure`, `worst`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MSGTR-E01` | A measured record with no measure, or a report missing or older than what realises the record; a report that misses the target. | Pending naming each; the miss fails, with the value read. | A requirement whose evidence is gone or old is not evidenced; one that misses is not met. |
| `MSGTR-E02` | A trigger that does not read, or a report without its field. | The gate fails naming it. | A trigger that cannot be read never fires. |
| `MSGTR-E03` | A marked value the record does not say, or the marked line and the next do not hold; a mark naming a record no map declares. | Diverges naming each; the record missing fails. | The number tuned and the record forgotten is how a decision drifts silently. |
