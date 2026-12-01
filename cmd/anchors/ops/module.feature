# language: en
# @anchors
#   code: MDFRC
#   ref: MDCMR
#   updated_at: 2026-12-01
#   layer: feature

@MDCMR
Feature: Module

  @MDCMR-B01 @unit-level
  Scenario: The modules Anchors has
    When module list runs
    Then architecture is said with how many gates it holds

  @MDCMR-B02 @unit-level
  Scenario: The block that adopts a module
    Given a project that declares matrix-floor and no method guide
    When module show architecture runs
    Then matrix-floor is marked declared, the guide Anchors ships is the one in effect, and the block lowers the severity and names the gates not declared yet

  @MDCMR-E01 @unit-level
  Scenario: A module Anchors does not have
    When module show cost runs
    Then it fails naming the modules Anchors has
