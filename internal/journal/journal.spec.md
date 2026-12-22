<!-- @anchors
  code: JRNLA
  updated_at: 2026-12-22
  layer: apoio
-->
# Journal — one event for each command run, kept outside the tree

> **Code**: `JRNLA`

## Overview

The agents do the work through Anchors' commands, and whoever shows the work — a board, a canvas
of the sessions running — needs to know which command ran, at which step of the process, on which
files, with what result, in which session. This unit keeps one event per run, `anchors.run/v1`, in
the project's journal, and lists them after a cursor, `anchors.journal/v1`. The reader keeps its
own history; the journal keeps only the latest, and only summaries.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project root | a folder with an `anchors.yaml`, inside git or not | a folder with no `anchors.yaml` | this unit: it keeps no journal there |
| the command's arguments and flag values | any text | — | this unit keeps only those that name a file of the project |
| the cursor | the id of a run, or empty | — | an id no run has reads as a position between runs |

## Effects

| Code | Effect |
| --- | --- |
| `JRNLA-B01` | The journal of a project in git lives in `anchors/journal` under git's common folder, shared by every worktree and outside the tree; outside git, under the user's cache, by a hash of the project's path; `ANCHORS_JOURNAL_DIR` names another folder in place of both. (`Dir`) |
| `JRNLA-B02` | A run is opened with its command, the root it runs in (`worktree`: the worktrees of a repository share one journal), flags by name, files, steps and session — `ANCHORS_SESSION`, the variable `journal.session_env` names or, without it, `ANCHORS_EXTERNAL_SESSION`, the machine — and the parent run `ANCHORS_JOURNAL_PARENT` names; nothing is written until it ends. (`Begin`, `CurrentID`) |
| `JRNLA-B03` | What a gate found is added to the run under way, summed per gate; the waivers by `<gate>@<CODE>`, the declarations by kind and code; with no run under way, nothing. (`AddFindings`, `AddWaivers`, `AddMarks`) |
| `JRNLA-B04` | Ending a run sets its exit, its result (`ok` for 0, `failed` otherwise), its duration, its branch and commit, writes it as one file of its own, and trims the journal. (`End`, `Write`) |
| `JRNLA-B05` | The journal keeps the newest runs up to `keep` (2000) and none older than `max_age` (30 days). (`Trim`, `SettingsOf`) |
| `JRNLA-B06` | Reading lists the runs after the cursor, oldest first, up to a limit, with the cursor to ask from next; a cursor older than the oldest run kept answers a gap; a file that does not read as a run is named unreadable and passed over. (`Read`) |
| `JRNLA-B07` | Opening a run in a project keeps as files only the arguments and flag values that name an existing file inside it, once each, relative and with forward slashes, and the steps whose action's command is this one up to its first flag or placeholder; a folder with no `anchors.yaml`, or `journal.enabled: false`, opens no run. (`Open`, `StepsOf`) |
| `JRNLA-B08` | The schemas in `protocols/` name every field a run and a listing write. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `JRNLA-E01` | The journal folder cannot be created or written. | The run is lost and the command's own answer and exit are unchanged. | A journal that fails must never cost the command it records. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
