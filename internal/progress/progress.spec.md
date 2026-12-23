<!-- @anchors
  code: DMLDD
  updated_at: 2026-12-23
  layer: infra
-->
# DemandLedger — the project's progress file: demands, stages and weighted tasks, written only by Anchors

> **Code**: `DMLDD`

## Overview

`anchors.progress.md` holds the project's progress: its demands — a plan in
development, or any other piece of work —, their optional stages and their tasks, each with a weight that
estimates its effort. Progress is the done weight over the weight not cancelled. The format is delimited — each
line a record with an id, the percentages computed, the content's sum on the last line —, so Anchors reads it
back deterministically and catches any hand edit. Every change is made under the file's lock and written
atomically, so agents changing it at once lose nothing. This unit also merges two branches' files by id, adds a
plan as a demand with one stage per phase, and moves the per-plan `-progress.md` files it replaces.

Each item is named by the codes the project already uses, its kind in the id's shape: a demand by its plan's
code, a stage by the plan's phase code (`<code>-W01`), a task by its demand's code, the task letter and its number
(`<code>-K<n>`), a group as `G-01`. Groups are views the project organizes its work in, at any level: a group sits
in one group, and a demand, a stage or a task is put in as many groups as it serves.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the file | the file this unit wrote, or none | a file whose sum does not match its content, or with a line this unit does not write | this unit: refused as edited by hand |
| a title or reason | one line without the separator ` · ` | an empty, multi-line or separator-holding text | this unit: refused |
| a weight | a positive number | zero, a negative number | this unit: refused |

## Effects

