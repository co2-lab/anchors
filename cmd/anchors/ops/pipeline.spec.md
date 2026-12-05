<!-- @anchors
  code: PPLNI
  updated_at: 2026-12-05
  layer: comando
-->
# Pipeline — ask whether a stage may run, and record that it passed

> **Code**: `PPLNI`

## Overview

Each stage of a pipeline asks the Anchors before it runs, and tells it when it passed, against the
stages `pipeline:` declares (PCSPP). The first job of a stage runs `anchors pipeline can-run <stage>`,
and every other job needs it: a refusal runs nothing. The last job runs `anchors pipeline record
<stage>` (alias `done`), which runs the stage's `verify:` and records the outcome on the sha. A stage the Anchors runs
whole uses `anchors pipeline run <stage>`: can-run, its `run:`, its `verify:` and the record, in one
step.

What passed is recorded where the next stage reads it — on the sha, as the commit status
`anchors/pipeline/<stage>`, written and read through the `gh` CLI. A production stage requiring
`passed: <stage>` asks it of the sha itself — a later stage of the same branch reads the stage before
it there —, and else of the head the sha was merged from: the review commit that came into
production, whatever merge commit the pull request made.

A stage whose `when: { changed: [...] }` (PCSPP-B05) the merge leaves out is skipped: it is neither
run nor failed, and nothing is recorded on its sha — no status, no tag. `can-run` exits clean saying
so, and writes `applies=false` into `$GITHUB_OUTPUT` for the jobs after it.

A stage the configuration does not declare does not run.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the stage | a name `pipeline.stages` declares | any other | this unit: refuses (`PPLNI-E01`) |
| the branch and the sha | `--branch`, `--sha`, or `$GITHUB_REF_NAME`, `$GITHUB_SHA` | missing | this unit: refuses (`PPLNI-E02`) |
| the pull request of a sha, the statuses of a commit | what `gh api` answers | no `gh`, no answer | this unit: the requirement fails (`PPLNI-E03`) |
| `run:`, `verify:` | a shell command, run in the project's root | — | the project |
| the files a merge changed | `git diff --name-only <sha>^1 <sha>` | no first parent in the checkout, no git | this unit: the stage is confronted, saying so (`PPLNI-B09`) |
| `gates: <phase>` | the phase `anchors verify --phase <phase> --all` confronts | — | the configuration |

## Effects

| Effect | Description |
| --- | --- |
| `PPLNI-B01` | `can-run` passes a stage on a branch its `branches` match when every requirement holds, writing one line per requirement with why; on another branch it fails naming the stage's branches, and with a requirement that does not hold it fails naming it. `flow` holds for a branch the flow does not guard, or for the merge of a pull request the flow allows; `gates:` holds when the phase's gates pass. (`canRun`) |
| `PPLNI-B02` | `passed: <stage>` holds when the sha, or else the head of the merged pull request that made it, carries the status `anchors/pipeline/<stage>` as success; `from: <pattern>` holds when that pull request's head matches; `any:` holds when one of its requirements does. |
| `PPLNI-B03` | `record` — alias `done` — runs the stage's `verify:` and records the outcome on the sha as the commit status `anchors/pipeline/<stage>`: success when it passed; failure, and the command fails, when it did not. (`finish`) |
| `PPLNI-B04` | `run` confronts the stage as `can-run` does, runs its `run:`, then its `verify:`, and records the outcome; a `run:` that fails stops before `verify:` and records failure. |
| `PPLNI-B05` | `passed:` reads the sha itself before the head it was merged from: a stage recorded on the same sha — the production release before the version pointer flips — satisfies a later stage of that branch. |
| `PPLNI-B06` | `version:` and `contains:` are answered on the stage's sha, for the branch the stage runs on (VRRQV); `same_as_passed:` against the commit that passed the stage, found as `passed:` finds it. (`passedBy`) |
| `PPLNI-B07` | `record` and `run` of a stage that releases write its release (RLTGR) once the stage passed, before the record; a release that fails is recorded as the stage's failure. |
| `PPLNI-B08` | A list of requirements holds when every one of them does, saying why each held; the first that does not hold refuses the list, naming it. Inside an `any:`, a refusal names why each path failed. |
| `PPLNI-B09` | A stage with `when:` is confronted with the files its merge changed against the first parent: when none matches, `can-run` passes it as skipped — confronting no requirement — and `run` and `record` run nothing and record nothing, no status and no tag; when one matches, the stage is confronted as any other. With `$GITHUB_OUTPUT` set, `can-run` appends `applies=false` or `applies=true`. Changes that cannot be read leave the stage confronted, with a warning naming why. (`stageSkipped`, `mergeChanges`) |
| `PPLNI-B10` | Once recorded, a stage's outcome — passed, or failed naming the step — goes where `notify:` routes `stage.passed` and `stage.failed`, and a release written goes where it routes `release` (NTFYO). (`finish`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `PPLNI-E01` | The stage is not declared in `pipeline.stages`. | The command fails naming the declared stages. | A stage the configuration does not declare is a stage no rule confronts. |
| `PPLNI-E02` | No branch or sha is given, by flag or environment. | The command fails naming the flags and the variables. | A stage with no commit named would be confronted against nothing. |
| `PPLNI-E03` | GitHub cannot be asked — no `gh`, no answer —, or `record` names a stage with no `verify:`. | The requirement fails, and the stage with it; `record` fails pointing to `pipeline run`. | A requirement no one could answer would let the stage run unconfronted. |
