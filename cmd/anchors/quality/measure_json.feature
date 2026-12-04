# language: en
# @anchors
#   code: MSRFT
#   ref: MSRJN
#   updated_at: 2026-12-04
#   layer: feature

@MSRJN
Feature: MeasureJSON — what check and doctor found, as versioned contracts

  @MSRJN-B01 @unit-level
  Scenario: A check's report holds the counts and the findings
    Given a blocking gate with a pass and a fail, and another gate with a pending and an indeterminate
    When the check's report is made
    Then it names anchors.check/v1, did not pass, counts each gate by name, and lists the pending and the fail that blocks

  @MSRJN-B02 @unit-level
  Scenario: The doctor's report holds the map's size and the findings
    Given a diagnosis of three nodes with one warning
    When the doctor's report is made
    Then it names anchors.doctor/v1, three nodes and the warning, and an empty diagnosis has an empty list

  @MSRJN-B03 @unit-level
  Scenario: check --json and doctor --json write the report alone on stdout
    Given a project with one code file and one gate that passes
    When check --all --json and doctor --json run
    Then stdout holds each report alone, the check passed with one pass
