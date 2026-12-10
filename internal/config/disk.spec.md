<!-- @anchors
  code: DSWTD
  updated_at: 2026-12-10
  layer: config
-->
# DiskWatch — what the project writes on disk and asks Anchors to watch

> **Code**: `DSWTD`

## Overview

A project writes more than its source: dependencies, builds, caches, worktrees. The stack decides
what they are, so Anchors knows none by itself: the project names them in `disk:`, each with its
level on a ruler of importance, and where its worktrees live. Measured on a machine: 113 worktrees
of one project, 4 GB each, filled a disk with nothing saying so.

```yaml
disk:
  warn_free: 20GB
  watch:
    - name: dependencies
      paths: ['**/node_modules']
      level: build
      regenerate: pnpm install
      max: 10GB
      idle: 3d
  worktrees:
    paths: ['../wt/*']
    stale: 3d
    max_count: 20
```

The block is apart from `load:`, whose presence turns the run queue on: a project that watches its
disk does not queue its runs by doing so.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `disk.warn_free`, `disk.clear_below`, `watch[].max` | a Limit (LMTSI) of bytes: a size (`20GB`), a share of the volume (`10%`), or tiers by the machine | a value that does not read as one | this unit: refuses the configuration (`DSWTD-E01`) |
| `watch[].name` | a name, once | empty, or declared twice | this unit (`DSWTD-E01`) |
| `watch[].paths` | globs inside the project | none, an invalid glob, an absolute path or one that leaves the project | this unit (`DSWTD-E01`) |
| `watch[].level` | `cache`, `build`, `record`, `work`; empty is `record` | anything else | this unit (`DSWTD-E01`) |
| `watch[].clear` | `auto` for a `cache` or `build`, `never`, or empty | `auto` on a `record` or `work`, any other word | this unit (`DSWTD-E01`) |
| `disk.clear_below` | a size at or under `warn_free`; required when an item allows `clear: auto` | above `warn_free`, absent with an item that allows it | this unit (`DSWTD-E01`) |
| `watch[].idle`, `worktrees.stale` | `Nd` or a duration (`12h`) | anything else | this unit (`DSWTD-E01`) |
| `worktrees.paths` | folder globs, relative to the root (`../wt/*`) | an empty or invalid glob | this unit (`DSWTD-E01`) |
| `worktrees.max_count` | a count, 0 for none | a negative number | this unit (`DSWTD-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `DSWTD-B01` | The project declares the outputs it writes, each with where it lies, its level, how it is made again, its limit and its idle window, and where its worktrees live with their limits. (`DiskWatch`, `DiskItem`, `DiskWorktrees`) |
| `DSWTD-B02` | The ruler of importance is cache < build < record < work, least important first; an item with no level is `record` — what nobody classified is kept and warned about, never taken for disposable. (`DiskLevels`, `DiskLevel`, `DiskLevelRank`) |
| `DSWTD-B03` | What the project leaves unsaid takes the default: 20 GB of free space, 3 days to idle and to stale. (`WarnFreeBytes`, `IdleFor`, `StaleFor`) |
| `DSWTD-B04` | An item allows Anchors to clear its idle places on its own with `clear: auto`, only as a `cache` or a `build`; the project then says below how much free space the clearing starts, `clear_below`, at or under `warn_free`. (`AutoClear`, `Clearable`, `ClearBelowBytes`) |
| `DSWTD-B05` | The free-space limits and an item's `max` are read against the machine and the volume: a share is of the volume, and a tier is picked by the machine's CPUs and memory. (`WarnFreeBytes`, `ClearBelowBytes`, `MaxBytes`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DSWTD-E01` | A size, a window, a level, a name or a path the domain does not accept. | The configuration does not load, naming the key. | A limit that does not read warns on nothing, and a path outside the project would have Anchors measure — and one day clear — what is not the project's. |
