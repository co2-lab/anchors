<!-- @anchors
  code: CLSPC
  updated_at: 2026-12-25
  layer: comando
-->
# Close — `anchors close`, what is staged closed in one command

> **Code**: `CLSPC`

## Overview

After its last edit an agent made a median of 7 calls before committing, in no fixed order (measured on a project). `anchors close -m <message>` runs them in one call, in a fixed order, and stops at the first that fails. It closes only what is staged and never stages anything.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the message | `-m` or `-F`, exactly one | neither, or both | this unit: refused |
| the index | the files staged against HEAD | nothing staged | this unit: refused, naming `git add <files>` |
| the suites | `tests:` with `run_changed:` | none declares it | this unit: no tests step, said |
| the hooks | the pre-commit `anchors install-hooks` wrote | none, or another | this unit: the gates run here |

## Effects

| Code | Effect |
| --- | --- |
| `CLSPC-B01` | The message is checked the way the commit-msg hook reads it (subject, Bug footer, waivers) before anything runs. A message the hook would refuse stops the close and names each problem. (`messageProblems`) |
| `CLSPC-B02` | The steps, in order: the tests the staged files can break (`anchors test --skip-fresh --changed <files>`: not run again when they already hold passing evidence at the staged tree, STPRS-B26), when a suite declares `run_changed:`; `anchors touch --staged` and `anchors verify --phase pre-commit --staged --no-record` when the pre-commit Anchors installed is not there; then `git commit -F <message file>`. With the hook, the commit runs the gates itself and they are not run twice. (`closePlan`, `hooksInstalled`, `testsDeclared`) |
| `CLSPC-B03` | Each step runs at the root under a header naming it. The first one that fails stops the close, naming the step and its command, and nothing after it runs. When every step passes, the close says it committed. |
| `CLSPC-B04` | `--dry-run` lists the steps with their command lines and runs none. A first line says how many files are staged, whether tests will run, and whether the commit's hook runs the gates. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `CLSPC-E01` | No message, both `-m` and `-F`, or an `-F` file that cannot be read. | Refused, saying how to give it. | The commit needs one message. |
| `CLSPC-E02` | Nothing is staged. | Refused, naming `git add <files>`. Nothing runs. | Close never stages: what goes into the commit is the agent's choice. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
