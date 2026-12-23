# language: en
# @anchors
#   code: LAFTL
#   ref: LKSPL
#   updated_at: 2026-12-23
#   layer: feature

@LKSPL
Feature: LookupCommands — anchors where, anchors refs, anchors unit show

  @LKSPL-B01 @unit-level
  Scenario: where answers a rule and a unit
    Given a project with a mapped unit
    When where runs for a rule code and for a file, as text and as JSON
    Then the rule shows its proof and places, the file its unit, and the JSON names anchors.where/v1

  @LKSPL-B02 @unit-level
  Scenario: A unit is printed in short
    Given a unit with a proven rule and a last check finding
    When unit show and where print it
    Then one line per rule with its lines, the finding with whether it bars

  @LKSPL-B03 @unit-level
  Scenario: refs prints definitions and uses with context
    Given a project defining and using a name
    When refs runs for it
    Then the definition and use show their lines around, and a code is answered as where

  @LKSPL-B04 @unit-level
  Scenario: unit show answers in JSON
    Given a project with a mapped unit
    When unit show runs with --json
    Then it prints anchors.unit/v1

  @LKSPL-B05 @unit-level
  Scenario: A long list stops at the limit
    Given a code cited many times
    When where runs with a small limit
    Then it stops and says how many more

  @LKSPL-E01 @unit-level
  Scenario: A stranger is refused with the way out
    Given a project with a map
    When where and unit show run for a name the map does not know
    Then where points at refs and unit show at map build

  @LKSPL-E02 @unit-level
  Scenario: No map, no answer
    Given a project with no map
    When where runs
    Then it is refused naming anchors map build
