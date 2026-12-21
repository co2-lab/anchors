# language: en
# @anchors
#   code: AGGRX
#   ref: AGGRG
#   updated_at: 2026-12-21
#   layer: feature

@AGGRG
Feature: AgentGuard — an agent harness's hook answered before the gates spend minutes

  @AGGRG-B01 @unit-level
  Scenario: Outside a project the guard gives no answer
    Given a folder with no anchors.yaml above it
    When a commit with a bad message is announced there
    Then the guard gives no answer

  @AGGRG-B02 @unit-level
  Scenario: The session starts with the brief and where the answers are
    Given a project
    When the session starts
    Then the answer's context holds the brief and the ready command

  @AGGRG-B03 @unit-level
  Scenario: A commit whose message the commit-msg hook would refuse is denied before the gates
    Given a project with a declared gate
    When a commit is announced with a malformed subject, then with a waiver of an undeclared gate, then with a good message, then with a message built by the shell
    Then the first two are denied naming the problem, and the others are not

  @AGGRG-B04 @unit-level
  Scenario: A push that would time out is refused, and a stash is told of the tree it leaves
    Given a project
    When a push with the default timeout, a push with a long timeout, a push in the background and a stash are announced
    Then the first push is denied saying the timeout, the others pass, and the stash's context says it ran

  @AGGRG-B05 @unit-level
  Scenario: After a merge the map build is recalled
    Given a project
    When a merge has run
    Then the answer's context says anchors map build

  @AGGRG-B06 @unit-level
  Scenario: The shell line is read loosely
    Given lines with assignments, -C, quotes and chained commands
    When the git commands are read
    Then each git subcommand is found with its words, and other commands are not

  @AGGRG-E01 @unit-level
  Scenario: Input that is not the hook's JSON gets no answer
    Given stdin that is not JSON
    When the command runs
    Then it prints nothing and succeeds

  @AGGRG-B07 @unit-level
  Scenario: A session with no Anchors identity gets one of its own
    Given the harness's environment file, and no ANCHORS_SESSION
    When the session starts
    Then the file exports ANCHORS_SESSION as claude and the session id's first letters, and a session already named is left alone
