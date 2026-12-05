# language: en
# @anchors
#   code: RDFTA
#   ref: DCMTD
#   updated_at: 2026-12-05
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

  @DCMTD-B03 @unit-level
  Scenario: The winner with equal weights and without the decisive criterion
    Given a radar whose winner leans on a business criterion of weight 4
    When its winner is computed with equal weights and without that criterion
    Then another option wins each time, and a weight changed changes what the radar weighs

  @DCMTD-B04 @unit-level
  Scenario: The chart of a radar
    Given a radar of three criteria, three options and one of them vetoed
    When its chart is drawn in Portuguese
    Then each axis says its weight, two options are drawn, the chosen is said with its mean in a comma, and the vetoed is named under the legend
