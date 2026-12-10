# language: en
# @anchors
#   code: DSFTC
#   ref: DSHLD
#   updated_at: 2026-12-10
#   layer: feature

@DSHLD
Feature: DiskHealth — the doctor says what the project holds on disk past its limits

  @DSHLD-B01 @unit-level
  Scenario: A project that declares nothing is told how to
    Given a project with no disk block
    When the doctor diagnoses it
    Then it observes that only the free space is watched, and names the guide

  @DSHLD-B02 @unit-level
  Scenario: A declared project with no measure is told how to measure
    Given a project with a disk block and no measure saved
    When the doctor diagnoses it
    Then it says how to measure

  @DSHLD-B03 @unit-level
  Scenario: A limit past is a warning with its commands and the measure's age
    Given a saved measure with an item over its limit
    When the doctor diagnoses it
    Then it warns about the item, with the command to clear it and how long ago it was measured

  @DSHLD-E01 @unit-level
  Scenario: A volume that cannot be read, and a measure that does not parse
    Given a root that does not exist, and a declared project whose saved measure is not JSON
    When the doctor diagnoses each
    Then the first says only that disk is undeclared, and the second says how to measure
