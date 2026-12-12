# language: en
# @anchors
#   code: DCFDF
#   ref: DFCND
#   updated_at: 2026-12-12
#   layer: feature

@DFCND
Feature: DefaultConcerns — the starting list of concerns init offers

  @DFCND-B01 @unit-level
  Scenario: The starting list names five concerns, each with its question
    Given init in English and in Portuguese
    When the starting concerns are read
    Then they are security, performance, privacy, observability and accessibility, each with a question in the language of the run
