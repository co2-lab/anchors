# language: en
# @anchors
#   code: CVFCN
#   ref: CNVRC
#   updated_at: 2026-12-07
#   layer: feature

@CNVRC
Feature: Contract version

  @CNVRC-B01 @unit-level
  Scenario: A payload change carries a minor or a major, and a version bumped with no change passes
    Given a committed contract whose getCredits at 1.1.0 carries Credits at 1.0.0
    When Credits changes a type with both taking a minor, and when Credits jumps a major with no change
    Then both pass

  @CNVRC-B02 @unit-level
  Scenario: A handler whose evidence changed with no jump of its operation needs a patch; a comment alone does not
    Given the committed handler of getCredits
    When a comment is added, when its code changes, and when its code changes with a patch, and when another handler of the same file changes
    Then the first, third and fourth pass, and the second fails naming the patch it takes

  @CNVRC-B03 @unit-level
  Scenario: A call at the operation's version, or at one the contract still serves, passes
    Given getCredits at 1.2.0 serving 1.1.0
    When calls at 1.2.0 and at 1.1.0 are confronted
    Then both pass, the second said as served

  @CNVRC-B04 @unit-level
  Scenario: A call at a version the contract neither has nor serves diverges, naming it and the contract's
    Given the same contract
    When a call at 1.0.0 is confronted
    Then it diverges naming 1.0.0 and 1.2.0

  @CNVRC-E01 @unit-level
  Scenario: A payload change with no jump or a patch, an operation whose carried schema changed, and a version going down fail naming each
    Given the committed contract
    When Credits changes a type under a patch, and when its version goes down
    Then the first fails naming Credits and getCredits, and the second naming the versions
