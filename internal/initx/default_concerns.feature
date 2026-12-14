# language: en
# @anchors
#   code: DCFDF
#   ref: DFCND
#   updated_at: 2026-12-14
#   layer: feature

@DFCND
Feature: DefaultConcerns — the starting list of concerns init offers

  @DFCND-B01 @unit-level
  Scenario: The starting list names five concerns, each with its question
    Given init in English and in Portuguese
    When the starting concerns are read
    Then they are security, performance, privacy, observability and accessibility, each with a question in the language of the run

  @DFCND-B02 @unit-level
  Scenario: Init writes the board's flow whole
    Given a configuration with no workflow, and one with a flow of its own
    When the flows are seeded
    Then the first gets Anchors' own flow, and the second keeps its own
