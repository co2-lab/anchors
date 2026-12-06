# language: en
# @anchors
#   code: BPFBR
#   ref: BRPRB
#   layer: feature

@BRPRB
Feature: BranchPropagate — what a branch must carry back, refused when it is overdue

  @BRPRB-B01 @unit-level
  Scenario: Each pair says what the destination lacks, since when, and whether it is overdue
    Given production holding three hotfixes review and develop lack, propagating to both, with no window and then 30d
    When the propagation is reported
    Then each pair lacks three commits, overdue with no window and not within 30 days

  @BRPRB-B02 @unit-level
  Scenario: A branch the copy does not have leaves its pair unconfronted
    Given production propagating to staging, which the copy has not got
    When the propagation is reported
    Then the pair is skipped naming staging

  @BRPRB-B03 @unit-level
  Scenario: Overdue work that does not hold the source is refused, saying what to do
    Given develop's work, lacking production's three hotfixes #64 to #66, past the window
    When it goes up
    Then it is refused saying to bring production into review and into develop, 3 commits, #64–#66

  @BRPRB-B04 @unit-level
  Scenario: Work that holds the source passes
    Given the merge carrying production, and a pull request whose head holds production
    When each goes up
    Then each passes

  @BRPRB-B05 @unit-level
  Scenario: Within the window the missing commits inform
    Given develop's work lacking production, within a 30-day window
    When it goes up
    Then it passes, saying what is missing within propagate_within

  @BRPRB-B06 @unit-level
  Scenario: The pre-push confronts each commit pushed, and a deletion pushes nothing
    Given the refs of a push of develop's work, of the propagation into review, and of a deletion
    When the pre-push confronts them
    Then the first is refused and the other two pass

  @BRPRB-B07 @unit-level
  Scenario: A pull request is confronted with what its merge will hold
    Given a pull request into develop whose merge lacks the hotfixes, the back-merge from production, and a flow with no propagate
    When anchors branch check confronts each
    Then the first is refused, the back-merge passes, and with no propagate nothing is confronted

  @BRPRB-B08 @unit-level
  Scenario: The report for a person says each pair's state
    Given the overdue pairs, and a flow with no propagate
    When the report is written
    Then each overdue pair is marked with its missing commits, and with none declared it says so

  @BRPRB-B09 @unit-level
  Scenario: The pre-push hook hands the refs to the propagation step
    Given the pre-push hook anchors installs
    When it is read
    Then it keeps the refs git sends and runs the propagation step with them

  @BRPRB-B10 @unit-level
  Scenario: With --conflicts each pair says the files its merge would conflict in
    Given production and review each changing the same line of app.go, production propagating to review
    When anchors branch propagation runs with --conflicts
    Then the pair says its merge would conflict in app.go
