<!-- @anchors
  code: MTGTM
  updated_at: 2026-11-30
  layer: gate
-->
# Matrix gates — the radar's floor, its table, the method guide's shape, the module's severity

> **Code**: `MTGTM`

## Overview

A radar (DCMTD) is a comparison, not an opinion, only on a floor Anchors always checks
(`matrix-floor`): at least three criteria and two options, a weight on every criterion, every
option scored inside the scale with its evidence, a chosen option that is not vetoed, and a choice
other than the computed winner explained by a recorded adjustment. `radar-rendered` asks the table
a reader sees to be the one the data computes. The method the scores follow is the project's guide
(`modules.architecture.method`), and `matrix-guide-shape` asks it to keep its scale, criteria,
weights and vetoes, in English or Portuguese. A module adopted gradually caps its gates with its
own severity (`modules.<name>.severity`).

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| an ADR | one with a radar block | none | this unit: skipped |
| the guide | the file a module names as its method | another | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `MTGTM-B01` | A radar on the floor — enough criteria and options, every weight, every score in the scale with evidence, the winner chosen or the choice explained by an adjustment with a reason — passes; an ADR with no radar is skipped. (`checkMatrixFloor`, `adjusted`) |
| `MTGTM-B02` | The table between the ADR's markers being the one the radar's data computes passes, and so does the chart a radar names with `svg:` being the one it computes. (`checkRadarRendered`, `RadarSVGPath`, `ADRCode`) |
| `MTGTM-B03` | A module's method guide with headings for its scale, criteria, weights and vetoes, in English or Portuguese, passes; a file that is no module's guide is skipped. (`checkMatrixGuideShape`) |
| `MTGTM-B04` | A module's severity caps what its gates' verdicts do, as a layer's caps its files; a gate of no module is left as it is. (`capByLayer`, `config.ModuleOf`) |
| `MTGTM-B05` | `matrix-fragile`, informative: a winner that moves with every criterion weighed the same, or without the decisive criterion, diverges naming who wins then; a winner that holds passes. (`checkMatrixFragile`) |
| `MTGTM-B06` | `matrix-history`: an accepted decision whose weights or scores changed since the base — HEAD for a commit, the merge base in CI — carries a new revision row with its date and why; unchanged, new, or not accepted, it passes or is free. (`checkMatrixHistory`) |
| `MTGTM-B07` | `matrix-honours-guide`, a judgment: the judge reads the ADR's radar against the module's method guide — the guide the module declares, or the default method the question carries — and fails each weight, criterion or evidence that contradicts it. |
| `MTGTM-B08` | The method guide Anchors ships for the architecture module (`modules/architecture/RADAR_GUIDE.md`, read by URL when the project declares none) keeps its scale, criteria, weights and vetoes. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MTGTM-E01` | Fewer than three criteria or two options, a criterion with no weight, a score out of the scale or with no evidence, no choice, a vetoed choice, or a choice other than the winner with no adjustment. | The gate fails, naming each. | A radar off the floor reads as a comparison and decides nothing. |
| `MTGTM-E02` | No markers for the table, or a table other than the one the data computes. | The gate fails, pointing to `anchors radar`. | A table typed by hand is a result nobody computed. |
| `MTGTM-E03` | The guide lacks one of its four sections. | The gate fails, naming it. | A method with a section gone is one the scores no longer follow. |
| `MTGTM-E04` | An accepted decision reweighed or rescored with no new revision row, or a row with no date or no why. | The gate fails, naming the base. | History rewritten in place hides that the decision moved. |
| `MTGTM-E05` | A radar names an svg whose chart is missing or other than the one its data computes. | The gate fails, naming the chart. | A chart drawn by hand can show a winner the data does not give. |
