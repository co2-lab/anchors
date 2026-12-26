# language: en
# @anchors
#   code: QRFTR
#   ref: QRYUA
#   updated_at: 2026-12-26
#   layer: feature

@QRYUA
Feature: Query — SQL over what Anchors keeps of the project

  @QRYUA-B01 @unit-level
  Scenario: The tables are built from the map, the check, the issues, the progress and the gates
    Given a map with a spec, a test with results and a judged node, a last check, an issue, a progress file and a gate
    When the database is opened
    Then each table holds its rows

  @QRYUA-B02 @unit-level
  Scenario: A statement that writes is refused
    Given the database
    When a DELETE, an UPDATE and a commented DROP are run
    Then each is refused before it runs

  @QRYUA-B03 @unit-level
  Scenario: Named parameters take their values
    Given the database
    When a statement with :kind is run with kind=spec
    Then it answers the spec's row

  @QRYUA-B04 @unit-level
  Scenario: grep reads the files' lines with their named groups
    Given files under folders, one in node_modules and one binary
    When grep runs with a named group and a glob
    Then it answers the matching lines of the files the glob takes, with the group, and skips the rest

  @QRYUA-B05 @unit-level
  Scenario: The rules are built only when named
    Given a statement over nodes and one over rules
    When their needs are read
    Then only the second needs the rules

  @QRYUA-B06 @unit-level
  Scenario: The schema names every table and column
    Given the schema
    When it is printed
    Then every table, column and grep are in it

  @QRYUA-E01 @unit-level
  Scenario: A pattern that does not compile fails the statement
    Given the database
    When grep runs with an unbalanced pattern
    Then the statement fails saying grep

  @QRYUA-B07 @unit-level
  Scenario: An answer is kept while its inputs stand
    Given an answer kept under its key
    When an input file changes, a file appears in an input folder, or a parameter changes
    Then the key changes each time, the same inputs give the kept answer, and a statement with grep is not kept

  @QRYUA-B08 @unit-level
  Scenario: A saved answer is read as a table
    Given an answer saved as kinds
    When a statement reads saved_kinds, and another saved_none
    Then the first answers its rows, the second is refused saying --save
