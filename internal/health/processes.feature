# language: en
# @anchors
#   code: PRFTH
#   ref: PRHLP
#   updated_at: 2026-12-29
#   layer: feature

@PRHLP
Feature: ProcessHealth — the doctor says the project's processes past their age

  @PRHLP-B01 @unit-level
  Scenario: A project that declares no processes is told how
    Given a project with no processes block
    When the doctor diagnoses it
    Then it observes how to name the processes, naming the guide

  @PRHLP-B02 @unit-level
  Scenario: A watched process past its age is warned
    Given a watched process past its max_age and one within it
    When the doctor diagnoses
    Then it warns about the first with its age, limits and how to end it, and not the second

  @PRHLP-E01 @unit-level
  Scenario: A process table that cannot be read says nothing of the processes
    Given a project whose process table cannot be read
    When the doctor diagnoses it
    Then it says nothing of the processes

  @PRHLP-B03 @unit-level
  Scenario: A loose pattern of a kind the monitor closes is observed
    Given a bare pattern, the same with clear never, and an anchored one
    When the doctor diagnoses
    Then only the first is observed, with how to anchor it
