<!-- @anchors
  code: SNPSH
  updated_at: 2026-12-24
  layer: infra
-->
# Snapshot — a copy of the uncommitted work a command is about to discard

> **Code**: `SNPSH`

## Overview

Work lost between sessions that share a tree did not come from edits. It came from a
`git checkout --`, a restore from HEAD, or a `cp` over a file with changes of its own, and an
edit check never sees those. Before such a command runs, the files it would discard are copied
into a snapshot. `anchors snapshot restore` writes them back, and refuses to overwrite a file
someone changed after the command.

The snapshots live in the git dir of each worktree, so `git clean -fdx`, which removes ignored
files, cannot remove the copies of what it removes. They are capped in size and age.

## Rules

| Code | Rule |
| --- | --- |
| `SNPSH-B01` | The commands that discard uncommitted work are recognized, each with the files it would discard:<br>• `git checkout -- <paths>`, `git checkout <ref> -- <paths>` and `git checkout <existing paths>` discard the changed tracked files under the paths; `git checkout -f` discards every one.<br>• `git restore <paths>` discards the changed files under the paths, unless it changes only the index (`--staged` without `--worktree`).<br>• `git reset --hard`, and `git switch --discard-changes` or `-f`, discard every changed tracked file.<br>• `git stash` discards the changed tracked files, and with `-u` or `-a` the untracked ones too. `git stash drop` and `clear` discard the stashes they name.<br>• `git clean` discards what its dry run with the same flags lists. `git apply -R` discards the changed files the patch touches. `git rm` discards the changed files under its paths, unless `--cached`.<br>• `rm` discards the changed tracked files under its paths. `mv` and `cp` discard a changed tracked file they write over.<br>Any other command discards nothing. (`Discards`, `mayDiscard`, `dirtyFiles`) |
| `SNPSH-B02` | A snapshot keeps a copy of each file and the hash of its content, and the stash commits it would drop. It lives in the git dir of the worktree (`git rev-parse --git-path anchors/snapshots`), under an id ordered by time. A command with nothing to keep keeps nothing. (`Take`, `Dir`) |
| `SNPSH-B03` | Snapshots are capped at 1 GB in all and 14 days each. The older ones are pruned first, before a new one is kept. A snapshot that does not fit even then is refused (`ErrTooLarge`). (`Prune`, `DefaultLimits`) |
| `SNPSH-B04` | Once the command ran, the snapshot records the hash it left of each file. Restore writes back each kept file, and stores back each kept stash. It refuses a file whose content is neither the kept one nor what the command left, which means someone changed it after, unless forced. It also refuses one the command was never seen to leave, unless forced. A file already as kept is left alone. (`Settle`, `Restore`, `Kept`) |
| `SNPSH-B05` | Snapshots are listed with the latest first. (`List`) |

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the command | the words of one shell command, after any `VAR=value` | quoting, pipes and `&&` | the agent guard, which splits the line |
| the files | paths relative to the project root | a path outside the root | `Discards`, which gives only paths git reports or the tree holds |
| the snapshot id | an id `List` gave | any other | this unit: an unknown id is an error naming `anchors snapshot list` |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `SNPSH-E01` | The folder is not a git work tree | `Take`, `List`, `Restore` and `Prune` return the error | the snapshots live in the git dir; without one there is nowhere to keep them, and the command is not let through silently |
| `SNPSH-E02` | The files do not fit the cap | `ErrTooLarge`, with the bytes to keep, in use and the cap | a copy that cannot be taken must refuse the command, not let it run without one |

## Open Decisions

none
