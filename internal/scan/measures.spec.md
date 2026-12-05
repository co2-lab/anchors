<!-- @anchors
  code: MSRSE
  updated_at: 2026-12-05
  layer: scan
-->
# Measures, triggers and decision values — what a record is measured by, and where its value lives

> **Code**: `MSRSE`

## Overview

A record (DCRCD) says how it is measured and when it is revisited, and the code says where a value
a decision fixed lives, each by an annotation carrying the record's code. Anchors reads no syntax
of the language and no format of a report beyond the dotted path or the pattern given:

```text
@measure: RNF-02 report=load/k6.json field=metrics.http_reqs.values.rate >= 50
@trigger: D-18 report=load/lag.json field=lag_seconds > 60
@trigger: ADR-0003 judged
@trigger: P-01 never
@param: D-14=100
```

A measure is a target its report must meet. A measurable trigger is a condition that, when it
holds, sends the record to be revisited. A judged trigger is a question for the judge. `never`
says the record is not revisited, so an empty trigger is told from a forgotten one. A `@param`
marks the line, or the line above it, that holds a value a decision fixed.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| an annotation | `@measure:` or `@trigger:` with a code, `report=`, one of `field=` or `pattern=`, a comparison and a number; `judged`; `never` | another | this unit: the annotation reads with its problem |
| a report | JSON for `field=`; any text for `pattern=` | another | this unit: the read fails |

## Effects

| Effect | Description |
| --- | --- |
| `MSRSE-B01` | A measure and a trigger read their record, report, field or pattern, comparison and line; a judged and a never trigger read as such; a quoted value keeps its spaces. (`ExtractMeasures`, `Measure`) |
| `MSRSE-B02` | The value is read from the report by its dotted path — keys and indexes, a number or a numeric string — or by the first group of its pattern, a decimal comma read as a point, and confronted with the target. (`Measure.Value`, `Measure.Holds`) |
| `MSRSE-B03` | A decision's value the code marks is read with its line, and a value is found in a text only as a whole token. (`ExtractParams`, `Param`, `HasValue`) |
| `MSRSE-B04` | A measure of a limit (`<=`, `<`) takes its headroom, `warn_at=` and `fail_at=` in percent of the target (`80%`, the sign optional); a headroom on a trigger, on a comparison that is no limit, out of 0 to 100, or a `warn_at=` not below `fail_at=` is a problem of the annotation. (`Used`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MSRSE-E01` | An annotation with no report, both or neither of field and pattern, no comparison, a target that is no number, or a pattern with no group; a report that is not JSON, lacks the field, or holds no number there. | The annotation reads with its problem; the read fails naming it. | A measure that reads half would pass a target nobody checked. |
