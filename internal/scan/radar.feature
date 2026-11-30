# language: en
# @anchors
#   code: DMFDC
#   ref: DCMTD
#   updated_at: 2026-11-30
#   layer: feature

@DCMTD
Feature: Decision matrix

  @DCMTD-B01 @unit-level
  Scenario: An ADR's radar block is read, each mean computed, and the winner is the best one no criterion vetoes
    Given an ADR comparing PubSub, SQS vetoed for lock-in, and Kafka on three weighted criteria
    When its radar is read
    Then PubSub's mean is 3.67 and PubSub wins, and an ADR with no block has none

  @DCMTD-B02 @unit-level
  Scenario: The derived table is written between the ADR's markers
    Given the same radar
    When its table is derived and written
    Then it holds the weights and scores, the means with the veto, the winner and the choice, and reads back

  @DCMTD-E01 @unit-level
  Scenario: A radar block that does not read, or has a field it lacks, is said
    Given a block that is not YAML, and one with a winner field
    When each is read
    Then each says why
