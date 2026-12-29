# language: en
# @anchors
#   code: MNFTR
#   ref: MNTRS
#   layer: feature

@MNTRS
Feature: RunMonitor — reading the project's runs tick by tick: what started, stalled, died, ended, and what runs

  @MNTRS-B01 @unit-level
  Scenario: A runner under the project that no record accounts for is a run found running
    Given an npx jest with a node worker under the project, a jest of another folder, the monitor itself, an anchors run wrapper, and a shell running a recorded anchors check
    When a tick reads them
    Then one run starts — the npx jest —, recorded by the process table, and the others are no run

  @MNTRS-B02 @unit-level
  Scenario: A quiet run is stalled once, and moving again is said
    Given a run whose CPU, output and processes do not change past its quiet time, a child of it ending meanwhile
    When ticks read it, and then a new process appears under it
    Then one stalled line is given, and then a line saying it moves again

  @MNTRS-B03 @unit-level
  Scenario: A run that ended is said once, by its exit, its summary, or nothing
    Given runs with an exit record, with a summary in their output, with an output cut short, with a launcher that never recorded the end, and seen only by the process table
    When their processes are gone
    Then each ends by its exit, its summary, as died with its last lines, as died, and as ended with its exit unknown
    And a command of the agent the monitor never saw running is said to have ended before the monitor saw it

  @MNTRS-B04 @unit-level
  Scenario: A command of the agent takes the process that runs its program
    Given a record of the agent for "cd app && npx jest --ci" and the jest process under the project
    When a tick reads them
    Then the record takes the process — or, for a maestro flow, the maestro process its runner recognizes —, and a command no process runs ends once its output stops growing

  @MNTRS-B05 @unit-level
  Scenario: A report that landed is said with its failures
    Given a report there before the monitor's memory began, one modified after, and one emptied mid-run then written with tests
    When ticks read them
    Then the second is a line with its tests, failures and first failure, and the emptied one only once it holds tests

  @MNTRS-B06 @unit-level
  Scenario: The heartbeat says what runs, what ended, and the load
    Given one running run, one stalled, one ended since the last heartbeat, and a load above the CPUs
    When the heartbeat is due, and then with nothing running
    Then the line names them, counts the ended one and marks the load HIGH, and then says NOTHING

  @MNTRS-B07 @unit-level
  Scenario: A re-armed monitor says what happened meanwhile, once
    Given a monitor that saw a run, wrote its memory and stopped
    When the run dies while nobody watches, and a monitor with the memory reloaded reads twice
    Then the death is its first line, and the second reading says nothing of it

  @MNTRS-B08 @unit-level
  Scenario: Progress is sparse
    Given a run whose output has progress marks
    When ticks read it within the progress interval and past it
    Then one progress line is given past the interval only

  @MNTRS-B09 @unit-level
  Scenario: The settings are the defaults, then the project's block
    Given no block, then a block with timing, a jest and a seed runner, a report and bounds, then values that do not read
    When the settings are read
    Then the defaults, then the project's values first, then an error naming each bad key

  @MNTRS-B10 @unit-level
  Scenario: An output's end gives its verdict, its summary and its last lines
    Given outputs ending with a failure beside a pass, with a pass, and with neither
    When their verdicts are read
    Then failed, passed and nothing, with the summary line and the last lines

  @MNTRS-B11 @unit-level
  Scenario: Reports are read by their globs
    Given a JUnit report with a failure
    When the reports are read, and then read again knowing its time
    Then it is parsed the first time and given with its time alone the second

  @MNTRS-B12 @unit-level
  Scenario: Anchors' own commands are known by themselves, and the examples recognize the common runners
    Given an anchors command and a jest one, and command lines of the common runners and one of none
    When their runner is asked of Anchors' own, and of the examples
    Then Anchors' own knows only the anchors command, and the examples recognize each with its kind, the last none

  @MNTRS-B13 @unit-level
  Scenario: A command is recognized and shown by its first line
    Given a heredoc file edit that mentions jest in its body, and a long first line
    When its runner and its brief are read
    Then it is no jest run, and it shows its first line cut, with the lines it left out

  @MNTRS-I01 @unit-level
  Scenario: Every run that ended is said once
    Given runs ending in each way across ticks and a reloaded memory
    When the end lines are counted
    Then each run has exactly one

  @MNTRS-E01 @unit-level
  Scenario: A monitor value that does not read is an error naming its key
    Given a monitor block whose heartbeat does not read
    When the settings are read
    Then the error names monitor.heartbeat

  @MNTRS-B14 @unit-level
  Scenario: A check with nothing to confront is no failure
    Given Anchors' check ended with exit 3, Anchors' check ended with exit 1, and a wrapped go test ended with exit 3
    When each ending is said
    Then the first reads nothing to confront, with no failure mark, and the others read as failures

  @MNTRS-B15 @unit-level
  Scenario: The action level keeps what calls for a reaction
    Given a death, a stall, a start, a progress mark, reports passing and failing, runs ending by Anchors, by the agent and before the monitor saw them, and heartbeats idle, busy and with a high load
    When each is filtered at the action level
    Then the death, the stall, the failing report, the failure and the agent's run go out; idle and high load go out once each, and again after they stopped and came back

  @MNTRS-B16 @unit-level
  Scenario: A subagent lives by its transcript and waits on its own commands
    Given a subagent's run, its transcript quiet, first with a command of its own alive and then without
    When the monitor ticks past the agent stall time, then the subagent's record ends
    Then it is not stalled while its command runs, it is stalled after, and it ends with its last message

  @MNTRS-B17 @unit-level
  Scenario: The machine is overloaded when the load passes the CPUs and the CPUs are busy
    Given the load at 10 on 10 CPUs 65% busy, at 12 on CPUs 65% and 95% busy, at 12 with the CPUs not measured yet, at 25 with the CPUs 40% busy, and two readings of the processes' CPU seconds
    When the machine's state and the CPUs' use are read
    Then only the load past the CPUs with the CPUs 95% busy, or not measured, or past twice the CPUs, is overloaded, and the use is 50%, never past 100

  @MNTRS-B18 @unit-level
  Scenario: Each watcher keeps a memory of its own
    Given two watchers of one tree saving their state at the same time, and an unnamed one
    When each state is read back and the runs are listed
    Then each watcher reads its own, no write fails, and no state is listed as a run

  @MNTRS-B19 @unit-level
  Scenario: One read finds a pid-less run's process, and a command's stall
    Given a sleep running under the project, and a runner declaring its own stall
    When the run's process is located and the stalls of two commands asked
    Then the sleep's process is found, a claimed one is not, and the runner's stall wins over the timing's

  @MNTRS-B20 @unit-level
  Scenario: An ancestor outside the project naming the program does not hide the run
    Given a shell outside the project whose script names sleep, launching under the project a test that runs "sleep 37"
    When the run "sleep 37" is located
    Then the sleep under the project is found

  @MNTRS-B21 @unit-level
  Scenario: The heartbeat says the volume's free space
    Given a tick that read 50 GB free on the project's volume
    When the heartbeat is said
    Then it carries the free space beside the load

  @MNTRS-B22 @unit-level
  Scenario: A disk limit past is said once, and again when it is back
    Given a project warned below 20 GB free
    When three ticks read 10 GB, 9 GB and 30 GB free
    Then the first says the limit past, the second says nothing, and the third says it is back within

  @MNTRS-B23 @unit-level
  Scenario: The disk is measured again when its measure is old, once per interval
    Given a project declaring disk, measured seven hours ago, with the interval at six
    When two ticks run, and when the interval is off
    Then the first starts a measure, the second does not, and with the interval off none starts

  @MNTRS-B24 @unit-level
  Scenario: Below the clearing threshold the monitor clears, and says each removal
    Given a project allowing clear auto with clear_below at 10 GB, and a removal recorded
    When ticks read 5 GB free, again a minute later, and with no item allowing it
    Then the first starts a clearing and says the removal, the second starts none, and without an item allowing it none starts

  @MNTRS-B25 @unit-level
  Scenario: A watched process past a limit is found, only the project's
    Given processes matching a pattern — one past max_age, one over max_cpu for the sustained window, one over it only for a moment, one outside the project, and the monitor's own parent
    When the processes are watched
    Then the old one and the sustained one are found, and none of the others

  @MNTRS-B26 @unit-level
  Scenario: A process past a limit is asked to end, then forced, and recorded
    Given a process past its limit with clear auto, and another with clear never
    When ticks pass, the second after the grace
    Then the first is asked to end and recorded, then forced, and the second is only said, once

  @MNTRS-B27 @unit-level
  Scenario: A machine limit past is said once, and again when it is back
    Given a machine warned below 10% free memory
    When ticks read 5%, 4% and 20% free
    Then the first says it, the second says nothing, and the third says it is back within

  @MNTRS-B28 @unit-level
  Scenario: The watched processes are said with their limits for this machine
    Given a kind with limits in tiers and a process of the project it matches
    When the rows are asked on a machine of 8 CPUs
    Then the process is said with its age and memory, and the limit with the tier it came from

  @MNTRS-B29 @unit-level
  Scenario: A shell whose script only cites the pattern is not watched
    Given a sleep run by a zsh -c whose text names it, shells with options before their -c, and a shell running a script file
    When a pattern naming them is read against each
    Then the sleep and the script file match, and no shell given text does
