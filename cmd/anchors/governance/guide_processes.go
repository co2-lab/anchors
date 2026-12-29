// @anchors
//   code: GPCGC
//   ref: GVGDG

package governance

// processesGuide says how a project declares the processes it starts, so Anchors closes the
// ones it forgot.
const processesGuide = `# Processes guide (what the project starts, and what it forgets running)

## The problem

A project starts processes that outlive their purpose: a test runner's workers that never exit,
a dev server left from yesterday, a watcher started by an agent that moved on. Each holds memory
and CPU, and the suites that run next go slow or time out with nothing saying why.

The processes are the stack's, so Anchors knows none by itself. The project names them in
` + "`processes:`" + `, with the limits past which one is stuck or runaway.

## Declaring

` + "```yaml" + `
processes:
  watch:
    - name: test workers
      pattern: '^\S*node( -\S+)* \S*/jest-worker/'  # a regular expression on the command line
      max_age: 2h                 # how long it may live
      max_memory: 25%             # of the machine's memory — or a size: 4GB
      max_cpu:                    # CPUs it may keep busy, by the machine it runs on
        - when: {cpus: "<=2"}
          value: 1
        - when: {cpus: ">6"}
          value: 4
        - value: 2                # the default tier
      sustained: 5m               # over max_memory or max_cpu this long to count (default 5m)
      clear: auto                 # the default: close it; never only says
  machine:
    warn_free_memory: 10%         # warn below this free memory
    warn_load: 100%               # warn past this load, in CPUs — here, as many as the machine has
` + "```" + `

Every limit is one value (` + "`2`" + `, ` + "`4GB`" + `), a share of the machine (` + "`50%`" + `), or tiers: the first whose
` + "`when`" + ` holds on this machine wins — ` + "`cpus`" + ` and ` + "`memory`" + ` with ` + "`<=`" + `, ` + "`<`" + `, ` + "`>=`" + `, ` + "`>`" + ` —, and one with no
` + "`when`" + ` is the default. The same limits work on a laptop and on a server.

## Writing the pattern

What a pattern matches is closed, so anchor it at the program: ` + "`^\\S*node( -\\S+)* \\S*/jest-worker/`" + `
is node running a file of that package. A bare ` + "`jest-worker`" + ` also matches any command that only cites
the name — an agent whose prompt says it, a log being followed —, and ` + "`anchors doctor`" + ` observes it.

The text a shell takes after ` + "`-c`" + ` (sh, bash, zsh, dash, ksh, fish) is not read: what it runs is a
process of its own, matched by itself, and the shell may be an agent's. ` + "`anchors load --procs`" + ` shows
what the patterns match now; try a new one with ` + "`clear: never`" + `.

## What happens

- ` + "`anchors monitor`" + ` reads the processes on each tick. A process of the project — its folder under the
  root or one of its worktrees — whose command line a pattern matches is past a limit when it lived
  past ` + "`max_age`" + `, or stayed over ` + "`max_memory`" + ` or ` + "`max_cpu`" + ` for the whole ` + "`sustained`" + ` window.
- The memory is what the process answers for, compressed and swapped out included — the physical
  footprint on macOS, resident plus swap on Linux —: under pressure the resident part shrinks just
  when the process weighs most. Elsewhere it is the resident memory.
- Each limit is of one process: several of a kind, each within it, are past none.
- With ` + "`clear: auto`" + ` (the default) it is asked to end, and ended by force 10 seconds later if it is
  still there; the monitor says so ("✗ process …") and records it in ` + "`.anchors/procs-closed.jsonl`" + `.
  With ` + "`clear: never`" + ` it is only said, once.
- Never closed: the monitor itself and what it runs under, a process outside the project, and — on a
  system that does not say the processes' folders, as Windows — any process: there it is only said.
- The machine's limits only warn: "⚠ machine …" once, "✓ machine … back within" when it is over.
- ` + "`anchors load --procs`" + ` says the machine, each kind's limits as they read on it (with the tier), and
  the project's watched processes with their age and memory. ` + "`anchors doctor`" + ` warns about the ones
  past their age.
`
