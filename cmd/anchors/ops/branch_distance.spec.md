<!-- @anchors
  code: BRDSB
  updated_at: 2026-12-24
  layer: spec
-->
# BranchDistance — how far two branches are, told at every stage

> **Code**: `BRDSB`

## Overview

A release that met thirty hotfixes nobody carried back learned the distance between its
branches at the merge, as hours of conflicts (reported from a project). The propagation
(`BRPRB`) keeps the commits coming back; the distance says, before any merge is due, how far
each branch is from the others: the commits each has that the other lacks, and the files
their merge would leave in conflict — computed by git's own merge in memory
(`git merge-tree --write-tree`, git 2.38 or newer), without touching the working tree.

Every stage of the pipeline reports it: `anchors pipeline can-run` measures the stage's
branch against each branch the propagation ties it to, as a source or as a destination — the
production release against review and develop —, and writes the same lines to the CI's step
summary when there is one. It informs only. `anchors branch propagation --conflicts` adds the
predicted conflicts to each pair.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the branches | refs the copy has, remote-tracking first | a branch the copy has not got | this unit: the conflicts are said unknown, with why |
| git | 2.38 or newer, for the merge in memory | an older git | this unit: the conflicts are said unknown, with why |
| the stage | a stage of `pipeline:` on a branch | — | `PPLNI` |

## Effects

| Effect | Description |
| --- | --- |
| `BRDSB-B01` | The distance between two branches says the commits of each the other lacks and the files their merge would leave in conflict, none when it merges clean. (`branchDistance`, `mergeConflicts`) |
| `BRDSB-B02` | When the conflicts cannot be told — a git older than 2.38, a branch the copy has not got — the distance says why. |
| `BRDSB-B03` | A stage's branch is measured against every branch `propagate` ties it to, as a source or as a destination; a branch it ties to none has no distance to report. (`stageDistances`) |
| `BRDSB-B04` | The stage's report says each distance, the conflicting files up to ten with how many more, and is appended to `$GITHUB_STEP_SUMMARY` when it is set; with no propagation there is no report. (`reportStageDistance`, `distanceText`) |
| `BRDSB-B05` | `anchors pipeline can-run` prints the stage's report after its verdict, informing only. |
| `BRDSB-B06` | The merges in memory — the files two refs would leave in conflict, and whether a commit already carries a source's content — run `git merge-tree` over the repository from a folder of their own, removed after, with the attributes of HEAD: the merge drivers the project declares run in them as in a real merge, and git writes their `.merge_file_*` where it is called from — never in the work tree a check is reading. (`mergeTreeCmd`) |

## Errors

none — what cannot be measured is said unknown, and the stage's verdict does not change.
