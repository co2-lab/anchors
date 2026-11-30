# language: en
# @anchors
#   code: CPFCN
#   ref: CNPRC
#   updated_at: 2026-11-30
#   layer: feature

@CNPRC
Feature: Contract proof

  @CNPRC-B01 @unit-level
  Scenario: Every version an operation promises has a test that calls it at that version
    Given getCredits at 1.2.0 serving 1.1.0, and a test calling it at both
    When the contract is confronted
    Then it passes

  @CNPRC-B02 @unit-level
  Scenario: An API workflow tagged with a scenario a spec declares passes
    Given a spec declaring CRDTS-B03, and a workflow tagged CRDTS-B03
    When the workflows are confronted
    Then it passes

  @CNPRC-E01 @unit-level
  Scenario: A promised version no test calls fails naming it; a call outside a test proves nothing
    Given a test calling getCredits at 1.2.0 alone, and the app's code calling it at 1.1.0
    When the contract is confronted
    Then it fails naming getCredits@1.1.0

  @CNPRC-E02 @unit-level
  Scenario: A workflow naming a scenario no spec declares fails naming it
    Given a workflow tagged CRDTS-B09, which the spec does not declare
    When the workflows are confronted
    Then it fails naming the workflow and the code
