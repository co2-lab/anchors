# language: en
# @anchors
#   code: RCFRD
#   ref: RDCMR
#   updated_at: 2026-11-30
#   layer: feature

@RDCMR
Feature: Radar command

  @RDCMR-B01 @unit-level
  Scenario: radar writes each ADR's table between its markers, says the one with none, and writes nothing twice
    Given an ADR with a radar and its markers, and one with a radar and no markers
    When radar runs, and runs again
    Then the first gets its table and the second is said, and the second run writes nothing

  @RDCMR-E01 @unit-level
  Scenario: A map that cannot be read fails the command
    Given a project with no map
    When radar runs
    Then it fails naming the map

  @RDCMR-B02 @unit-level
  Scenario: radar writes the chart a radar names
    Given an ADR whose radar names radar/ADR-0003.svg
    When anchors radar runs
    Then the chart is written beside the ADR

  @RDCMR-B03 @unit-level
  Scenario: --recalc says the decisions to revisit and writes nothing
    Given an ADR whose choice is its winner, and one whose choice is not, cited by a code file
    When anchors radar --recalc runs
    Then the first keeps with its sensitivity, the second moves and names the file citing it, and no ADR changed
