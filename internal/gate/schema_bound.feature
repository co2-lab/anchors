# language: en
# @anchors
#   code: SBFSC
#   ref: SCBNS
#   updated_at: 2026-11-30
#   layer: feature

@SCBNS
Feature: Schema bound

  @SCBNS-B01 @unit-level
  Scenario: An object bound between @schema and @schema-end, its count, its marks and the contract's properties agreeing, passes
    Given a contract whose OrgCredits has orgId and balance, and an object binding both with properties=2
    When the object, a loose qualified use, and a file with no mark are confronted
    Then the first two pass and the third is skipped

  @SCBNS-B02 @unit-level
  Scenario: An object that binds a subset says partial, and is confronted only on its names
    Given an object binding balance alone
    When it says partial, and when it does not
    Then the first passes, and the second fails naming the contract's two properties

  @SCBNS-B03 @unit-level
  Scenario: Every operation of a contract has one handler; one with none, or with several, fails naming them
    Given a contract with getCredits served once and postCredits served by two files
    When the contract is confronted, and again with one handler of postCredits
    Then the first fails naming both handlers of postCredits, and the second passes

  @SCBNS-B04 @unit-level
  Scenario: Every @operationId of a file of code names an operation of the contract
    Given a client call of getCredits at 1.1.0, and a mark of an operation that is gone
    When each file is confronted
    Then the first passes and the second fails naming the operation

  @SCBNS-E01 @unit-level
  Scenario: A block unclosed, nested, closed by another name, with no count or another count, a loose property unqualified, a schema or a property the contract lacks, fails naming each
    Given eight files, each with one of those defects
    When each is confronted
    Then each fails naming its defect
