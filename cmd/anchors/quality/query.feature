# language: en
# @anchors
#   code: QRYFT
#   ref: QRYUE
#   updated_at: 2026-12-26
#   layer: feature

@QRYUE
Feature: QueryCommand — `anchors query`

  @QRYUE-B01 @unit-level
  Scenario: A statement is given, read from a file or named
    Given a project with queries/nodes-by-kind.sql and a query of a recipe's name
    When the query runs as text, with -f, by its name and by the recipe's name
    Then each answers, and the project's query wins over the recipe

  @QRYUE-B02 @unit-level
  Scenario: The rows print as columns, or as anchors.query/v1
    Given a project
    When a query runs, and again with --json
    Then the rows are aligned with their count, and the JSON carries the protocol

  @QRYUE-B03 @unit-level
  Scenario: The named queries and the schema are listed
    Given a project with one query of its own
    When --list and --schema run
    Then the list names it and the recipes, and the schema every table

  @QRYUE-B04 @unit-level
  Scenario: A parameter reaches the statement
    Given a project
    When a statement with :kind runs with --param kind=spec
    Then it answers the spec

  @QRYUE-E01 @unit-level
  Scenario: An unknown name, a bad parameter or no statement is refused
    Given a project
    When the query names nothing known, gives a parameter without =, or gives nothing
    Then each is refused with its way out

  @QRYUE-B05 @unit-level
  Scenario: The answer comes from the cache while nothing changed
    Given a project asked a query once
    When it is asked again, with --fresh, after the map changed, and with --save
    Then the second answer comes from the cache, --fresh and the changed map ask again, and the saved answer is read as a table
