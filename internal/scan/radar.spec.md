<!-- @anchors
  code: DCMTD
  updated_at: 2026-11-30
  layer: scan
-->
# Decision matrix — an ADR's radar, its data in the ADR, its result computed

> **Code**: `DCMTD`

## Overview

A decision compared on criteria — the ADR's radar — keeps its data in the ADR itself, in a fenced
block whose info string is `radar`:

```yaml
scale: { min: 1, max: 5 }
criteria:
  - { name: Operability, weight: 3, why: a small team }
options:
  - name: PubSub
    scores: { Operability: 4 }
    evidence: { Operability: "managed, no cluster to run" }
  - { name: SQS, scores: { Operability: 5 }, evidence: { Operability: "…" }, veto: lock-in }
chosen: PubSub
adjustments: [{ option: …, reason: … }]
```

Each option's weighted mean is computed, never typed: the weights times the scores, over the
weights. The winner is the best mean among the options no criterion vetoes. The table a reader
sees is derived — a row per criterion, each option's mean with its veto, the winner and the
choice — and written between the ADR's `<!-- radar:start -->` / `<!-- radar:end -->`.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the block | YAML of the fields above | another content, another field | this unit: says why (`DCMTD-E01`) |
| a score missing | — | — | this unit: counts as the scale's minimum in the mean (the floor reports it) |

## Effects

| Effect | Description |
| --- | --- |
| `DCMTD-B01` | An ADR's radar block is read; each option's weighted mean is the weights times its scores over the weights, and the winner is the best mean among the options no criterion vetoes, the first by name on a tie; an ADR with no block has no radar. (`ExtractRadar`, `Radar.Mean`, `Radar.Winner`) |
| `DCMTD-B02` | The derived table lists each criterion's weight and each option's score, each option's weighted mean with its veto, and the winner and the choice; it is written between the ADR's markers, and read back from them. (`Radar.Table`, `WithRadarTable`, `RenderedRadar`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DCMTD-E01` | The block is not YAML, or has a field the radar does not know. | No radar, and why. | A radar that reads as another would compute a winner nobody wrote. |
