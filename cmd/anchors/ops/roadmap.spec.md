<!-- @anchors
  code: RDCMR
  updated_at: 2026-12-12
  layer: comando
-->
# RoadmapCommand — `anchors roadmap`

> **Code**: `RDCMR`

## Overview

`anchors roadmap` prints the project's roadmap (RDMPO): each plan with its planned dates, its
baseline and slip, its actual dates and its work, the releases, the forecast and the warnings.
`--json` writes the document in `anchors.roadmap/v1`, and `--baseline <ref>` reads the baseline at
a git revision instead of each date's first declaration.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `--baseline` | a git revision, or nothing | a revision git does not know | the roadmap (RDMPO): the plan gets no baseline |
| the project | a configuration and a built map | a missing or broken one | this unit: refused, saying how to make it (`RDCMR-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `RDCMR-B01` | Without `--json` it prints a line per plan with its planned dates, baseline, slip, actual dates and work, a line per release, the forecast — or why there is no day to give — and each warning. (`printRoadmap`) |
| `RDCMR-B02` | `--json` writes the roadmap document, and `--baseline` reads the baseline at the revision named. (`newRoadmapCmd`) |
| `RDCMR-B03` | The help says where each date comes from, the precisions a date may have, what `roadmap:` declares and that the forecast never replaces a planned date. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RDCMR-E01` | The root cannot be resolved, the configuration does not load, the map is missing, or the roadmap cannot be built or written. | The command fails naming the cause; with no map it says to run `anchors map build`. | A roadmap drawn from a project Anchors cannot read would be empty and look true. |
