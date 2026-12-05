<!-- @anchors
  code: RDRAX
  updated_at: 2026-12-05
  layer: comando
-->
# Radar — write each ADR's radar table from its data

> **Code**: `RDRAX`

## Overview

The radar's table is derived (DCMTD): `anchors radar` writes it between each ADR's
`<!-- radar:start -->` / `<!-- radar:end -->`, so the means and the winner a reader sees are the
ones the data gives. `radar-rendered` (MTGTM) confronts the tables with the data.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the ADRs | the map's nodes of kind `adr` holding a radar | one with no markers, or whose block does not read | this unit: says it, and leaves the file |

## Effects

| Effect | Description |
| --- | --- |
| `RDRAX-B01` | Each ADR of the map that holds a radar gets its table written between its markers, saying its winner and choice; an ADR with no markers, or a block that does not read, is said and left; a table already the one the data computes is not written again. (`newRadarCmd`) |
| `RDRAX-B02` | A radar that names an `svg:` gets its chart written there, beside its table, in the project's lang. (`newRadarCmd`) |
| `RDRAX-B03` | With `--recalc` nothing is written: each radar says its choice, whether its computed winner keeps it or moves, the winner with equal weights and without its decisive criterion; a decision whose winner moved is a decision to revisit, said with the files that cite its code — reported, never applied. (`recalcRadars`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RDRAX-E01` | The root, the map, or an ADR of it cannot be read, or an ADR cannot be written. | The command fails, naming what. | A table half written is worse than none. |
