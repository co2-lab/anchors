# language: en
# @anchors
#   code: BFFBR
#   ref: BFSBR
#   updated_at: 2026-12-08
#   layer: feature

@BFSBR
Feature: BranchFlow — which branch merges into which, and which branches take no commit

  @BFSBR-B01 @unit-level
  Scenario: A merge is allowed when the base's entry names its head
    Given a flow where review takes develop and hotfix/*, and production takes review and hotfix/*
    When develop is merged into review, and develop into production
    Then the first is allowed, and the second is refused naming review and hotfix/*

  @BFSBR-B02 @unit-level
  Scenario: A base no entry names takes any head, unless it is protected
    Given a flow with no entry for feat/y, and production protected with no entry
    When feat/x is merged into feat/y, and review into production
    Then the first is allowed, and the second refused

  @BFSBR-B03 @unit-level
  Scenario: A branch pattern is a glob whose * does not cross /, or a regular expression after re:
    Given the patterns hotfix/* and re:release/v[0-9]+
    When they are matched against hotfix/login, hotfix/a/b, release/v12 and xrelease/v1
    Then hotfix/login and release/v12 match, and the others do not

  @BFSBR-B04 @unit-level
  Scenario: The bases a head merges into are the named bases whose entry takes it
    Given a flow where production takes hotfix/*, develop takes feat/* and hotfix/*, review takes develop, and release/* takes hotfix/*
    When the bases of hotfix/login, develop, feat/x and chore/y are asked
    Then hotfix/login merges into develop and production, develop into review, feat/x into develop, and chore/y into none

  @BFSBR-B05 @unit-level
  Scenario: A merge's label is the first transition matching it
    Given transitions labelling hotfix/* into production, any branch into production, and production into develop
    When the labels of four pairs are asked
    Then hotfix/login is a hotfix, develop a promotion, production into develop a back-merge, and develop into review has none

  @BFSBR-B06 @unit-level
  Scenario: The entry ruling a base and the entries taking a head
    Given a flow where production and release/* take develop
    When the entry of release/1, production and main and the entries taking develop are asked
    Then release/1 is ruled by release/*, production by itself, main by none, and develop is taken by both

  @BFSBR-E01 @unit-level
  Scenario: A branch pattern that is neither a glob nor a regular expression refuses the configuration
    Given a branch_flow whose pattern is re:( or [
    When the configuration is loaded
    Then it does not load, naming branch_flow

  @BFSBR-B07 @unit-level
  Scenario: A flow declares what must propagate, and how long it may wait
    Given a flow propagating production to review and develop, within "2d", then "12h", then none
    When the configuration loads
    Then the propagation is kept and the window is two days, then twelve hours, then zero

  @BFSBR-B08 @unit-level
  Scenario: An entry says its mode and its own window; the list form is required with the flow's window
    Given propagate_within "1d", production listing develop, review in mode warn, and "hotfix/*" required within "3d"
    When the configuration loads
    Then production is required within a day, review warns, "hotfix/*" waits three days, and production is written back as a list

  @BFSBR-E02 @unit-level
  Scenario: A propagation of a pattern, to itself, or with an unreadable window is refused
    Given propagate naming "hotfix/*" as a destination or as a source with no mode, production propagating to production, a mode "sometimes", a key "when", an entry with no destination, and a window "soon"
    When the configuration loads
    Then each is refused, naming branch_flow
