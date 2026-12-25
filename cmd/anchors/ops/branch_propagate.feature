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

  @BRPRB-B11 @unit-level
  Scenario: An entry in mode warn informs whatever the wait, and never refuses
    Given production with three hotfixes develop lacks, propagated to develop in mode warn
    When the propagation is reported and work into develop is confronted, without them and with them
    Then the pair is not overdue, the work passes saying what to bring where, and brought, nothing is said

  @BRPRB-B12 @unit-level
  Scenario: A pattern names the branches it matches, carried by their commits or by their content
    Given hotfix/a merged into develop, hotfix/b squashed into it, hotfix/c not, and feat/x
    When "hotfix/*" is propagated to develop, required and then warn
    Then a is carried by its commits, b by its content, c is refused, feat/x is not confronted, and in warn c is only said

  @BRPRB-B13 @unit-level
  Scenario: The pairs not come back are one line each, said by check and the doctor
    Given hotfix/c not come back to develop in mode warn
    When the pending pairs are read, then with no flow
    Then one line names what develop lacks of hotfix/c and the mode, then nothing, and the doctor's confrontation is set

  @BRPRB-B14 @unit-level
  Scenario: A pattern fetches the branches under it and prunes the ones the remote deleted
    Given a remote with hotfix/a and hotfix/c, then hotfix/a deleted on it
    When the sources are fetched each time
    Then the hotfixes are read, then hotfix/c alone

  @BRPRB-B15 @unit-level
  Scenario: Whether a commit carries a branch content is asked of git once per pair of commits, and kept
    Given a copy whose production branch has commits the develop branch lacks
    When whether develop carries production is asked, and the answer kept is then changed by hand
    Then the answer is kept by the two ids, and the next ask reads the kept one
