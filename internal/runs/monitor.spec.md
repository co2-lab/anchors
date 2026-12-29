<!-- @anchors
  code: MNTRS
  layer: infra
-->
# RunMonitor — reading the project's runs tick by tick: what started, stalled, died, ended, and what runs

> **Code**: `MNTRS`

## Overview

Each tick, the monitor reads a snapshot — the time, the system's processes, the records of the
runs, the load, the test reports — against what it remembers, and returns the events that call
for a reaction, and the records to write. A run is a record a
launcher wrote, or a process under the project that a runner recognizes. A run moves while its
CPU time advances, its output grows or new processes appear under it; it is stalled when none
of that happens for its runner's quiet time; it ended when its process is gone or its record
says so — and how it ended comes from its exit, its output's summary, or nothing. The memory
survives the watch: a re-armed monitor resumes it. Runners — how a kind of process reads, and
how its output says it passed, failed or advanced — have defaults and come from the project's
configuration too.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the snapshot | the processes listed in one reading, the records, the reports | — | the caller (`anchors monitor`) |
| the monitor's state | the state a previous tick wrote, or none | a state another tool wrote | this unit: an unreadable state is a fresh start |
| the `monitor:` block | durations in Go's form, patterns as Go regular expressions | — | this unit: one that does not read is an error naming it |

## Effects

