<!-- @anchors
  code: CDFXC
  updated_at: 2026-12-23
  layer: spec
-->
# CodeFix — `anchors code fix`: every code that leaves Anchors' rules, rewritten into the one they give

> **Code**: `CDFXC`

## Overview

The `code-conforms` gate (`CDCNC`) says which codes leave Anchors' rules: an own code the
generator does not give for its file, a rule's or a scenario's code out of the grammar, a
rule defined under another unit's code. This command reads the same plan (`PlanCodeFixes`)
and writes it: fixing by hand would mean a `recode` per own code and a search per sub-code,
and a project measured with 235 hand-made codes would not do it.

**It writes by default.** `--dry` lists and writes nothing; `--only` and `--skip` choose what
is written, by the wrong code as written, a path or a path glob — `--skip` wins. What no rule
can fix — a number past 999, a token that would merge two rules, a rule defined under another
unit's code — is listed apart, with what a person decides, and never written.

**An own code is renamed as a migration renames codes.** One walk of the project rewrites every
renamed code where it is cited as one (`recode.BuildBatchCited`): the header, the rule and
scenario codes, a code in backticks, a tag, a `dep:`; a bare word with the same letters is
left as written and listed for a person to judge. The configuration and the other files git tracks follow too — the progress file's phase codes among them —, an untracked file never. A unit's code also renames the testIDs the
project derives from it (`recode.test_id`) and the files whose name carries it. Sub-codes are
rewritten first, so a unit renamed after them carries them along. The map is rebuilt after.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project | an `anchors.yaml` and a built map | no map | this unit: it says to run `anchors map build` |
| `--only`, `--skip` | codes as written, paths, globs with `*` and `**` | — | this unit: an entry naming nothing names nothing |
| the plan | `PlanCodeFixes` over the map | — | `CDCNC` |

## Effects

| Effect | Description |
| --- | --- |
| `CDFXC-B01` | `--dry` lists each fix — the wrong code, the code that replaces it, the file and line —, the fixes left out, and what no rule fixes with what a person decides, and writes nothing. (`codeFixText`) |
| `CDFXC-B02` | Without `--dry` every fix is written: the sub-codes where they are written, then the own codes renamed across the project as a migration renames them, a unit's testIDs with them; the bare mentions left are listed, and the map is rebuilt. (`applyCodeFixes`, `rebuildMapAfterFix`) |
| `CDFXC-B03` | `--only` writes only the fixes it names and `--skip` leaves those it names, each by the wrong code as written, the path or a glob over it; `--skip` wins, and a fix with no code is never written. (`planCodeFix`, `matchesAnyFix`) |
| `CDFXC-B04` | `--json` writes the report as `anchors.codefix/v1`: whether it was written, the fixes, those left out, those with no fix, and the bare mentions. (`CodeFixReport`) |
| `CDFXC-B05` | A project whose codes all follow the rules is told so. |
| `CDFXC-B06` | A renamed own code follows into the files the map does not govern: the configuration where it cites the code as one, and every other file git tracks — a script, a lint config — in its rule, scenario and phase codes only (`CODE-W01`), a bare word left as written; an untracked file is never rewritten, nor a file the fix keeps (CDFXC-B07). (`sweepUngoverned`, `ungovernedFiles`, `ungovernedRewrite`, `trackedFiles`) |
| `CDFXC-B07` | After applying, the rebuilt map holds the proofs under the renamed codes and the evidence of every governed file the fix rewrote carried to its new content, with the fix as the reason (`mapx.CarryRecode`). |
| `CDFXC-B08` | A renamed code is never written into a file the fix keeps: one `--skip` names by path or glob, and the history — the progress file and the push reviews (`push_review.dir` or `file`) — which say what was, under the code of the time. Neither its content nor its name changes. Each mention left in a file `--skip` names is listed, `file:line`, under the mentions kept, as are the bare mentions; a history file is listed once, with how many of its lines stay under the old code; `--dry` lists both without writing, and `--json` gives them as `kept` and `bare`. (`keptFiles`, `keptLines`, `mentionsOfFixes`) |
| `CDFXC-B09` | The report lists the files the fix writes — with `--dry`, the ones it would —, each with the lines it changes and, for a file whose name carries the code, the name it takes: the files of `--only` and every file beyond them a renamed code is cited in, never a kept one; `--json` gives them as `writes`, the text their count. The map, the signals and the files the rebuild writes are not among them. (`writeSet`, `changedLines`) |

## Errors

| Code | Condition | Response |
| --- | --- | --- |
| `CDFXC-E01` | No map built | the command fails saying to run `anchors map build` first |
