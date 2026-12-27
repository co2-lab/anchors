<!-- @anchors
  code: BRDPS
  updated_at: 2026-12-26
  layer: infra
-->
# BoardProtocol — the project's work in one shape, whatever backend holds it

> **Code**: `BRDPS`

## Overview

The work of a project lives in different places by its `workflow.mode`: the local queue and issue
folders, or a GitHub repository's issues with `anchors:*` labels. An orchestrator that wanted to
show or dispatch the work had to know each backend's shape. `anchors.board/v1` is one document for
all of them: the tickets, the plans and phases they belong to, and the weighted progress.

The protocol invents no vocabulary where an open one exists. A ticket and its relations use the
terms of ForgeFed (`Ticket`, `assignedTo`, `isResolved`, `dependsOn`, `dependedBy`) and Activity
Streams (`name`, `attributedTo`, `published`, `updated`); an agent's execution of a ticket uses the
task states of A2A (`submitted`, `working`, `input-required`, `completed`, `canceled`). A JSON-LD
`@context` maps each term to its vocabulary. What is Anchors' own — the board column, the kind of
work, the unit code, the plan phase, the gate — carries the `anchors:` prefix.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| GitHub items | the items the board collection builds (number, title, labels, `anchors:*` state, owner, blocked-by, desbloqueia, code, target, needs, parent) | items of another shape | the collection's jq, shared with the pipeline |
| queue tasks | the local queue's tasks, pending or claimed | done tasks | the queue |
| issue folders | `issues/{future,todo,doing,done}/*.md` with the header bullets Anchors writes | other folders, files that are not markdown | this unit: skips them |

## Effects

| Effect | Description |
| --- | --- |
| `BRDPS-B01` | A board names its protocol and version (`anchors.board/v1`), carries the JSON-LD context that maps its terms to ForgeFed and Activity Streams, the time it was made and the workflow mode, and starts with empty lists — never null — of plans, phases and tickets; it is written as indented JSON. (`New`, `Context`, `Write`) |
| `BRDPS-B02` | An agent's execution of a ticket is an A2A task state: discarded is `canceled`; resolved, or in the `production` or `done` column, `completed`; waiting for a person, `input-required`; in a column someone works (`in-progress`, `in-review`, `in-test`), `working`; any other, `submitted`. (`ExecutionState`) |
| `BRDPS-B03` | A GitHub card is a ticket `github:#<n>`: its `anchors:` column the state, its owner the assignee and the executing agent, `blocked-by-<n>` a `dependsOn`, `desbloqueia-<n>` a `dependedBy`, each relation mirrored on the other ticket once; its kind is `bug`, `framing`, `decision` (`[decision]`), `plan` (`[plan]`), `finding` (a `[gate] … @ target` title, naming the gate) or `work`. (`FromGitHub`) |
| `BRDPS-B04` | A task of the local queue is a ticket `task:<id>`, named by its suggested step and file: pending is `to-do` and submitted, claimed is `in-progress` and worked by whoever claimed it; its kind is `judgment` for a gate's judgment and `change` for the next step of a changed file. (`FromTasks`) |
| `BRDPS-B32` | A queue task carries its gate — the longest judgment gate prefixing a `judge-<gate>-<target>` id —, the step it suggests, the command its reason names, the file it is about, its reason capped at 280 characters, since when it waits, and where it came from: a gate and which, a changed file (watch) or a person (manual). (`GateOfTask`, `TicketSource`, `BriefLimit`) |
| `BRDPS-B05` | A local issue is a ticket `issue:<path>`: its folder the state (`future`, `to-do`, `in-progress`, `done`), its title the name, its bullets the kind (`decision`, else `finding`), the gate, the target and the date; an open issue a person owns waits for input. (`FromIssues`) |
| `BRDPS-B06` | Two reads of the same state are the same document: tickets ordered by id, plans by path, phases by code. (`Sort`) |
| `BRDPS-B07` | An action's answer names the protocol, the action and the mode, the ticket it acted on — or none —, the preference asked with whether it was honored, where a delivery was recorded, and what the backend said; it is written as indented JSON. (`Action`, `NewAction`, `Preference`) |
| `BRDPS-B33` | A reader asks the board for part of its tickets (`board --open --resolved-since 7d --limit N`): with --open the tickets not resolved are kept; --resolved-since adds those resolved within the window — by `resolved`, or `updated` when it has none; a time that does not read keeps the ticket —; --limit caps how many, as `BRDPS-B35` cuts. The tickets left out are counted in `anchors:omitted`; no filter keeps every ticket and writes no count. (`Board.Filter`) |
| `BRDPS-B34` | A task of the progress is a ticket `progress:<id>` of kind `progress`, named by its title, carrying the task itself (`anchors:task`, `anchors.task/v1`) with its phase and groups: to do is `to-do` and submitted; in progress `in-progress`, working, worked by whoever marked it; done `done`, resolved on its day and completed; cancelled `discarded`, resolved and canceled. It was published when it started and last updated when it ended or started. (`FromWorkTasks`, `Ticket.Task`) |
| `BRDPS-B35` | When more tickets than --limit pass the filter, the resolved go first — the longest resolved before the others —, and an open ticket goes only when the open ones alone pass the limit; then each kind keeps its share of the limit, as its part of the open ones, the leftover places to the largest remainders, and its first tickets in the board's order. The kept stay in the board's order, the cut counted in `anchors:omitted`. (`Board.Filter`, `limitDrop`) |

## Errors

none — every backend's missing piece reads as nothing: a project with no issues folder has no
issue tickets.
