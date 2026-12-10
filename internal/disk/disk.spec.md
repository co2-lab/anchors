<!-- @anchors
  code: DSKIX
  updated_at: 2026-12-10
  layer: infra
-->
# Disk — what a project holds on disk, measured and saved

> **Code**: `DSKIX`

## Overview

Measures what the project declares in `disk:` (DiskWatch): the free space of its volume, read
live; each declared output in the project and in each worktree, with how much of it is idle; and
the worktrees — git's own list and the folders the project names —, each with its size, its last
activity and what in it exists nowhere else. Walking every file of a project with a hundred
worktrees takes minutes, so the measure is saved in `.anchors/disk.json`, and what reads it
often reads the saved one.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project's root | a folder on a readable volume | a path that does not exist | this unit: the volume read fails (`DSKIX-E01`) |
| the declaration | a `disk:` block as DiskWatch reads it, or none | — | DiskWatch (DSWTD): the configuration does not load otherwise |
| the saved measure | `.anchors/disk.json` as this unit writes it, or none | a file that does not parse | this unit (`DSKIX-E03`) |

## Effects

| Effect | Description |
| --- | --- |
| `DSKIX-B01` | The free and the total space of the project's volume are read live, on every operating system. (`Free`) |
| `DSKIX-B02` | Each declared output is measured where its paths match, in the project and inside each worktree, each place once — a match is not walked into again —, with its size, its newest file, and the bytes untouched past the item's idle window; a repository's `.git` is left out. (`Measure`, `walk`) |
| `DSKIX-B03` | The worktrees are git's list without the main one, and the folders the declared paths find, each once; each says its branch, its size, its last activity — the newest of its files and its last commit — and what in it exists nowhere else: changes not committed, a merge open, commits no remote has. A folder with no repository is listed as such. (`worktreesOf`, `inspect`) |
| `DSKIX-B04` | The measure is saved and read back as it was; none saved reads as none. (`Save`, `Load`, `File`) |
| `DSKIX-B05` | Past a declared limit, a warning says what was measured against what was declared: the volume below `warn_free`, an item over its `max` with the largest places and how each is made again, worktrees over `max_count`, and the worktrees stale past the window with how many hold pending work — a command to remove each stale one, never for one with work pending. (`Warnings`) |
| `DSKIX-B06` | The measure is said as lines: the volume, when it was measured, each item with its level and idle share, and the worktrees, largest first, with their state. (`Lines`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DSKIX-E01` | The volume cannot be read — the root does not exist —, or a path inside the tree cannot be read while it is walked. | The volume read returns the error; a path that cannot be read is left out and the rest is measured. | A file that vanished during a walk of minutes must not lose the whole measure; a root that is not there has no volume to say. |
| `DSKIX-E02` | A worktree's repository does not answer git. | The worktree is listed with `unreadable` among what it holds pending. | Unknown is not clean: a worktree read as clean is one a command suggests removing. |
| `DSKIX-E03` | The saved measure does not parse. | Reading it returns the error. | A measure read wrong would say a limit is fine when it is not; whoever reads says the error, or measures again. |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `DSKIX-X01` | Does not remove anything: measuring leaves every file where it was. | It says and suggests. A removal decided by a measurement would take work that exists nowhere else; the clearing, when it comes, is declared by the project and bounded. |
| `DSKIX-X02` | Does not know any stack's outputs. | `node_modules` and `target` are a stack's; the project names what it writes. |
