# language: en
# @anchors
#   code: RLFTD
#   ref: RLRVG
#   updated_at: 2026-12-12
#   layer: feature

@RLRVG
Feature: RulerRev — the revision of what a judge reads

  @RLRVG-B01 @unit-level
  Scenario: The ruler changes with the guide, the question and the Anchors guide it names
    Given a judgment gate with a guide file and a question naming an Anchors guide
    When the guide changes, the question changes, and the Anchors guide changes
    Then the ruler revision changes each time, and stays the same when nothing changed

  @RLRVG-B02 @unit-level
  Scenario: No judgment, or no readable guide, has no ruler
    Given a gate that is not a judgment, and a judgment gate whose guide does not exist
    When their ruler revisions are read
    Then both are empty
