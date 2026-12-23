<!-- @anchors
  code: UOSNT
  updated_at: 2026-12-23
  layer: comando
-->
# Unit operations — `anchors unit move|rename|remove`, `anchors rule add`

> **Code**: `UOSNT`

## Overview

A unit is several files tied by one code: spec, feature, test, code. Moving, renaming or removing it by hand takes one edit per file and leaves the ties to check. A new rule has to be written in three places under a code nobody has allocated. These commands do each in one call, from the map.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the unit | a file of the map or a unit's code | neither | this unit: refused, naming `anchors map build` |
| the rule | one line of text with no `\|` | a newline or a `\|` | this unit: refused |
| the test case | `dialect.tests.case_template` | not declared | this unit: the case is left to write, said |

## Effects

| Code | Effect |
| --- | --- |
| `UOSNT-B01` | `unit move <file\|code> <folder>` moves every file the map gives the unit's code into the folder, keeping each name: with `git mv` when tracked. A plan's `(plan: …)` path in the progress file follows it. The codes do not change. The map is rebuilt, and a moved file the map left out (its folder is in no layer) is warned of, naming the files. It is refused, moving nothing, when a target exists or two files would land on one. `--dry-run` lists the moves. (`unitFiles`, `movesTo`, `applyMoves`) |
| `UOSNT-B02` | After a move, the lines of the map's other files that name an old path, whole or without its extension, are listed to fix, a generated document aside. Anchors knows no language's import, so it rewrites none. (`stillNaming`) |
| `UOSNT-B03` | `unit rename <file\|code> <Name>` gives each file whose name starts with the unit's name (the shortest name its files give) the new name in its place, in the same folder, as a move does. A name with a path separator is refused, pointing at `unit move`. (`renamesTo`) |
| `UOSNT-B04` | `unit remove <file\|code>` removes the unit's files (`git rm` when tracked) and rebuilds the map. It is refused while a line outside the unit cites the unit's code or a rule of it, a generated document aside, and it names those lines. |
| `UOSNT-B05` | `rule add <file\|code> "<rule>"` gives the next behavior code after the highest `CODE-B` row of the spec. It writes a row after that row with as many cells, a scenario tagged `@CODE-Bnn @unit-level` with TODO steps at the end of the feature, and, with `dialect.tests.case_template` declared, a case at the end of the test (`{{code}}`, `{{title}}`, `{{ident}}`). It says each place and what is left to write. (`nextRule`, `planRule`) |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `UOSNT-E01` | The rule has a newline or a `\|`; the unit has no spec; the spec has no `CODE-B` row. | Refused: the first rule is written by hand, and `rule add` numbers the next. | A table row is one line. The first row says the table's shape. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
