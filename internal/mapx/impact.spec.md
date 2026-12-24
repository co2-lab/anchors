<!-- @anchors
  code: IMANM
  updated_at: 2026-12-23
  layer: mapa
-->
# ImpactAnalysis — what changing one file propagates to, and what it must be confronted against

> **Code**: `IMANM`

## Overview

Changing a file has two consequences, and they point in opposite directions. Going DOWN, from parent to
child, are the files that depend on the changed one and may need to be redone — the wave of
propagation. Going UP, from child to parent, are the files the changed one must be CONFRONTED against —
not propagation but validation: a divergence found there is reconciled either in the child or in the
parent.

The two walks differ on purpose. The downward walk follows every outgoing edge transitively, but a child
that declared `@noPropagation` stops it: the child is still reached (it is a direct dependent), and the
wave does not continue through it. The upward walk climbs transitively — the parent is itself validated
against the grandparent — but it never turns back down, so climbing to a shared guide does not drag in
the sibling units that guide also rules.

The analysis is a pure query: it opens no issue and changes nothing. Opening the issue belongs to the
gate, and executing the wave belongs to `propagate`.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the graph | any graph of nodes and edges, cycles included | — | this unit: visited nodes are never walked twice |
| the starting node | any node id | an id with no node or no edges | this unit: it simply reaches nothing |

## Effects

| Effect | Description |
| --- | --- |
| `IMANM-B01` | The propagation list holds every node reached by descending the outgoing edges transitively from the changed node, sorted. |
| `IMANM-B02` | A node marked `@noPropagation` is listed when the wave reaches it, but the wave does not descend through it. |
| `IMANM-B03` | The validation list holds every node reached by climbing the incoming edges transitively — parent, grandparent and up — sorted. |
| `IMANM-B04` | Climbing never turns downward: a sibling that shares a parent with the changed node is in neither list. |
| `IMANM-B05` | A node with no edges has an empty propagation list and an empty validation list. |
| `IMANM-B06` | `Dependents` walks to the side that depends, whatever the edge type: the `to` of `governs`, `specifies`, `covered-by`, `tested-by` and `seeds`; the `from` of `depends-on`, `reads-from`, `captures`, `realizes`, `gated-by` and `needs`. Each node is at the level it is first reached (1 is direct), with the node it came from and the edge type; one or more files start the walk, and none is among the results. (`Dependents`, `DependentCount`) |
| `IMANM-B07` | A node reached by a tie the project marks with no side effect on the tests (an import of types) is listed, marked, and not walked past; so is a node `@noPropagation` marks, or one the caller stops at. |
| `IMANM-B08` | `Dependencies` walks the same ties the other way: what the files import, read, capture or realize, and the specs, features and guides that rule them. (`Dependencies`, `DependencyCount`) |
| `IMANM-B09` | `Rulers` are what governs, specifies, covers, tests or seeds the file, and what it realizes or is gated by, climbed through those ties alone; `TestsHolding` are the test files among the given nodes and those whose evidence closure holds one of them. (`Rulers`, `TestsHolding`) |
| `IMANM-B10` | Climbing for validation lists a parent tied by an import the project marks with no side effect on the tests (types alone), and does not climb past it: what imports that parent is not reached through it. |
| `IMANM-B11` | The impact of a change that left the file's evidence as it was confronts the file's direct dependents and climbs no further, as past an import of types; what the file depends on is reached as before. (`AnalyzeImpactHeld`) |
| `IMANM-B12` | An analyzer indexes the map's edges once and answers the impact of any node, whole or held, as `AnalyzeImpact` and `AnalyzeImpactHeld` answer it; a check over a large change asks it for every changed file. (`Analyzer`, `ImpactAnalyzer`) |
| `IMANM-B13` | `WhollyMeasured` are the files whose every holding test of the suite — one whose evidence closure holds the file — is among the given tests, with at least one. A test of the suite is one among the given tests, or one a report of the suite measured before (its run time is kept under the suite); with no suite named every holding test counts. `RanTests` are the test nodes a report's files match. (`WhollyMeasured`, `RanTests`) |
| `IMANM-B14` | A suite ran whole when the tests that ran are every test the suite measured before, with at least one; a suite not named, a run of no test or a suite that measured no test is not known to have run whole. (`SuiteWhollyRan`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `IMANM-I01` | The changed node never appears in its own lists, even when a cycle leads back to it. | analyses a node inside a cycle and checks it is absent from both lists |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `IMANM-X01` | The analysis does not modify the graph. | Opening issues is the gate's job and running the wave is `propagate`'s; the analysis only shows the path. |

## Errors

none — the analysis walks an in-memory graph; an unknown or isolated starting node is normal input that reaches nothing (B05), not a failure.

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
