# language: en
# @anchors
#   code: DCLRC
#   ref: DCLRA
#   updated_at: 2026-12-22
#   layer: feature

@DCLRA
Feature: Declare — what the agent declares because nothing can deduce it

  @DCLRA-B01 @unit-level
  Scenario: The markers a message writes
    Given a message with a spec-follows-code for a rule and a fix-turn with its reason
    When its markers are read
    Then both come, kept as kind@CODE and kind

  @DCLRA-B02 @unit-level
  Scenario: Markers that would not do what they say
    Given messages with a marker missing its colon, one with no why, and one naming an unknown code
    When they are confronted with the map's codes
    Then each is named

  @DCLRA-B03 @unit-level
  Scenario: A message declares a unit's spec follows its code
    Given a message whose spec-follows-code names a rule of LOGIN
    When it is asked of LOGIN and of PAYMT
    Then only LOGIN is declared

  @DCLRA-B04 @unit-level
  Scenario: Marks, one file each, the newest is the state
    Given two marks of a card's step in the same second and one of another card
    When the card's marks are read
    Then they come oldest first, and the newest of the step is its state

  @DCLRA-E01 @unit-level
  Scenario: A mark file that does not read fails
    Given a file under anchors.marks.d that is not a mark
    When the marks are read
    Then reading fails naming the file
