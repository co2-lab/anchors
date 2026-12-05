# language: en
# @anchors
#   code: RLFTC
#   ref: RLSEA
#   updated_at: 2026-12-05
#   layer: feature

@RLSEA
Feature: ReleaseAndActions — the board's actions answered in the protocol anchors.board/v1

  @RLSEA-B01 @unit-level
  Scenario: In the local queue the holder releases the task it names
    Given a task claimed by w1
    When w2 releases it, then w1 releases it with --json, then it is released again
    Then w2 is refused naming w1, w1 gets the task pending and of no one, and the third is refused as not claimed

  @RLSEA-B02 @unit-level
  Scenario: In github mode the agent releases the card it holds
    Given an agent holding card #12
    When it releases #13, then its own card, then with no card held
    Then the first is refused, the second writes the ownership comment and answers the card free, and the third is refused

  @RLSEA-B03 @unit-level
  Scenario: next --json answers the claim
    Given one pending task
    When a worker claims it preferring it with --json, and another worker claims with --json
    Then the first answer holds the task assigned to the worker and the preference honored, and the second holds no ticket

  @RLSEA-B04 @unit-level
  Scenario: deliver --json answers where the delivery was recorded
    Given a local project and a changed unit
    When the delivery is recorded with --json
    Then the answer is a deliver action whose record is under changes/ and whose message names the unit

  @RLSEA-E01 @unit-level
  Scenario: release with no reason is refused
    Given a claimed task
    When it is released with no reason
    Then it is refused naming --reason

  @RLSEA-B05 @unit-level
  Scenario: next --only claims the work asked for or nothing
    Given two pending tasks
    When w1 asks only for the second, w2 asks only for it too, and then only for a task that does not exist
    Then w1 gets it, w2 is refused naming w1 with the first task still pending, and the unknown task is refused
