# language: en
# @anchors
#   code: OTFTA
#   ref: OBHLT
#   updated_at: 2026-12-14
#   layer: feature

@OBHLT
Feature: OutboxHealth — the doctor warns of card events the hook did not take

  @OBHLT-B01 @unit-level
  Scenario: Events waiting for the hook are warned
    Given a project with events to a hook and two waiting, one with none waiting, and one with no hook
    When the doctor reads each one
    Then only the first is warned, saying two wait
