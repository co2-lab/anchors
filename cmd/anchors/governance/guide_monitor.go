// @anchors
//   code: GDMNG
//   ref: GVGDG

package governance

// monitorGuide is the habit of waiting on a long process: launch it in the background, watch
// `anchors monitor`, react to each line.
const monitorGuide = `# Monitor guide (waiting on a long process without waiting for nothing)

## The problem

A test suite, a mutation run, a build or the commit hook can take many minutes. A watch that
speaks only when the process ends misses the costly cases: a process that died, or hung,
never ends — and the agent waits for nothing while the user stares at a screen that says
nothing. Measured in a project: agents sat idle from 40 minutes to 4 hours before anyone
noticed.

## The habit

1. Launch the long command in the background.
2. Watch 'anchors monitor' with your watch tool — one notification per line.
3. React to each line as it comes; do not wait for the end to look.
4. When the watch expires, start it again: the monitor resumes where it stopped, says what
   happened meanwhile, and says nothing twice.

'anchors monitor --until-done' exits when the runs it watches have all ended, with their
outcome as the last line — for a watch that should end with the work.

## The lines, and what each asks of you

- '▶ <runner> — <who>: <command>' — a run started. Note it.
- '⏸ <runner>: no output or CPU for <time>' — it hangs. Look at its output; kill it and run it
  again, or find what it waits for.
- '▶ <runner> moving again' — it was only slow.
- '☠ <runner> gone without a summary' — it died. Read its last lines, then run it again; do
  not report a result it never produced.
- '✓/✗ <runner> ended' — with its exit code or its summary. Go on, or fix what failed.
- '✓/✗ report <path>' — a test report landed, with its failures: triage them while the rest
  runs.
- '<time> running=[...] load=<n>/<cpus>' — the heartbeat. 'running=[NOTHING]' while work is
  pending means a step never started: start it. The load is how many processes, on average
  over the last minute, used or waited for a CPU: up to the number of CPUs nothing waits.
  A load marked HIGH explains timeouts — do not chase them as bugs before it falls.
  'disk=<n> free' is the free space of the project's volume.
- '⚠ disk <subject>: <what was measured>' — a limit the project declared in 'disk:' went past:
  the volume below 'warn_free', an output over its 'max', worktrees over 'max_count' or stale.
  Said once. 'anchors load --disk' says where, with a command for each place that can go;
  tell the user, and remove nothing that holds work. '✓ disk … back within' — it is over.
- '🧹 disk cleared <path> — <size> of <item>, made again with <command>' — the project allows
  that item 'clear: auto' and the volume fell below 'clear_below': the monitor removed an idle
  place. If a run needs it, make it again with the command said.
- '✗ process <name> pid <n> <why> — asked to end' — a process the project watches in 'processes:'
  went past a limit and was closed. If it was yours and still needed, start it again and say so
  to the user: its limits may be too tight. '⚠ process … — only said' — closing is off for it.
- '⚠ machine memory …' / '⚠ machine load …' — the machine went past a limit the project declared:
  heavy runs now will be slow; wait or free memory before starting one.
- 'load: waiting for <class> — held by <project> ` + "`<command>`" + ` since <hh:mm> (pid N)' — the machine's
  queue (` + "`anchors machine queue`" + `) holds your command until the class has a slot: another session
  runs one of the same class. Wait. Do not kill it, run it again in parallel, or pass ` + "`--queue off`" + `
  to jump the line — off is for an emergency the user asks for. A loop that must not block runs
  with ` + "`--queue try`" + `: a full class exits 75 with a JSON line naming who holds it; try again later.
- 'load: <class> ` + "`<command>`" + ` turned heavy (…)' — an ` + "`auto`" + ` class: your run passed its time, CPU or memory
  and now holds the class's slot; the next ones of the class wait behind it.

## What the monitor sees

- Anchors' own long commands (test, mutation, check, verify — the commit hook —, map build,
  docs build, ingest) record their runs, with their exit.
- The agent's background commands, when the agent hook is installed ('anchors install-hooks
  --agent', or '--agent --user'): their command line and the file their output goes to. A
  foreground command is no run of the hook's: a long one is seen in the process table.
- 'anchors monitor run -- <command>' records anything else, with its output and its exit.
- Anything else a runner recognizes under the project — jest, vitest, go test, pytest,
  maestro, playwright, stryker —, from the process table. How such a process ended is known
  only from its output's summary.

The user sees the same in 'anchors status', under "Running".

## A panel of the project

A panel that shows the board, the checks, the runs, the branches, the progress and the roadmap
reads them in one process: 'anchors panel --json' writes anchors.panel/v1, each part the
document its own command writes, unchanged — the board (open and resolved in 7 days, at most
500 tickets), 'check --last', 'check --last=changed', 'check --last --ci', 'monitor runs',
'branch flow', 'progress' and 'roadmap'. A part with nothing to say is in "errors" with why, and
the others are written; "took" says how long each took. '--only' / '--skip' choose the parts,
'--offline' asks the CI nothing. Running the eight commands loads the map eight times.

The map read is kept in .anchors/cache/ while the map, its signals and their deltas stay as they
were, and 'branch flow' keeps there whether a branch's content is already carried, by commit:
the second read of a large project costs a fraction of the first. ANCHORS_MAP_CACHE=off turns the
map's cache off.

## Without the agent hook

The hook is optional, and a project may keep its settings unwritten. Without it the monitor
still sees Anchors' own long commands, with their exit; whatever a runner recognizes under the
project, from the process table; the test reports landing; and the heartbeat. What it loses is
what only the hook knows of the agent's background commands: the file their output goes to —
so a runner's end is read from its summary only when 'anchors monitor run --' wraps it —, and
the commands no runner recognizes, which it does not see at all. To keep the
project's settings untouched and still have the hook, install it in your own settings:
'anchors install-hooks --agent --user' — it records nothing outside a project with an
anchors.yaml.

## Timing

The defaults — read every 30s, heartbeat every 5m, a run stalled after its runner's quiet
time — come from the code; a 'monitor:' block in anchors.yaml changes them, and the flags
('--every', '--heartbeat', '--progress', '--stall') override both. A project declares its own
runners there too: the pattern of the command line, its quiet time, and the patterns of its
output that say it passed, failed or advanced.
`
