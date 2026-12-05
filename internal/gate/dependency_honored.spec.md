<!-- @anchors
  code: DPHND
  updated_at: 2026-12-05
  layer: gate
-->
# DependencyHonored — a spec declares no dependency: the code does

> **Code**: `DPHND`

> **DPHND-R0001:** the gate stopped confronting a spec's Dependencies table with the code.
> A spec precedes the code, and the files a unit imports and the methods it calls are born
> with it: they are declared where the import is, by the `@dep:` flag, and confronted by
> `dep-declared` and `dep-honored`. What this gate
> asks now is that the table is gone.
> **Revises:** `DPHND-B01`, `DPHND-B02`, `DPHND-B03`, `DPHND-B04`, `DPHND-B05`, `DPHND-B06`, `DPHND-B07`, `DPHND-B08`, `DPHND-I01`, `DPHND-I02`, `DPHND-I03`, `DPHND-X01`, `DPHND-X02`, `DPHND-E01`.

## Overview

A spec that still carries a Dependencies table — rows opening with a `DEPn` — declares, in the
artifact that comes first, what only the code can know. The gate names it as a divergence to
migrate: `anchors migrate` removes the table and rewrites the `DEPn` a rule cites. A spec with
no table passes.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted artifact | any node of the map | — | the gate engine, routing by `on: [spec]` |
| the spec's text | rows opening with a `DEPn` | a `DEPn` cited in another column (a rule's uses) | this unit, reading only the rows that open with it |

## Effects

| Effect | Description |
| --- | --- |
| `DPHND-B01` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B02` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B03` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B04` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B05` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B06` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B07` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B08` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` |
| `DPHND-B09` | A spec whose text still has rows opening with a `DEPn` — a Dependencies table — diverges, naming how many rows and pointing at `anchors migrate`; a spec with none passes, and an artifact that is not a spec leaves without a verdict. (`checkDependencyHonored`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `DPHND-I01` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` | — |
| `DPHND-I02` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` | — |
| `DPHND-I03` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` | — |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `DPHND-X01` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` | — |
| `DPHND-X02` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` | — |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DPHND-E01` | @retired: DPHND-R0001 — the spec declares no dependency any more; the code does, by `@dep:` | — | — |

## Open Decisions

none
