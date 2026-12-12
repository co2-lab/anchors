<!-- @anchors
  code: RDCNR
  updated_at: 2026-12-12
  layer: config
-->
# RoadmapConfig — releases, milestones, the calendar and the forecast's window

> **Code**: `RDCNR`

## Overview

`roadmap:` is what the roadmap (RDMPO) reads beyond the plans. Every field is optional; a project
with none still has a roadmap, made of its plans, phases and progress.

```yaml
roadmap:
  releases:
    - name: v2
      target: 2027-Q1
  milestones:
    - name: beta
      date: 2027-02-01
      release: v2
  calendar:
    workdays: [mon, tue, wed, thu, fri]
    blocked:
      - from: 2026-12-24
        to: 2027-01-02
        label: holidays
  forecast_weeks: 6
```

A roadmap date is as precise as it is known: a day (2027-03-15), a month (2027-03), a quarter
(2027-Q1), a half (2027-H1) or a year (2027).

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a date | a day, month, quarter, half or year | anything else | this unit, refusing the file |
| a blocked window | two days, the end not before the start | a month, an inverted window | this unit, refusing the file |
| a weekday | mon … sun | anything else | this unit, refusing the file |

## Effects

| Effect | Description |
| --- | --- |
| `RDCNR-B01` | A date's precision is day, month, quarter, half or year, and its last day is the day itself or the last day of its month, quarter, half or year; a text that is none has no precision. (`DatePrecision`, `DateEnd`) |
| `RDCNR-B02` | The forecast reads `forecast_weeks` weeks, 6 when undeclared. (`ForecastWindow`) |
| `RDCNR-B03` | A release or milestone with no name, a release named twice, a date of no precision, a weekday that is none, or a blocked window that is not two days in order refuses the file, naming the field and what it accepts. (`validateRoadmap`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RDCNR-E01` | REF[RDCNR-B03]: a roadmap a reader could not draw refuses the file before any command reads it | — | — |