| Effect | Description |
| --- | --- |
| `DMLDD-B01` | A rendered file opens with the header that says who writes it (format v2), gives the whole progress with the unit, then its groups when it has any, each demand (`## CODE — title (plan: path) — P% (done/total)`), its stage-less tasks, its stages (`### CODE-W01 — …`) and their tasks (`- [ ] <code>-K<n> — title · weight`, ` (estimate)` when it is one, and who and when for a task started or done, the reason for a cancelled one), and closes with the sum of the content; parsing it gives back the same file. (`Render`, `Parse`, `File`, `Demand`, `Stage`, `Task`, `State`) |
| `DMLDD-B02` | Progress is the done weight over the weight of the tasks not cancelled, rounded down, per stage, per demand and over the file; with no weight counted it is `—`. (`Totals`, `Percent`) |
| `DMLDD-B03` | A demand is named by a code — one generated from its title when it has no plan, free in the file and among the codes of the project's map —; its stages are numbered under it with the phase letter (`<code>-W01`) and its tasks with the task letter (`<code>-K<n>`), in order — a task's number is unique across its demand, its stages included —; a task joins a demand or one of its stages, with a positive weight, at any time. The kind of an item — group, demand, stage, task — is read from its id's shape. (`AddDemand`, `AddStage`, `AddTask`, `Kind`) |
| `DMLDD-B04` | A task is started by someone — refused when another holds it, unless taken over —, done, reopened, or cancelled with its reason; a done task is never deleted; weighing a task sets its weight, which is an estimate no more. (`Start`, `Done`, `Reopen`, `Cancel`, `Weigh`, `Task`) |
| `DMLDD-B05` | A change is made under the file's lock, on the file as it is on disk, and written atomically: changes made at once by several processes are all kept; an absent file is an empty one. (`Update`, `Load`, `Path`, `FileName`) |
| `DMLDD-B06` | The summary is one row per demand and one per stage, with the done and total weight, the percent, the open and in-progress tasks and the weights still estimates — never the tasks. (`Summary`, `Row`) |
| `DMLDD-B07` | Two branches' files are merged over their base: what each side added is kept; a task both sides moved takes the further state (done, then cancelled, then in progress, then to do); a weight changed on one side only takes that side's; a code both sides gave to different demands — of different plans, or of none, with different titles — is given anew on their side, its stages and tasks keeping their numbers. (`Merge`, `IsFile`) |
| `DMLDD-B08` | A plan becomes a demand under the plan's code — its header's, else the one its phases carry —, titled as the plan's title (or the one given), with one stage per phase its headers declare, each under the phase's own code and titled by the phase's title; a stage added later takes the next number; a plan already tracked is refused. (`PlanDemand`, `Stage.Phase`) |
| `DMLDD-B09` | A per-plan `-progress.md` beside a plan becomes its plan's demand: each heading a stage, each checkbox a task weighing 1 as an estimate, done when it was checked; the placeholder items of an unfilled template are left out; a plan already tracked keeps its demand; the migration of a project moves every such file, titles each demand as its plan, and deletes the file; and a dry run writes nothing. (`LegacyFiles`, `MigrateLegacy`, `MigrateProject`, `Migrated`, `LegacySuffix`) |
| `DMLDD-B10` | A task in progress records when it was started to the minute (`doing since 2026-10-12 21:31 by a`), and says when, in local time; a task of a file written before, with only the date, still reads, counted from the start of that day. (`StartedAt`, `Since`) |
| `DMLDD-B11` | A demand, a stage or a task takes a new title, with the same rules as a new one; its id, its tasks, their state and their history stay; an id that names nothing is refused. (`Rename`) |
| `DMLDD-B12` | A task can be marked unplanned — work the plan did not list, kept where it arose —, in its line beside the weight (`2 (unplanned)`, `2 (estimate, unplanned)`), and the mark taken off; the summary says each demand's and stage's unplanned weight, cancelled tasks left out; a merge keeps the side that changed the mark; a mark other than estimate or unplanned is refused; the flow's advice says to record such work before doing it. (`MarkUnplanned`, `UnplannedAdvice`) |
| `DMLDD-B13` | A task moves to another stage of its demand, or to the demand itself, keeping its id, state, marks and history; a stage or demand that is not its demand's is refused. A stage left with no task can be removed; one that still holds a task is refused. (`Relocate`, `DropStage`) |
| `DMLDD-B14` | Loading the file reads, for each demand with a plan, the freeze that covers the plan — a frozen folder of anchors.yaml, or the plan's own header mark —, never writing it into the file; the counted tasks leave a frozen demand's out, and its summary rows, its stages' included, carry the freeze. (`markFrozen`, `CountedTasks`) |
| `DMLDD-B15` | A demand, and a summary row, is settled when nothing of it is in motion: all of its counted weight done, or none of it — no task in progress either way. (`Demand.Settled`, `Row.Settled`) |
| `DMLDD-B16` | A demand points at another plan — `Replan`, or `FollowMoves` with the moves of a commit (old path → new) —; its title, stages and tasks stay, and the new plan is written and read back. An unknown demand or an empty plan is refused. (`Replan`, `FollowMoves`) |
| `DMLDD-B17` | A demand with no task is removed, its empty stages with it; one that still holds a task, or an unknown one, is refused. Across a merge, a demand of the base one side removed stays removed while the other side left it with no task; given a task on either side, it is kept with the task. (`DropDemand`, `Merge`) |
| `DMLDD-B18` | A plan is developed by one demand: replanning a demand to a plan another demand develops is refused, naming that demand, and tracking a plan already developed is refused; plan paths are kept and compared clean — slashes, no `./`, no doubled separator. (`Replan`, `PlanDemand`) |
| `DMLDD-B19` | A demand is loose when the file of its plan is not on disk, or when an earlier demand develops the same plan; a demand with no plan never is. A loose demand says so with the way out — `replan` or `drop`. (`LooseDemands`, `Loose`) |
| `DMLDD-B20` | A plan is closed when its demand holds work and every task that counts is done, or when a freeze covers it; a plan with no demand, or whose work is not over, is open. (`PlanClosed`, `Demand.Closed`) |

