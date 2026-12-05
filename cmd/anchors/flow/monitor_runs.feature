# language: en
# @anchors
#   code: MRFMN
#   ref: MNRNM
#   updated_at: 2026-12-05
#   layer: feature

@MNRNM
Feature: MonitorRuns — the long runs going now and those ended lately, in one read

  @MNRNM-B01 @unit-level
  Scenario: The report lists what runs, what ended lately and the latest end of each kind
    Given runs going, ended a minute ago, ended days ago, and a record left by a process killed long ago
    When the report is made with a window of one hour
    Then it lists by start time the going and recent ones and the latest ended test, and leaves out the older end and the stale record

  @MNRNM-B02 @unit-level
  Scenario: Each run carries its record and the stall its command gets
    Given a run with a session, an output file and no kind
    When the report is made
    Then it says the session, the output's last change, the stall, and the kind other

  @MNRNM-B03 @unit-level
  Scenario: The state is closed and the outcome normalized
    Given runs ended with exit 0, 1, -1 and none, one the monitor read as died, a stalled one and one whose process is gone
    When the report is made
    Then they read passed, failed, killed and unknown, died, stalled and alive, and died

  @MNRNM-B04 @unit-level
  Scenario: A run recorded with no process is looked for before its state is said
    Given two runs recorded with no process, one of them found in the process table
    When the report is made
    Then the found one runs with its process, the other ended unknown, and the processes other runs hold are offered as taken

  @MNRNM-B05 @unit-level
  Scenario: monitor runs --json writes the report alone
    Given a project with no run recorded
    When monitor runs --json runs, and monitor runs, and --since with a bad value
    Then stdout holds an empty report, the text says none ran, and the bad value is refused

  @MNRNM-E01 @unit-level
  Scenario: A --since that is not a duration is refused
    Given a project with no run recorded
    When monitor runs --since soon runs
    Then the command fails naming the value
