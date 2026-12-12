# language: en
# @anchors
#   code: DRFTD
#   ref: DRFTC
#   updated_at: 2026-12-12
#   layer: feature

@DRFTC
Feature: Drift — the work done under a directive that changed since

  @DRFTC-B01 @unit-level
  Scenario: A target judged against an older ruler is drift
    Given a judgment gate whose guide changed after it judged one target, and another target that changed itself
    When the drift is listed
    Then the first target is listed as judged against an older ruler and the changed one is not

  @DRFTC-B02 @unit-level
  Scenario: A judgment recorded with no ruler is listed as unrecorded
    Given a target judged before rulers were recorded
    When the drift is listed
    Then it is listed as judged before rulers were recorded

  @DRFTC-B03 @unit-level
  Scenario: A spec realizing a changed doctrine is drift
    Given a spec whose realizes edge was stamped against an older revision of its doctrine
    When the drift is listed
    Then the spec is listed under the doctrine

  @DRFTC-B04 @unit-level
  Scenario: A closed plan silent on a declared concern is drift
    Given a closed plan and an open plan, both silent on a declared concern
    When the drift is listed
    Then only the closed plan is listed under the concern

  @DRFTC-B05 @unit-level
  Scenario: A subject narrows the drift
    Given drift of a gate, of a doctrine and of a concern
    When it is listed for the gate's guide, for the doctrine, for concerns, and for an unknown subject
    Then each lists only its own, and the unknown subject is refused

  @DRFTC-B06 @unit-level
  Scenario: The drift as the phases of a revision plan
    Given five targets of one gate and a batch of two
    When the drift is printed as markdown
    Then it holds three phases of two, two and one targets, each titled by what drifted

  @DRFTC-B07 @unit-level
  Scenario: The drift says nothing drifted, or lists each group with the way forward
    Given no drift, and then one drifted target
    When each is printed
    Then the first says nothing drifted, the second lists the group, the target and how to revise them

  @DRFTC-E01 @unit-level
  Scenario: With no map the drift says how to build it
    Given a project with a configuration and no map
    When anchors drift runs
    Then it fails saying to run anchors map build

  @DRFTC-E03 @unit-level
  Scenario: An unreadable plan is skipped and the rest is listed
    Given drift of a gate and a closed plan whose file is gone
    When the drift is listed
    Then the gate's drift is listed and the gone plan is not
