# language: en
# @anchors
#   code: CMFCB
#   ref: CNMDC
#   updated_at: 2026-11-30
#   layer: feature

@CNMDC
Feature: Contract modes

  @CNMDC-B01 @unit-level
  Scenario: A contract in code mode is the file its generate command prints; another mode is skipped
    Given a code-mode contract whose command prints the routes file, and a contract written by hand
    When each is confronted
    Then the first passes and the second is skipped

  @CNMDC-B02 @unit-level
  Scenario: A twin with its namesake's fields passes; one with no namesake diverges; a file with no twin is skipped
    Given a contract schema Credits and a GraphQL type Credits twin of it with the same fields
    When the type, a twin with no namesake, and the contract itself are confronted
    Then the first passes, the second diverges naming it, the third is skipped

  @CNMDC-E01 @unit-level
  Scenario: A contract that differs from what its command prints fails; a command that fails is pending
    Given the same code-mode contract
    When its file differs from the output, and when its command exits 4
    Then the first fails asking to commit the output, the second is pending with the failure

  @CNMDC-E02 @unit-level
  Scenario: A twin missing a field of its namesake, or carrying one it lacks, fails naming both
    Given a GraphQL type Credits with amount and orgId
    When it is confronted with the schema's balance and orgId
    Then it fails naming balance missing and amount extra

  @CNMDC-B03 @unit-level
  Scenario: A data model whose every table names a spec passes, and its file is confronted with what its command prints
    Given a DBML whose table credits names CRDTS, and a command printing the same schema
    When the model is confronted, and its file in migrations and in dbml mode
    Then each passes

  @CNMDC-E03 @unit-level
  Scenario: A table naming no spec of the map fails naming it
    Given tables naming GHOST and naming nothing
    When the model is confronted
    Then it fails naming both