| `DMLDD-B21` | A file of format v1 (`D13`, `D13.S1`, `D13.T310`) still reads, and loading it converts it to the codes: each demand takes its plan's code (one generated from its title when the plan names none), each stage the phase code its title starts with — or its phase's number alone (`W04 — …`) — and the others the numbers after those, as a stage added later does, each task its number under the demand's code; the same file read again gives the same codes. Until it is converted it is written back in v1, as it was read, under its old ids — a demand or stage added since takes the next old number, and it holds no group —; converting (`Convert`, which `anchors migrate` runs) writes it with the codes and records old → new for each demand and stage in `anchors.renames.yaml` — a task follows its demand —, and an old id given later resolves to the new one through the conversion or that record. (`Upgrade`, `Legacy`, `Convert`, `Resolve`, `RecordedRenames`) |
| `DMLDD-B22` | A group is added at the top or inside another, and a group sits in one group; a demand, a stage or a task is put in as many groups as it serves, and taken out leaving the work where its plan has it; a group put in another moves inside it, and one taken out goes up a level. A group counts the tasks that fall in it — its members' and those of the groups it holds, at any depth —, each once; nothing sums across groups, and the file's total stays its demands'. A removed group's groups go up a level; a removed demand or stage leaves every group. (`AddGroup`, `Put`, `Take`, `DropGroup`, `GroupTasks`, `Group`) |
| `DMLDD-B23` | The grouped view gives each group, in tree order with its depth, its progress over its tasks, its open and in-progress tasks and its unplanned weight, and each demand its own members fall in with its local progress — its tasks in the group — beside its global one — the whole demand. (`GroupView`, `GroupRow`, `GroupPart`) |
| `DMLDD-B24` | Groups are written above the demands, indented by depth, each with its progress and its members, and read back the same; across a merge, a group or a member one side added is kept, one a side removed from the base stays removed while the other did not change it, a title or a parent changed on one side takes that side's, a group id both sides created for different groups is renumbered on their side, and a member left with no item, or a group left in a loop, is settled. (`renderGroups`, `parseGroup`, `mergeGroups`, `settleGroups`) |
| `DMLDD-B25` | The tree (`anchors.progress/v1`) is the whole progress in one answer. It holds the protocol, the unit, and the counted total (frozen demands left out). It holds `ungrouped`, the counted tasks that fall in no group. It holds the groups as a tree, in the grouped view's order, each with: its progress; the demands its own members fall in, local beside global, each with the stages that hold its work there, local beside the whole stage's; the tasks put in it directly, with their demand and stage; its members by kind (`demand`, `stage`, `task`); and the groups it holds, after its plans. It holds the demands with their summary rows, their stages and the groups each is in, never the tasks. Finally `in` gives each demand, stage and task that falls in a group every group it is in, in tree order: the ones it was put in, those of its demand or stage, and every group above them. The lists are empty, never null. (`Tree`, `itemGroups`) |
| `DMLDD-B26` | A done task records the effort it took, `spent`, in the file's unit beside its weight (the estimate). It is written on the task's line (`· done <date> by <who> · spent <n>`) and read back. It is recorded on `Done` or corrected with `SetSpent`, which refuses a task not done or an effort that is not positive. Reopening or cancelling a task clears it. Across a merge, the side that changed it is kept. The summary rows, the grouped view and the tree carry `spent` and `spent_estimate`, the weight of the same tasks: estimate against spent, over the tasks that recorded both. (`Done`, `SetSpent`, `SpentTotals`) |
| `DMLDD-B27` | A group is tied to the release its work ships in, written on its line (`· release: <name>`, before the members) and read back. A release names one group: tying it to a second is refused, naming the first. A release has no spaces, and an empty one unties the group. Across a merge, the side that changed it is kept. `ReleaseGroup` finds the group of a release. (`SetRelease`, `ReleaseGroup`, `GroupsOf`) |
| `DMLDD-B28` | `Missing` lists the items that lack what the project requires of new ones, each with the requirement (`add_task.weight`, `add_task.group`, `done.spent`, `add_demand.plan_dates`) and the command that fills it: a task whose weight is still an estimate, a task in no group, a done task without its effort, a demand with no plan or whose plan's header lacks `@start:` or `@target:`. A cancelled task and a frozen demand are history and are left out; nothing required, nothing listed. (`Missing`, `MissingItem`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DMLDD-E01` | The file's content does not match its sum, or holds a line this unit does not write. | The read fails (`ErrEdited`, or the line), and no change is written over it. | A hand-edited file is not one Anchors can edit deterministically; writing over it would lose the edit or keep it broken. |
| `DMLDD-E02` | A title or reason that is empty, spans lines or holds ` · `; a weight that is not positive; an id that does not exist. | The change is refused, naming the cause. | The format could not read it back. |
| `DMLDD-E03` | A group put inside itself or a group it holds; an item put in a group that the file does not hold; a member taken out of a group it is not in; a file whose group repeats an id, holds an item the file does not, or is indented under no group. | The change, or the read, is refused, naming the cause. | A group in a loop has no progress to count, and a member that names nothing counts nothing. |
