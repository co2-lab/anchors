# language: en
# @anchors
#   code: WRFTB
#   ref: WRCMA
#   updated_at: 2026-12-14
#   layer: feature

@WRCMA
Feature: WorkflowCommand — anchors workflow

  @WRCMA-B01 @unit-level
  Scenario: The flows as a person reads them
    Given a project that declares no flow
    When anchors workflow runs
    Then it says the flow is Anchors' own, and lists each column's roles and each move's requirements

  @WRCMA-B02 @unit-level
  Scenario: The flows as JSON
    Given a project that declares no flow
    When anchors workflow --json runs
    Then it writes anchors.workflow/v1, not declared, with Anchors' own flow

  @WRCMA-B03 @unit-level
  Scenario: The flows as the block to paste
    Given a project that declares no flow
    When anchors workflow --yaml is pasted under workflow: in another project
    Then that project loads the flow as its own

  @WRCMA-E01 @unit-level
  Scenario: A configuration that does not load is refused
    Given a project whose anchors.yaml does not parse
    When anchors workflow runs
    Then it fails naming the configuration
