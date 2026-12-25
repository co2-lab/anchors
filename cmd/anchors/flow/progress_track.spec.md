<!-- @anchors
  code: LDCML
  updated_at: 2026-12-25
  layer: comando
-->
# LedgerCommand — `anchors progress`, the only writer of the project's progress file

> **Code**: `LDCML`

## Overview

`anchors progress` keeps `anchors.progress.md`: it adds demands — a plan becomes
one with a stage per phase —, stages and weighted tasks; it starts, finishes, reopens, cancels and weighs tasks;
and it shows the file, or its summary — each demand and its stages with their progress, never the tasks. Each
subcommand is one change made under the file's lock, so agents working in parallel lose nothing, and the file
keeps the shape Anchors reads back. The weight's unit is the one `anchors.yaml` names.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project | a directory with `anchors.yaml`, or below one | — | the configuration |
| who | `--by`, or this agent's identity | — | this unit |

## Effects

| Effect | Description |
| --- | --- |
| `LDCML-B01` | `add demand` adds a demand by title; with `--plan`, the plan becomes a demand titled as the plan, with one stage per phase; `add stage` and `add task --weight` add to it; each says the id it gave. (`newProgressTrackCmd`) |
| `LDCML-B02` | `start`, `done`, `reopen`, `cancel --reason` and `weigh` change one task; `start` and `done` record who (`--by`, or this agent) and today, and `start` refuses a task another holds unless `--take`. |
| `LDCML-B03` | `summary` prints the whole progress with the project's unit, then one line per demand and, indented, per stage, with the percent, the weights, the open and in-progress tasks and the weights still estimates; with nothing tracked it says how to start; `--json` prints the rows. (`printSummary`) |
| `LDCML-B04` | `show` prints every task of the file, or of one demand, as the file renders them without its header and sum line; `--json` prints the file's records. (`progressBody`) |
| `LDCML-B05` | The weight's unit is `progress.unit` of `anchors.yaml`, `points` when it names none. |
| `LDCML-B06` | `rename <id> <title>` gives a demand, a stage or a task a new title, keeping its id and history, and says it. |
| `LDCML-B07` | `add task --unplanned` adds a task marked unplanned, where it arises; `unplanned <task>` marks one added before and `--undo` takes the mark off; the summary says, on a demand or stage with unplanned work, `· <n> of <total> <unit> unplanned`. |
| `LDCML-B08` | `move <task> <demand|stage>` takes a task to another stage of its demand, and `drop <stage>` removes a stage left with no task; each says what it did. |
| `LDCML-B09` | The summary's total, the monitor's and the status's leave a frozen plan's demand out, and its row says it is frozen and out of the total. (`printSummary`) |
| `LDCML-B10` | A settled demand — all done, or none started, nothing in progress — is one line: the summary and the monitor leave out its stages, and `show` of the whole file its stages and tasks; `show <demand>` details it, and the file and `--json` keep everything. (`printSummary`, `withoutSettledDetail`) |
| `LDCML-B11` | `progress replan <demand> <plan>` points the demand at the plan, a path from the root or from where the command runs, which must be a file; its stages and tasks stay. |
| `LDCML-B13` | `add group <title> [--in <group>]` adds a group; `put <group> <item>...` puts demands, stages, tasks or groups in it, and `take <group> <item>...` takes them out; `rename` and `drop` take a group too; `groups [<group>]` prints each group indented by depth with its progress, and under it each demand in it with its progress here beside its whole progress, and `--json` the rows; the summary ends with the groups when the file has any. (`printGroups`) |
| `LDCML-B19` | `progress weigh --from-file <csv>` weighs many tasks at once, one `task,weight[,spent]` a line; a blank line, a `#` comment and a header row are skipped. The whole file is applied or none of it: a line that does not read, or a change that fails (a task not found, an effort on a task not done), is refused with its line number, and nothing is written. It says how many tasks it weighed and how many took the effort spent. (`readWeighFile`) |
| `LDCML-B18` | `progress add group <title> --release <name>` and `progress release <group> <name>` tie a group to the release its work ships in; `-` unties it. The release must be declared in `roadmap.releases` of anchors.yaml, where the roadmap reads its dates: an undeclared one is refused, naming those declared, or saying where to declare one when there are none. (`declaredRelease`) |
| `LDCML-B17` | With `progress.require` in anchors.yaml, a change missing what it asks is refused before the file is touched. The refusal says what to add and names the requirement (`progress.require.<command>`): `add task` without `--group` or with `--estimate`, `done` without `--spent`, `add demand` without `--plan`, or with a plan whose header lacks `@start:` or `@target:`. `add task --group <G-nn>` puts the task in the group as it is born. `progress missing [--json]` lists the items older than the requirement, a cancelled task and a frozen demand left out, each with what it lacks and the command that fills it. (`Missing`, `planDated`) |
| `LDCML-B16` | `progress done <task> --spent <n>` records the effort it took, in `progress.unit`, and says it; `progress spent <task> <n>` records or corrects it on a done task, refusing an effort that is not a number. The summary and the groups add, to a row whose done tasks recorded their effort, `spent <n> <unit> on work estimated at <m>`. (`spentText`) |
| `LDCML-B15` | `progress --json` prints the tree, `anchors.progress/v1` (DMLDD-B25), for a reader that checks the protocol before using it. With no flag, the command prints its help. |
| `LDCML-B14` | An id of the old format (`D13`, `D13.S1`, `D13.T310`) given to a command resolves to the one it names now, said on the error stream, and the change goes on with it; a file of format v1 is written back in v1 until `anchors migrate` converts it. (`resolveArgs`, `resolveArg`) |
| `LDCML-B12` | `progress drop <demand>` removes a demand left with no task and says so, while `drop <stage>` keeps removing a stage; `replan` to a plan another demand develops is refused naming it; `summary` and `show` warn on the error stream of each demand whose plan is gone or developed by another, with the way out. |
| `LDCML-B20` | `progress flag <flag> [item]... [--describe <text>]` lists a flag, describes it and puts it on demands, stages or tasks, saying what it did; `unflag <flag> <item>...` takes it off; `drop <flag>` removes it; `add task --flag <a,b>` flags a task as it is born; `flags [flag] [--json]` gives each flag with its description and progress, and with a flag the tasks it falls on with where each lives. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `LDCML-E01` | A change the file refuses — an unknown id, a held task, a title the format cannot read, a hand-edited file — or `add demand` with neither title nor plan. | The command fails with the cause, and the file is not written. | A change half made, or made over a file Anchors cannot read, would break the format the file depends on. |
