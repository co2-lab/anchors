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
