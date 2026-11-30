# language: en
# @anchors
#   code: CMFCN
#   ref: CNMRC
#   updated_at: 2026-11-30
#   layer: feature

@CNMRC
Feature: Contract marks

  @CNMRC-B01 @unit-level
  Scenario: The contract annotations are read from the file's comments, with the schema's count, partial and attributes, and a client call's version
    Given an object bound with two properties and a store attribute, a block comment's partial schema, a mark inside a string, a handler and a client call
    When the file's marks are read, and read with no comments declared
    Then seven marks come in order with their lines, none from the string, and none with no comments declared

  @CNMRC-B02 @unit-level
  Scenario: Undeclared comments give no marks, and a count that is not a number is read as none
    Given a file with marks and no comment syntax declared, and a schema whose count is abc
    When their marks are read
    Then the first has none, and the second's schema has no count
