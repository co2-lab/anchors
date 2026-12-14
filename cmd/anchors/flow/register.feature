# language: en
# @anchors
#   code: RGFTR
#   ref: FLRGF
#   updated_at: 2026-12-14
#   layer: feature

@FLRGF
Feature: FlowRegister — attach the flow domain's commands to the root command, once each

  @FLRGF-B01 @unit-level
  Scenario: The root holds exactly the twenty flow commands after registration
    Given an empty root command
    When the flow domain registers its commands on it
    Then the root's children are exactly answer, backfill-labels, decided, deliver, discard, done, drop, escalate, merge-board-state, merge-progress, monitor, move, next, pr-body, progress, queue, reclaim, release, report-bug, task-status, unblock, watch, work and workflow-guard

  @FLRGF-B02 @unit-level
  Scenario: The watcher's controls live under watch
    Given an empty root command
    When the flow domain registers its commands on it
    Then `watch` holds start, run, status, stop, pause, resume and logs
    And none of those names is a child of the root

  @FLRGF-I01 @unit-level
  Scenario: No flow command is attached twice
    Given an empty root command
    When the flow domain registers its commands on it
    Then every child name of the root appears once
