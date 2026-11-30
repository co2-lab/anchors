# language: en
# @anchors
#   code: NTFTB
#   ref: NTFYO
#   updated_at: 2026-11-30
#   layer: feature

@NTFYO
Feature: Notify

  @NTFYO-B01 @unit-level
  Scenario: An event goes to every route that takes it — by name or by family —, and to none other
    Given a route taking monitor.* to ops, and one taking release
    When monitor.stalled is sent, and then stage.failed
    Then the first reaches the webhook once with its channel and sender, and the second reaches nothing

  @NTFYO-E01 @unit-level
  Scenario: A route whose variable is unset, or a webhook that refuses, is said and does not stop the others
    Given a route whose variable is unset beside one whose webhook answers 403
    When release is sent
    Then both problems are returned, and the reachable webhook still heard it
