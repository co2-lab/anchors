# language: en
# @anchors
#   code: JPFJR
#   ref: JRPLJ
#   layer: feature

@JRPLJ
Feature: JourneyPlan — the rows that decide what a journey leaves open

  @JRPLJ-B01 @unit-level
  Scenario: Open combinations are proposed as rows to decide
    Given a doctrine whose journey has rows up to J02 and open pairs
    When anchors journey plan reads it
    Then it prints how many are open and rows numbered from J03 with the doctrine's code, each fixing every dimension, the last column to decide

  @JRPLJ-B02 @unit-level
  Scenario: A journey with nothing open says so
    Given a journey whose rows decide every combination
    When anchors journey plan reads it
    Then it says every combination is decided

  @JRPLJ-B03 @unit-level
  Scenario: A document with no journey says so
    Given a doctrine with no journey
    When anchors journey plan reads it
    Then it says there is none and points at the journey guide

  @JRPLJ-E01 @unit-level
  Scenario: A doctrine that cannot be read fails
    Given a path to no file
    When anchors journey plan reads it
    Then the command fails
