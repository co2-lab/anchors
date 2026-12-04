# language: en
# @anchors
#   code: DLFTA
#   ref: DLCTI
#   updated_at: 2026-12-04
#   layer: feature

@DLCTI
Feature: Dialect — the lexicon of the project's language, between an agnostic gate and concrete code

  @DLCTI-B01 @unit-level
  Scenario: A project's dialect is what it declares, and nothing fills it
    Given a project with no configuration, one with no dialect block, and one naming only the family "go"
    When the effective dialect is resolved for each
    Then none has a naming convention, an exported-function, loop, cursor, handling, tests, definition or env-read pattern
    And a declared loop pattern is read as declared, with nothing beside it

  @DLCTI-B06 @unit-level
  Scenario: The Gherkin language defaults to English, is found in any case, and one outside the table keeps its code with English keywords
    Given the Gherkin languages "", "pt", "PT", "eo", "zh-CN", "ZH-cn" and "en-AU"
    When the keywords are resolved for each
    Then they give en with "Scenario", pt with "Cenário" twice, eo with "Scenario", zh-CN with "场景" twice, and en-AU kept as declared with "Scenario"

  @DLCTI-B07 @unit-level
  Scenario: Every way to open a scenario, in every language, deduplicated and longest first
    Given the Gherkin keyword table
    When the recognised scenario openings are listed
    Then each appears once, longer before shorter, including "Example", "Cenario" and "シナリオ", with "Esquema do Cenário" before "Cenário"

  @DLCTI-B08 @unit-level
  Scenario: Every result keyword, in every language, sorted
    Given the Gherkin keyword table
    When the recognised result keywords are listed
    Then they are exactly the table's result keywords, in alphabetical order

  @DLCTI-B09 @unit-level
  Scenario: An empty or invalid pattern compiles to nothing
    Given an empty pattern, a pattern with a lookbehind the engine rejects, and a valid loop pattern
    When each is compiled
    Then the first two give nothing and the third matches "for x"

  @DLCTI-B10 @unit-level
  Scenario: The opt-out is read by the YAML field name, ignoring case and spaces
    Given an opt-out list naming " Collection_Query " and another naming "HTTPStatus"
    When the fields collection_query, exported_func and http_status are asked about
    Then only collection_query is waived

  @DLCTI-I02 @unit-level
  Scenario: The keywords written for any language are among those every reader recognises
    Given every language of the Gherkin table
    When its scenario, outline and result keywords are resolved
    Then each is among the recognised scenario openings or result keywords

  @DLCTI-B18 @unit-level
  Scenario: Every examples keyword, in every language, sorted
    Given the Gherkin table
    When the examples keywords are listed
    Then each language's keyword appears once, in alphabetical order

  @DLCTI-B21 @unit-level
  Scenario: The fallible patterns are the project's, and the family's only when the project declares none
    Given a project declaring its own fallible pattern, and a project declaring none with no family
    When the dialect is resolved
    Then the first keeps its pattern and window, and the second has none

  @DLCTI-B23 @unit-level
  Scenario: import_resolve and navigation_call are read from the dialect
    Given a dialect declaring import extensions, an alias, a separator and a navigation call with its route group, and a ts project that declared no navigation call
    When the config is loaded and the dialect read
    Then the dialect has the extensions, the alias, the separator and the navigation pattern, and the ts project has no navigation call while its family has an example

  @DLCTI-B25 @unit-level
  Scenario: The import resolution declares imports by name
    Given an anchors.yaml whose import_resolve says by_name with name_case lower_first
    When it is loaded
    Then the dialect resolves imports by name, lowering the first letter

  @DLCTI-B27 @unit-level
  Scenario: The test handle patterns are read and checked on load
    Given a dialect declaring exposed, mentioned and queried patterns, one with a pattern that does not compile, and one whose pattern captures with no group
    When the config is loaded
    Then the first is read, and the others refuse the config naming the pattern

  @DLCTI-B29 @unit-level
  Scenario: A dialect pattern runs over the whole content, as an expression or a region
    Given a pattern spanning lines, a region of three names, a pattern narrowed to Go files, and patterns written as text and as a map
    When they are matched and loaded, and five broken patterns are loaded
    Then each capture keeps its line, the region's names share its start and read as listed, the Go pattern skips a TS file, and each broken pattern refuses the config naming it

  @DLCTI-B33 @unit-level
  Scenario: Aliases scoped to the importers a glob matches
    Given `@/` declared for apps/mobile/, and scoped to apps/site/src/ for apps/site/**
    When the aliases of an importer in each app are asked for
    Then the mobile importer reads apps/mobile/ and the landing importer apps/site/src/, the other aliases kept
    And a scoped entry with no glob or no aliases refuses the config

  @DLCTI-B37 @unit-level
  Scenario: A file is read with its layer's dialect alone
    Given a project with a TS dialect and a Go dialect, each layer naming its own
    When a TS file and a Go file are read
    Then each has its dialect's lexicon and comments, and nothing of the other

  @DLCTI-B38 @unit-level
  Scenario: One dialect is every layer's
    Given a dialects block declaring one dialect, and a project with the one dialect block
    When a file of a layer naming none is read
    Then it has that dialect

  @DLCTI-B39 @unit-level
  Scenario: The project's fields are every dialect's
    Given a project of two dialects whose dialect block declares the Gherkin language
    When a Go file, a spec and a question about no file are read
    Then each has the project's Gherkin language, and the spec and the question no lexicon

  @DLCTI-B40 @unit-level
  Scenario: The load refuses a dialect the layers cannot read by
    Given a lexicon beside dialects, a project field in a dialect, a layer naming an undeclared dialect, one naming a dialect with no dialects, and a code layer naming none among two
    When each configuration is loaded
    Then each is refused naming the field, and a spec layer naming none loads

  @DLCTI-B41 @unit-level
  Scenario: Every dialect's patterns are checked
    Given a dialect whose loop does not compile
    When the configuration is loaded
    Then it is refused naming dialects.go.loop

  @DLCTI-B42 @unit-level
  Scenario: A presupposed field is missing at each dialect that has it not
    Given a field both dialects declare, one declared by one and waived by the other, one neither declares, and one both waive
    When the premises of a gate presupposing each are read
    Then the first two apply, the third is missing at both dialects by name, the last does not apply

  @DLCTI-B43 @unit-level
  Scenario: A file's family is read from its extension
    Given a Go, a TSX, a Python, a YAML and an extensionless file
    When their families are read
    Then go, ts and python, and none for the last two

  @DLCTI-I03 @unit-level
  Scenario: Two layers matching a file give one dialect
    Given a Go file matched by a Go layer and by a broader TS one
    When its layer and dialect are read, then with the broader one given a priority
    Then the longer pattern's dialect, then the prioritised one's

  @DLCTI-X02 @unit-level
  Scenario: Another dialect changes only the layers that name it
    Given the TS layer of a project before and after a Go dialect is declared
    When the TS file is read
    Then its dialect is the same
