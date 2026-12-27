# language: en
# @anchors
#   code: DCMNC
#   ref: FLDCF
#   updated_at: 2026-12-27
#   layer: feature

@FLDCF
Feature: FlowDocument — the flows as a contract

  @FLDCF-B01 @unit-level
  Scenario: The document names its protocol, fingerprint and process
    Given the flows a project follows, with the process flow
    When they are described
    Then the document says anchors.process/v1, the fingerprint and PROCS

  @FLDCF-B02 @unit-level
  Scenario: Flows and actions carry where they came from
    Given an action of Anchors' and a flow of the project's
    When they are described
    Then the action carries its command and results, the flow its entry and steps, and each its source

  @FLDCF-B03 @unit-level
  Scenario: A step says what it fits and where each exit goes
    Given steps that fit an action, a flow and a code no file declares
    When they are described
    Then their kinds are action, flow and missing, and each exit carries its titles and suggestion

  @FLDCF-B04 @unit-level
  Scenario: A command maps to the steps that fit its action
    Given an action whose heading names `anchors check`, fitted by one step
    When the flows are described
    Then the command maps to that step

  @FLDCF-B05 @unit-level
  Scenario: The document of one step says when it is stuck
    Given a step with no exit that is not terminal, and a code no flow has
    When each is described
    Then the first is stuck and the second gives no document

  @FLDCF-B06 @unit-level
  Scenario: The fingerprint follows the definition
    Given the same project read twice, then with a flow before the plan
    When the fingerprints are compared
    Then the first two are equal and the third differs

  @FLDCF-B07 @unit-level
  Scenario: The schema in protocols names every field the document writes
    Given the schema anchors.process.v1 and the document's types
    When their fields are compared
    Then each field written is in the schema and the schema names no other

