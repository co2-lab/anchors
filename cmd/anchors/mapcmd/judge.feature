# language: en
# @anchors
#   code: JDFTJ
#   ref: JDGUE
#   updated_at: 2026-12-25
#   layer: feature

@JDGUE
Feature: Judge — records an AI's verdict on a judgment gate with the same bookkeeping as a deterministic gate

  @JDGUE-B01 @unit-level
  Scenario: The legacy spelling of the waiver is a waiver all the way to the stamp
    Given the login project with the atomic judgment gate that declares the code guide
    When the login code is judged with the verdict "dispensado" and a reason
    Then the output says WAIVED and never PASS
    And the guide-to-login edge is stamped "waived"

  @JDGUE-B02 @unit-level
  Scenario: A reason is required for fail and waived, not for pass
    Given the verdicts pass, fail and waived with and without a reason
    When each verdict is validated
    Then pass without a reason is accepted, fail and waived without one are refused, and waived with one is accepted

  @JDGUE-B03 @unit-level
  Scenario: Only the exact name of a declared judgment gate is accepted
    Given a configuration declaring the judgment gate "mock-detect-covers-dialect"
    When the gate is looked up by its name, by its legacy name and by an undeclared name
    Then only the exact name is found

  @JDGUE-B04 @unit-level
  Scenario: A fail and then a pass stamp the guide edge issue and then ok
    Given the login project with the atomic judgment gate that declares the code guide
    When the login code is judged "FAIL" with a report and later "pass"
    Then the guide-to-login edge is stamped "issue" after the fail and "ok" after the pass
    And the atomic gate counts as answered on the login code

  @JDGUE-B05 @unit-level
  Scenario: The review verdict stamps every edge of the target
    Given the login project where the login code has two edges and review is not declared as a gate
    When the login code is judged "pass" by review
    Then the output says "stamped: 2 edge(s)" and both edges carry a review judgment

  @JDGUE-B06 @unit-level
  Scenario: A target not in the map is recorded on its unit's spec
    Given the login project with no "src/login.tsx" in the map
    When "src/login.tsx" is judged "pass" by review
    Then the output says it is "recording on `src/login.spec.md`"

  @JDGUE-B13 @unit-level
  Scenario: A judgment is recorded with its ruler, and a changed guide asks again
    Given a judgment gate whose guide governs nothing
    When a target is judged, and then the guide changes
    Then the judgment holds against the ruler it was given, and no longer against the guide as it is now

  @JDGUE-B12 @unit-level
  Scenario: A test target not in the map is recorded on its unit's spec, for a Go unit as for a TypeScript one
    Given a map holding pkg/foo.spec.md, web/x.spec.md and lib/only_code.go
    When the existing piece is looked up for pkg/foo_test.go, pkg/foo.go, web/x.test.ts, lib/only_code_test.go and pkg/other_test.go
    Then they resolve to pkg/foo.spec.md, pkg/foo.spec.md, web/x.spec.md, lib/only_code.go and nothing

  @JDGUE-B07 @unit-level
  Scenario: A fail opens an issue, a repeated report changes nothing, a new report reopens it
    Given the login project with the atomic judgment gate
    When the login code is judged "fail" with a report, again with the same report, and then with a different one
    Then the first opens an issue in todo whose body is the report
    And the second says "same finding already recorded"
    And the third says "NEW finding added"

  @JDGUE-B08 @unit-level
  Scenario: A pass resolves the open issue and a waiver resolves it as a waiver
    Given the login project with an open atomic issue on the login code
    When the login code is judged "pass"
    Then the output says "previous issue resolved" and the issue moves to done
    And a waiver over an open issue says "judged WAIVED" and "previous issue resolved"

  @JDGUE-B09 @unit-level
  Scenario: Manual mode stamps the map and prints the report without writing an issue
    Given the login project in manual workflow mode
    When the login code is judged "fail" with the report "  the report itself  "
    Then the output says "no issue written (mode: manual" and prints "the report itself"
    And no issues folder exists and the guide edge is stamped "issue"
    And with the record-issues switch the issue is written

  @JDGUE-B10 @unit-level
  Scenario: A fail with a patch opens an applicable fix suggestion
    Given the login project and a patch file that replaces "x" by "y"
    When the login code is judged "fail" with that patch
    Then the output announces "anchors suggest show judge-atomic-src-login"
    And the pending suggestion "judge-atomic-src-login" carries "+y"

  @JDGUE-B11 @unit-level
  Scenario: The verdict closes its judge task and the pending list shrinks
    Given the queue holds the judge tasks "judge-review-src-login" (judgment kind, review verb) and "judge-atomic-src-login" (legacy judge verb)
    When the pending list is shown, the login code is judged by review, and the list is shown again
    Then the first list shows "2 target(s)", the review task is done, and the second list shows "1 target(s)"
    And with an empty queue the list says "no target awaiting judgment"

  @JDGUE-I01 @unit-level
  Scenario: A waiver is never stamped ok
    Given the login project with an open atomic issue on the login code
    When the login code is judged "waived" with a reason
    Then the guide-to-login edge is stamped "waived", not "ok"

  @JDGUE-X01 @unit-level
  Scenario: A waiver is never announced as a pass
    Given the login project with an open atomic issue on the login code
    When the login code is judged "waived" with a reason
    Then the output does not contain "PASS"
    And a second waiver with nothing to resolve says "○ judged WAIVED — there was nothing to confront"

  @JDGUE-E01 @unit-level
  Scenario: A judge with no target is refused
    Given the login project
    When judge runs with no target and no pending switch
    Then it fails with "provide the target"

  @JDGUE-E02 @unit-level
  Scenario: A judge with no gate is refused
    Given the login project
    When the login code is judged with no gate
    Then it fails with "--gate is mandatory"

  @JDGUE-E03 @unit-level
  Scenario: A verdict outside the three is refused
    Given the login project
    When the login code is judged "maybe" by the atomic gate
    Then it fails with "--verdict must be"

  @JDGUE-E05 @unit-level
  Scenario: A gate that is not a judgment gate is refused
    Given the login project where always-red is a run gate
    When the login code is judged "pass" by always-red
    Then it fails with "not a judgment gate"

  @JDGUE-E06 @unit-level
  Scenario: A project with no map is refused pointing at the build
    Given a directory with no map
    When the login code is judged there
    Then it fails with "anchors map build"

  @JDGUE-E07 @unit-level
  Scenario: A target whose unit has no piece in the map is refused
    Given the login project with nothing of the signup unit in the map
    When "src/signup.tsx" is judged by review
    Then it fails with "\"src/signup.tsx\" is not in the map"

  @JDGUE-E08 @unit-level
  Scenario: A map with no configuration beside it is refused
    Given a directory holding the login map and code but no anchors.yaml
    When the login code is judged by the atomic gate
    Then it fails with "load config"

  @JDGUE-E09 @unit-level
  Scenario: An unreadable patch file is refused
    Given the login project and a patch path that does not exist
    When the login code is judged "fail" with that patch
    Then it fails with "read the patch"

  @JDGUE-B14 @unit-level
  Scenario: A queued judgment its gate no longer confronts is counted apart
    Given the check queued judgments of "atomic" and of a gate the config no longer declares, both on the login code
    When "atomic" excludes the code's tag and the pending list is shown
    Then neither task is listed as pending, and the list counts "2 task(s)" no longer their gate's target, naming the gates and `anchors check --all --gate`

  @JDGUE-B15 @unit-level
  Scenario: A file of verdicts is recorded at once
    Given the queue holds the judge task of "atomic" on the login code, and a file with a pass of "atomic" on the login code, a blank line, and a waiver of review on the login test
    When the file is recorded
    Then it answers "recorded 2 verdict(s): 1 pass, 0 fail, 1 waived", the guide's edge is stamped "ok", the task is done and nothing is pending

  @JDGUE-E10 @unit-level
  Scenario: A file with an invalid verdict records none
    Given a file whose first line is valid, followed by the same target and gate again, a target not in the map, a gate that is not a judgment gate, a fail with no reason and a line with an unknown key
    When the file is recorded
    Then it is refused with "5 of 6 verdict(s) invalid — nothing recorded", each invalid line named, and the map is unchanged
    And the switch with a target on the command line is refused

  @JDGUE-B16 @unit-level
  Scenario: With no issue written, the reason stays in the map until a pass
    Given a project in manual mode
    When a target is judged fail twice, then fail with --record-issues, then waived, then pass
    Then the map keeps the last reason of the gate, drops it when an issue keeps it, keeps the waiver's, and drops it on the pass
