<!-- @anchors
  code: GTMTG
  updated_at: 2026-12-27
  layer: infra
-->
# GitMeta — what git knows about the files: last commit dates, pending changes, HEAD, dirty count

> **Code**: `GTMTG`

## Overview

Several parts of Anchors need facts only git has: the date a file last changed (the source of truth for
the `updated_at` stamp, more reliable than a date kept by hand), whether a file has uncommitted edits
(a file being edited right now changed today, not at its last commit), which commit a report describes,
and how many files are modified in the tree (a report run on a dirty tree describes a state that no
commit holds).

Dates are days only, never times: a file edited at one hour and committed at another on the same day is
the same day. The bulk date reader answers every file of the repository with a single log walk instead
of one git call per file.

The unit never claims a fact it could not read. Outside a repository, or without git, "no pending
changes" and "could not ask" are different answers, and "zero modified files" is never reported when
the files could not be counted: a report stamped "clean" without anyone having looked describes a
snapshot that never existed.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project root | any folder; a folder outside a repository gets the "unknown" answers | — | this unit: every git failure becomes an explicit "not known" |
| the file | a path relative to the root | an absolute path | the caller (the map and the touch commands pass relative paths) |

## Effects

| Effect | Description |
| --- | --- |
| `GTMTG-B01` | Today is the system date as year-month-day. |
| `GTMTG-B02` | The last commit date of a file is the day (year-month-day) of the most recent commit that touched it; a file never committed, or a root outside a repository, gives no date. (`LastCommitDate`) |
| `GTMTG-B03` | The bulk date reader gives, for every file of the repository, the day of the most recent commit that touched it, and an empty map outside a repository. (`AllCommitDates`) |
| `GTMTG-B04` | The pending-change question answers whether the file has uncommitted edits (a new or edited file has them, a just-committed file does not), together with whether the question could be asked at all. (`UncommittedChanges`) |
| `GTMTG-B05` | The yes/no pending-change shortcut answers yes for a new or edited file in a repository and no for a just-committed one. (`HasUncommittedChanges`) |
| `GTMTG-B06` | HEAD is the short hash and the subject of the last commit; it is not known outside a repository or in a repository with no commit. (`Head`) |
| `GTMTG-B07` | The dirty count is the number of files with uncommitted changes in the whole tree: 0 in a clean repository, 1 after one new file. (`DirtyCount`) |
| `GTMTG-B08` | A file's content at the last commit is returned as HEAD has it; a file HEAD does not have, or a directory that is not a repository, has none. (`AtHead`) |
| `GTMTG-B09` | Whether the commit being made changes a file is read from the index: a staged edit or an added file does, an unstaged edit does not; outside a repository it cannot be told. (`StagedChanges`) |
| `GTMTG-B10` | A run's staged changes are listed by one `git diff --cached` and each file answered from that list, from a folder inside the repository too; a file staged after the first question is not asked again. Asked a file at a time, the commit hook ran one git process per target: 853 for a project's commit of 8 files. (`StagedChangesOnce`) |
| `GTMTG-B11` | The commit dates are read once per HEAD and kept in the repository's common git folder, shared by its worktrees; a new HEAD reads the log again, a shallow clone keeps nothing (its history deepens under the same HEAD), and a handful of HEADs are kept. The whole history's log cost seconds on every check of a long-lived project. (`pruneCommitDates`) |
| `GTMTG-B12` | A run's changes outside the index are listed by one `git diff` of the tree against the index: a file staged and changed again is in it, a file fully staged is not; outside a repository it cannot be told. (`UnstagedChangesOnce`) |
| `GTMTG-B21` | The files with uncommitted changes — modified, staged, added, untracked — are read in a single `git status`, by their path relative to the root, files outside the root left out; outside git the answer is not known. (`DirtyFiles`) |
| `GTMTG-B22` | The bulk date reader under a folder of the repository gives each file under it its most recent commit day, by its path relative to that folder, and leaves out the files outside it; at the repository's root it is the bulk reader itself. (`AllCommitDatesUnder`) |
| `GTMTG-B23` | The worktrees of a repository are listed each at the place the given folder holds in its own tree; outside a repository, or with no git, the folder alone. (`Worktrees`) |
| `GTMTG-B24` | A commit reader gives many files as one commit has them through a single `git cat-file --batch`, each answered as `AtCommit` answers it — the content, or none for a file the commit lacks —; a reader whose process cannot run or breaks answers through `AtCommit`. A `git show` per file cost a process for each file of a large change. (`CommitReader`, `NewCommitReader`) |
| `GTMTG-B13` | The folder git shares between a repository's worktrees is the same, absolute, from the main tree and from a worktree; outside a repository there is none. (`CommonDir`) |
| `GTMTG-B14` | The folder git runs a repository's hooks from is given absolute — the shared `.git/hooks`, from a worktree too; outside a repository there is none. (`HooksDir`) |
| `GTMTG-B15` | The commit a run at a moment measured is the last commit of HEAD made at or before it, and none when every commit is younger; a reference names its commit in full, and its time; a file's content at a commit is returned as that commit has it, and none when the commit lacks it. (`CommitAt`, `Commit`, `CommitTime`, `AtCommit`) |
| `GTMTG-B16` | The project's files are the ones git tracks and the new ones it does not ignore, each once; outside a repository there are none, and it says so. (`ProjectFiles`) |
| `GTMTG-B17` | The files git reads as moved since HEAD — staged or in the tree, decided by their content as `git status` decides it — are given from their old path to their new one, relative to the root; none outside git or before a first commit. (`Renames`) |
| `GTMTG-B18` | A merge commit counts, in the bulk reader, for the files it changed against every parent — a conflict resolved, a header dated in the merge —, as the one-file reader counts it; a file that came from one side unchanged keeps the day of that side's commit. (`AllCommitDates`) |
| `GTMTG-B19` | The paths each file had before are read from the renames git finds in the history of HEAD, followed back to the first, with the moves since HEAD, newest first; read once per root and HEAD, none outside git or before a first commit. (`PastPaths`) |
| `GTMTG-B20` | The bulk reader simplifies the history as the one-file reader does: a merge whose tree is one parent's follows that parent alone, so a merge-back that keeps the branch's tree brings in no date from the commits only the other side has. A squash reached through the second parent dated thousands of files the branch never changed. (`AllCommitDates`) |
| `GTMTG-B25` | Each file walks the history as the one-file reader walks it for that file alone: a merge that kept the file as one parent had it follows that parent only, even when the merge's tree matches neither parent, so a file the merge kept from develop does not take the day of a commit that only production's side has; the bulk reader and `git log -1 -- <file>` give the same day. (`AllCommitDates`) |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `GTMTG-X01` | The dirty count never answers 0 when it could not count: outside a repository or without git it answers a negative number. | Zero says "clean tree"; stamping a report with it without having looked is the reassuring silence, the worst kind. |
| `GTMTG-X02` | The pending-change question never answers "known" when it could not ask: outside a repository it answers not known and no change. | "The file is clean" and "there is no repository to ask" would otherwise reach the caller as the same no, and that difference decides whether there is a verdict to give. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `GTMTG-E01` | REF[GTMTG-X01]: git failing to list the tree's status is the failure X01 answers with a negative count | — | — <!-- @resilient: the failure becomes a negative count that no caller can read as a clean tree, and the report header says the tree is unknown --> |
| `GTMTG-E02` | REF[GTMTG-X02]: git failing to report a file's status is the failure X02 answers with "not known" | — | — <!-- @resilient: the failure becomes not known, which the caller distinguishes from no change and answers by giving no verdict --> |

## Dependencies

(none)

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
