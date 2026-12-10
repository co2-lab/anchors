// @anchors
//   code: GDCGD
//   ref: GVGDG

package governance

// diskGuide says how a project declares what it writes on disk, so Anchors watches it.
const diskGuide = `# Disk guide (what the project writes, and how much of it can go)

## The problem

A project writes more than its source: the dependencies its package manager installs, the
builds its compiler leaves, the caches its tools keep, the worktrees its agents create. None of
it is versioned, all of it grows, and nothing says so until the system warns that the disk is
full. Measured on a machine: 113 worktrees of one project, 4 GB each, held 450 GB.

The outputs are the stack's, so Anchors knows none of them by itself. The project names them in
` + "`disk:`" + `, and Anchors measures, saves the measure and warns.

## Declaring

` + "```yaml" + `
disk:
  warn_free: 20GB                 # warn when the volume has less free (default 20GB)
  watch:
    - name: dependencies
      paths: ['**/node_modules']  # globs inside the project, and inside each worktree
      level: build                # on the ruler below
      regenerate: pnpm install    # said beside each suggestion to remove it
      max: 10GB                   # optional: warn above it
      idle: 3d                    # untouched this long counts as idle (default 3d)
    - name: test cache
      paths: ['coverage', '.jest-cache']
      level: cache
  worktrees:
    paths: ['../wt/*']            # where worktrees live, beyond ` + "`git worktree list`" + `
    stale: 3d                     # untouched this long is listed (default 3d)
    max_count: 20                 # optional: warn above it
` + "```" + `

Each limit — ` + "`warn_free`" + `, ` + "`clear_below`" + `, ` + "`max`" + ` — is a size, a share of the volume (` + "`10%`" + `), or tiers
by the machine (` + "`- when: {memory: \">=32GB\"} value: 50GB`" + `), the first that holds winning:
` + "`anchors guide processes`" + ` says how tiers read.

## The ruler of importance

Each item says how much it matters, least important first:

| level | what it is | example |
| --- | --- | --- |
| ` + "`cache`" + ` | remakes itself, cheaply | a test runner's cache, coverage output |
| ` + "`build`" + ` | remade by a command, at a cost | dependencies, compiler output |
| ` + "`record`" + ` | evidence or logs someone may read | mutation reports, run logs |
| ` + "`work`" + ` | may hold what exists nowhere else | worktrees, an agent's output folders |

An item with no level is ` + "`record`" + `: what nobody classified is kept and warned about, never
taken for disposable. A worktree is always ` + "`work`" + `: one with changes not committed, commits not
pushed or a merge open is never suggested for removal.

## Measuring and reading

- ` + "`anchors load --disk --measure`" + ` walks the project and its worktrees and saves the measure in
  ` + "`.anchors/disk.json`" + `. On a large project it takes minutes.
- ` + "`anchors load --disk`" + ` says the saved measure: each item, how much of it is idle, each
  worktree with its size, last activity and what in it is pending.
- ` + "`anchors doctor`" + ` warns about what is past a declared limit — the volume below ` + "`warn_free`" + `, an
  item over its ` + "`max`" + `, worktrees over ` + "`max_count`" + ` or stale — with a command for each place
  that can go and how it is made again. It reads the saved measure, and the free space live.

- ` + "`anchors monitor`" + ` says the free space in its heartbeat, a limit past once — and again when it is
  back within —, and measures the disk again, apart and at a low priority, when the saved measure
  is older than ` + "`disk_every`" + ` in the monitor block (default 6h, ` + "`off`" + ` never).

## Clearing

` + "`anchors load --disk --clear --dry-run`" + ` says what the clearing would remove and what it keeps, and
why; without ` + "`--dry-run`" + ` it removes. It takes only the idle places of a ` + "`cache`" + ` or ` + "`build`" + ` item —
the least important first, the largest first —, and each place is confronted again before it
goes: still idle, no process working in it (in a worktree, anywhere in that worktree), no file
under it tracked by git, in no worktree with work pending. Each removal is recorded in
` + "`.anchors/disk-cleared.jsonl`" + ` with how the place is made again.

To let the monitor clear on its own when the disk runs low, allow the item and say the threshold:

` + "```yaml" + `
disk:
  warn_free: 20GB
  clear_below: 10GB          # below this, the monitor clears…
  watch:
    - name: dependencies
      paths: ['**/node_modules']
      level: build
      regenerate: pnpm install
      clear: auto            # …this item's idle places, until the volume is back above warn_free
` + "```" + `

Only a ` + "`cache`" + ` or ` + "`build`" + ` may be ` + "`clear: auto`" + `; a ` + "`record`" + ` or ` + "`work`" + ` never is. The monitor says
each removal ("🧹 disk cleared …"). Without ` + "`clear: auto`" + ` Anchors only says and suggests.
`
