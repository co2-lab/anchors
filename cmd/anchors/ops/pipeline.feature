# language: en
# @anchors
#   code: PCFPA
#   ref: PCSPA
#   updated_at: 2026-11-30
#   layer: feature

@PCSPA
Feature: Pipeline — ask whether a stage may run, and record that it passed

  @PCSPA-B01 @unit-level
  Scenario: can-run passes a stage on its branch when every requirement holds, naming each, and refuses it otherwise
    Given a review stage requiring the flow and the ci gates, and a sha merged from develop into review
    When can-run asks on review, on production, with failing gates, and for a sha merged from feat/x
    Then the first passes naming each requirement, and the others fail naming the branch, the gates and the flow

  @PCSPA-B02 @unit-level
  Scenario: passed: asks whether the head the sha was merged from passed that stage; from: whether it came from that head
    Given a production sha merged from review whose head has no review record, then has one, then a sha merged from hotfix/login
    When can-run asks for the production stage
    Then the first is refused, and the second and the hotfix may run

  @PCSPA-B03 @unit-level
  Scenario: record runs verify: and records the stage's outcome on the sha as a commit status
    Given a review stage whose verify passes, then fails
    When record runs for it, then done, its alias
    Then the sha carries anchors/pipeline/review-release as success, then as failure, and the done fails

  @PCSPA-B04 @unit-level
  Scenario: run confronts the stage, runs its run: and its verify:, and records the outcome
    Given a lint stage with run and verify, whose run then fails
    When run runs for it, and for a stage can-run refuses
    Then run and verify ran and success is recorded, then only run ran and failure is recorded, and the refused stage does not run

  @PCSPA-E01 @unit-level
  Scenario: A stage the configuration does not declare does not run
    Given a pipeline without the stage deploy
    When can-run asks for deploy
    Then it fails naming the declared stages

  @PCSPA-E02 @unit-level
  Scenario: A stage with no branch or sha, by flag or environment, does not run
    Given no branch or sha by flag or environment
    When can-run asks for a stage
    Then it fails naming the flags and the variables

  @PCSPA-E03 @unit-level
  Scenario: A requirement GitHub cannot answer refuses the stage; a stage with no verify: is not recorded
    Given GitHub that cannot be asked, and a stage with only run
    When can-run asks for the production stage, and record for the stage with only run
    Then the stage is refused naming why, and record points to pipeline run

  @PCSPA-B05 @unit-level
  Scenario: passed: holds when the sha itself carries the stage's success, before asking the head it was merged from
    Given a production sha merged from review, and a stage requiring passed: production-release
    When can-run asks before and after the production release is recorded on that sha
    Then it is refused before, and may run after, naming this commit

  @PCSPA-B06 @unit-level
  Scenario: can-run answers version: and contains: on the stage's sha, same_as_passed against the commit that passed the stage
    Given review carrying 1.0.1 listed for review and production in it, and production merging it as pull request #9
    When can-run asks review-release on review, and production-release on production before and after the head of #9 passed review-release
    Then review-release may run naming the production head it contains and 1.0.1 above every release, and production-release is refused until the head of #9 passed, then holds naming 1.0.1

  @PCSPA-B07 @unit-level
  Scenario: record of a stage that releases writes its release once the stage passed
    Given production-release releasing app, on a commit at 1.0.1
    When it is recorded, and when its tag is on another commit
    Then the release is written and the stage recorded as passed, and else the stage is recorded as failed

  @PCSPA-B08 @unit-level
  Scenario: A list inside any: is a path that holds when all of its requirements do, and a refusal names why each path failed
    Given production-release reached by review with same_as_passed or by a hotfix with fresh, and a hotfix at 1.0.1, then one back at 1.0.0
    When can-run asks production-release on each merge
    Then the first may run by the hotfix path naming both reasons, and the second is refused naming why each path failed

  @PCSPA-B09 @unit-level
  Scenario: A stage whose when: the merge leaves out is skipped, and one it touches is confronted
    Given production-release with when changed apps/site/**, and a hotfix merge
    When can-run, run and record ask it on a merge of the api alone, can-run on one touching the site, and on changes that cannot be read
    Then the first is skipped with applies=false and nothing run or recorded, the second confronted with applies=true, and the third confronted with a warning

  @PCSPA-B10 @unit-level
  Scenario: A stage's outcome, passed or failed, goes where the project routes it
    Given a route taking stage.* to ops
    When lint is recorded passing, and then failing
    Then the webhook hears it passed, then failed, on its channel
