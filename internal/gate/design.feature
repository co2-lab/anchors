# language: en
# @anchors
#   code: DSFTA
#   ref: DSGTD
#   updated_at: 2026-12-05
#   layer: feature

@DSGTD
Feature: Design gates

  @DSGTD-B01 @unit-level
  Scenario: Tokens defined, states designed, components specified; nothing to confront is skipped
    Given tokens color.bg.app and space.md, frames of CRDTS-S01 and S02, and a Button of BTNUI
    When code using both tokens, the spec of CRDTS, and the inventory are confronted, and with no pattern or no frame
    Then each passes, and the last two are skipped

  @DSGTD-E01 @unit-level
  Scenario: A token the design lacks, a state with no frame, and a component with no spec fail naming each
    Given the same design
    When code uses color.bg.gone, the spec registers CRDTS-S03, and an inventory names Card of CARDX
    Then each fails naming it
