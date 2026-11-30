# language: en
# @anchors
#   code: AIFRT
#   ref: ARITR
#   updated_at: 2026-11-30
#   layer: feature

@ARITR
Feature: Artifact items

  @ARITR-B01 @unit-level
  Scenario: The layer's selectors find the artifact's items, each named, with its code, version and a revision of its own content
    Given a contract with two operations, one with no operationId, and a schema, and selectors for operations and schemas
    When its items are read, and read again with the schema's type changed
    Then three items come, named by their field or key, with code and version, and only the schema's revision moves

  @ARITR-B02 @unit-level
  Scenario: A layer's converter turns the file into JSON, read on stdin with the path as $1, and what it printed is kept for the same content
    Given a converter that counts its runs and prints a table named by its $1
    When the same file is read twice
    Then the table is named by the path, and the converter ran once

  @ARITR-E01 @unit-level
  Scenario: A converter that fails, or a content that is not YAML or JSON, gives no items and says why
    Given a converter that writes to stderr and exits 3, and a content that does not read as YAML
    When each is read
    Then no items come, and the reason carries what the converter said, or that it is not YAML or JSON

  @ARITR-B03 @unit-level
  Scenario: A selector of every depth finds each map holding the leaf key, named by its path
    Given W3C tokens nested two and three keys deep
    When they are read with select ** and leaf $value
    Then three tokens come, each named by its path