| Effect | Description |
| --- | --- |
| `MNTRS-B01` | A process under the project that a runner recognizes and no record accounts for is a run found running: a started line and a record by the process table. A launcher and the workers it starts are one run — the topmost; a process of another folder, the monitor and what is above it, Anchors' own wrapping and watching processes, and the launcher of a process a run already accounts for — the shell its command was typed in — are no run. (`Tick`, `projectRunners`, `launchesClaimed`) |
| `MNTRS-B02` | A run whose CPU time did not advance, whose output did not grow and under which no new process appeared for its runner's quiet time — the default one when it has no runner — gives one stalled line; when it moves again, a line says so. A process under it that ended is no sign of life. |
| `MNTRS-B03` | A run that ended is said once: with its exit code when its record has one; by its output's summary when it does not; as died, with its output's last lines, when the output ends without a summary or when its launcher was to record its exit and did not; and as ended with its exit unknown when only the process table knew of it; a command of the agent the monitor never saw running — launched and gone while none ran — is said to have ended before the monitor saw it, with when it was launched. (`endOf`) |
| `MNTRS-B04` | A record of the agent takes the topmost process under the project that runs the program its command's first line names, past the launchers in front of it, or that the same runner recognizes; a command of the agent no process runs, past its first tick, ended once its output — when known — stopped growing. (`findProcess`, `firstWord`) |
| `MNTRS-B05` | A test report modified since the last reading is a line with its tests, its failures and the first failure; a report already there before the monitor's memory began is no event, and neither is one that holds no test — emptied by a runner that writes it at the end, or cut short —: it is said once it holds tests. |
| `MNTRS-B06` | Every heartbeat, a line says what runs — by name, the stalled marked —, or `running=[NOTHING]`; how many runs ended since the last heartbeat; and the load against the number of CPUs (`load=8.4/10`) with the CPUs' use (`cpu=65%`), marked HIGH when the machine is overloaded (MNTRS-B17) — processes wait for a CPU. |
| `MNTRS-B07` | The memory is kept between watches: a re-armed monitor says once what happened while nobody watched — a death included — and repeats nothing; a run that ended before the memory began is old news. (`LoadState`, `SaveState`) |
| `MNTRS-B08` | A run whose runner reads progress gives, at most once per progress interval, a line counting the progress marks in the end of its output. |
| `MNTRS-B09` | The settings are the defaults — a tick of 30s, a heartbeat of 5m, progress every 5m, a quiet time of 5m, no progress summary, Anchors' own runners, 50 ended runs within 7 days —, then the project's `monitor:` block: its timing, the progress summary turned on and its `summary_every`, the `level` (all or action), the `idle` time of a held task (10m by default, or off), its runners read first and replacing one of Anchors' of the same name, its reports beside the suites' JUnit reports, and its bounds. A duration or a pattern that does not read, a level other than all or action, an idle neither a duration nor off, or a runner with no match, is an error naming it. (`Configure`, `DefaultTiming`, `CheckLevel`) |
| `MNTRS-B10` | An output's end says failed when the runner's failure pattern is in it — even beside a pass —, passed when only the pass pattern is, and nothing when neither is; its summary line is the line carrying the verdict, and its last lines are the last non-blank ones. Reading an output gives its size and its end. (`Verdict`, `SummaryLine`, `LastLines`, `ReadOutput`) |
| `MNTRS-B11` | Reading the reports the globs find gives each one's path from the root and its time; a report modified since its known time is parsed for its tests, failures and first failure. (`ReadReports`) |
| `MNTRS-B12` | The monitor knows by itself only Anchors' long commands; every other tool is the project's `monitor.runners`, and the examples (`config.ExampleRunners`) recognize jest, vitest, go test, pytest, maestro, playwright, stryker and gremlins, each with its kind and quiet time; a command line no runner matches has none. (`OwnRunners`, `CompileRunners`, `RunnerFor`) |
| `MNTRS-B13` | A command is recognized by its first line only — what a heredoc carries after it is no command —, and a line of the monitor shows it by that line, cut at a hundred characters, with how many lines it left out (`[+N lines]`). (`FirstLine`, `Brief`) |
| `MNTRS-B14` | An `anchors check` or `anchors verify` run of Anchors' own that ended with exit 3 — nothing to confront — is said with `·` and "nothing to confront", not as a failure; exit 3 of any other run, or another exit of these, is said as usual. (`NothingToConfront`, `ExitNothingToConfront`) |
| `MNTRS-B15` | At the action level an event goes out when it calls for a reaction: a death, a stall and its end, a failure of any run, a run the agent or `monitor run` launched ending either way (not one that ended before the monitor saw it), a report with failures; a start, a progress mark, a passing report and Anchors' own passing runs stay out; the heartbeat goes out only when the project fell idle or the load is high, each once per stretch, said again after the state changed. (`ForAction`, `NoteState`, `LevelAll`, `LevelAction`) |
| `MNTRS-B16` | A subagent's run has no process: it lives until its record ends, moves while its transcript grows, and is stalled only when its transcript stayed quiet for the agent stall time (10m, or `monitor.idle`) with no command of its own alive — while one is, it waits, and the command is the one watched; it ends as `⏹ <name> ended (<time>) — <its last message>`. (`KindAgent`) |
| `MNTRS-B17` | The CPUs' use since the last tick is measured from the CPU seconds of every process (`cpu=65%`), never above 100, nothing on the first reading; the machine is overloaded — the heartbeat's `HIGH`, the action level's high load — when the load passes the CPUs and the CPUs are at least 90% busy, or, before the CPUs are measured, on the load alone; a load past twice the CPUs is overload whatever their use, which errs low. (`Overloaded`, `MeasureBusy`, `BusyThreshold`) |
| `MNTRS-B18` | Each watcher keeps a memory of its own — `monitor.<watcher>.json`, the watcher its `ANCHORS_SESSION`, `monitor.json` with none —, written through a temporary file of its own: two monitors of one tree neither take each other's file nor silence each other's events, and no watcher's state is read as a run. (`LoadState`, `SaveState`) |
| `MNTRS-B19` | Outside a tick, one read of the process table finds the process of each run recorded with none, as a tick does, skipping the processes other runs hold and Anchors itself; and the stall a run's command gets is its runner's own, else the timing's. (`Locate`, `StallAfter`) |
| `MNTRS-B20` | A run is located at the topmost process under the project that runs its program: an ancestor running it counts only when it is under the project too, so a shell outside it whose script merely names the program does not hide the run it launched. (`findProcess`) |
| `MNTRS-B21` | The heartbeat says the free space of the project's volume beside the load. (`heartbeat`) |
| `MNTRS-B22` | Each disk limit the project declared that the volume or the saved measure goes past is said once, while it lasts, and said again when it is back within — the free space read on every tick, the rest from the saved measure. (`DiskTick`) |
| `MNTRS-B23` | A project that declares `disk:` has its disk measured again when the saved measure is older than `monitor.disk_every` (default 6h, `off` never), apart from the monitor and at a low priority; a measure started and not yet saved is not started again within that interval. (`DiskTick`, `Configure`, `diskApart`) |
| `MNTRS-B24` | When the volume falls below `clear_below` and the project allows an item `clear: auto`, the monitor starts the automatic clearing apart, at most once per 30 minutes while it stays below; each removal recorded since its last tick is said, with how the place is made again. (`DiskTickClearing`, `diskApart`) |
| `MNTRS-B25` | A process of the project — its folder under the root or one of its worktrees — whose command line a declared pattern matches is past a limit when it lived past `max_age`, or stayed over `max_memory` or `max_cpu`, read for this machine, for the whole `sustained` window; the monitor and what it runs under, and a process whose folder the system does not say, are never watched. (`WatchProcs`) |
| `MNTRS-B26` | A process past a limit is asked to end, said and recorded, and ended by force when it is still there after 10 seconds; with `clear: never`, or where the system does not say the processes' folders, it is only said, once. (`ProcLines`, `Terminate`, `Kill`) |
| `MNTRS-B27` | Each machine limit the project declared — free memory below `warn_free_memory`, the load past `warn_load` — is said once while it lasts, and again when it is back within. (`MachineTick`) |
| `MNTRS-B28` | The project's watched processes are said with their age, memory and limits as they read on this machine, each limit with the tier it came from. (`ProcRows`, `LimitsFor`, `ReadProcRows`) |
| `MNTRS-B29` | A pattern reads a process's own command line: of a shell given its script as text (`-c`), the shell and its options, never the text — what it names runs as a process of its own, and the shell may be an agent's that only cites it; a shell running a script file is read whole. (`ownCommand`, `WatchedPIDs`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `MNTRS-I01` | Every run that ended is said, and said once: across ticks and re-armed monitors, no ended run is silent and none is repeated. | ends runs in each of the four ways across ticks and a reloaded state, and counts the end lines of each |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MNTRS-E01` | A `monitor:` value that does not read — a duration that is not positive, a pattern that does not compile. | The settings are not read, and the error names the key. | A monitor running on a value it guessed would stall or flood without anyone knowing why. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
