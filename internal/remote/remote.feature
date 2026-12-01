# language: en
# @anchors
#   code: RRFRM
#   ref: RMRNR
#   updated_at: 2026-11-30
#   layer: feature

@RMRNR
Feature: Remote runs

  @RMRNR-B01 @unit-level
  Scenario: A run sends HEAD, runs the command there detached with the machine's session, and brings back the reports it changed with the paths rewritten
    Given a leader repository and a machine whose anchors writes a junit report naming its folder and exits 3
    When a mutation run is sent with two declared reports
    Then it returns 3 with the session in the output, brings back the junit alone with the leader's paths, and HEAD is checked out there

  @RMRNR-B02 @unit-level
  Scenario: The user's machines are read from their file, none when it does not exist, and each workspace names the project
    Given no machines file, and then one with a machine whose path names the project
    When the machines are loaded and one not declared is asked for
    Then none come first, the workspace names the project, and the missing one is refused naming the declared

  @RMRNR-E01 @unit-level
  Scenario: A machine with another Anchors version, or a workspace with changes of its own, is refused before anything runs
    Given a machine at v1.0.0
    When a v9.9.9 leader sends a run, and when its workspace has a change after a run
    Then both are refused, naming the version and the changed file

  @RMRNR-E02 @unit-level
  Scenario: A machine with no name, ssh or path, one declared twice, or an unknown field refuses the file
    Given three machines files, each with one of those defects
    When each is loaded
    Then none loads, each naming its defect

  @RMRNR-B03 @unit-level
  Scenario: What the run printed between the last read and its end is still printed
    Given a machine whose first read of the output comes back empty, once the run has ended
    When a run is sent
    Then its output is printed all the same

  @RMRNR-B04 @unit-level
  Scenario: In git mode the run's commits are said and fetched back under a remote ref
    Given a machine whose run commits a fix and leaves a file uncommitted
    When the run is sent with bring
    Then its commit and the file left are said, and the commit is fetched under refs/remotes/ec2/<id>

  @RMRNR-B05 @unit-level
  Scenario: In files mode a differing workspace refuses the run until it is synced
    Given a plain workspace without the leader's files
    When the run is sent without sync, then with sync and bring
    Then the first is refused naming the file, and the second says the file the run changed and copies it back aside

  @RMRNR-B06 @unit-level
  Scenario: A dropped connection is said and tried again
    Given a machine whose connection drops twice while the run goes on
    When the run is sent
    Then the drop and the reach again are said, and the run's exit is returned

  @RMRNR-B07 @unit-level
  Scenario: A run is placed on the machine of its role with the most CPUs free
    Given three mutation machines, one with 2 CPUs free, one with 4 and one unreachable
    When a mutation machine is chosen
    Then the one with 4 is chosen and the unreachable one is said

  @RMRNR-B08 @unit-level
  Scenario: The script travels as base64, through WSL on a wsl machine
    Given a script with quotes and a home path
    When the ssh line is built for a Unix and a wsl machine
    Then each decodes the base64 and runs it by sh, the second through wsl
