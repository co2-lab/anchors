# language: en
# @anchors
#   code: FLFTG
#   ref: FLMVE
#   updated_at: 2026-12-14
#   layer: feature

@FLMVE
Feature: FlowMove — whether a card may make a move of its flow

  @FLMVE-B01 @unit-level
  Scenario: The move is named by its id or its column
    Given a card in in-review of Anchors' own flow
    When the move is asked by id, by a column one move goes to, and to a column no move goes to
    Then the first two resolve and the third is refused listing the moves from here

  @FLMVE-B02 @unit-level
  Scenario: A card waiting for a person does not move
    Given a card flagged needs-user
    When a move is asked
    Then it is refused saying to answer first

  @FLMVE-B03 @unit-level
  Scenario: Who may move, and a review by whoever implemented
    Given a move only a person may make, and a review column
    When an agent asks the first, and the implementer asks the second
    Then both are refused, naming who may

  @FLMVE-B04 @unit-level
  Scenario: WIP and branches
    Given a column at its WIP limit, a column asking a branch with the card's id, and a flow worked only on hotfix branches
    When cards move on a feature branch
    Then each refusal names the limit or the branch asked

  @FLMVE-B05 @unit-level
  Scenario: A comment and a branch requirement
    Given a move requiring a comment and one requiring a release branch
    When they are asked without a comment and from main
    Then both are refused, and with a comment from a release branch they hold

  @FLMVE-B06 @unit-level
  Scenario: A gate clean up to a level, from the last check of this commit
    Given a last check of this commit with a divergence of vr-states on the card and a failure elsewhere
    When moves require vr-* clean to fail, clean to diverge, and the project clean to fail
    Then the first holds, the second does not, the third does not, and a check of another commit holds nothing

  @FLMVE-B07 @unit-level
  Scenario: The pull request checks read the branch's pull request
    Given a branch whose pull request is open and not approved
    When moves require pr-open and pr-approved
    Then the first holds and the second does not

  @FLMVE-B08 @unit-level
  Scenario: The CI's result of the commit comes first
    Given the CI published, for this commit, a divergence of vr-states-covered, and a local check is clean
    When a move requires vr-* clean to diverge on the card, and the CI published nothing for another commit
    Then the CI's divergence refuses it, saying a status counts the gate as a whole, and with no CI status the local check decides

  @FLMVE-E01 @unit-level
  Scenario: A requirement nobody could measure does not hold
    Given no check kept and no pull request
    When moves require a gate and pr-open
    Then both do not hold, saying how to make them measurable
