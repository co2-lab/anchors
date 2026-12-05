# language: en
# @anchors
#   code: OLFTL
#   ref: LDLXC
#   updated_at: 2026-12-05
#   layer: feature

@LDLXC
Feature: OldLexicon — what the binary before format 8 knew of each language

  @LDLXC-B01 @unit-level
  Scenario: Each family has an example of the lexicon, never applied by itself
    Given the family "go"
    When its example is asked for
    Then it carries the Go lexicon with its statement end, signature end, limits and guards
    And changing the copy handed out changes no family

  @LDLXC-B02 @unit-level
  Scenario: The family name is matched ignoring case
    Given the family "TS"
    When its example is asked for
    Then its exported-function pattern is the ts family's

  @LDLXC-B03 @unit-level
  Scenario: An unknown family has no example, and the known ones are listed in order
    Given the family "cobol"
    When its example is asked for and the known families are listed
    Then there is no example, and the list holds every built-in family in alphabetical order

  @LDLXC-B04 @unit-level
  Scenario: Every family's example carries the two naming conventions
    Given every known family, and a dialect declaring only a set-slice pattern
    When the examples are asked for and the dialect is resolved
    Then each example has the set-promise and set-slice conventions, and the dialect only its own

  @LDLXC-B05 @unit-level
  Scenario: The set-promise verb is recognised after a provider prefix and never inside a word
    Given the names listUsers, GetAllItems, cognitoListDevices, dynamo_query_all, allocateSlot, callbackUrl and enlistment
    When the default set-promise convention is applied
    Then the first four are recognised and the last three are not

  @LDLXC-B06 @unit-level
  Scenario: The set-slice convention is a query verb opening the name, followed by a slice word
    Given the names listRecent, get_first, fetchTopItems, listUsers and cachedListRecent
    When the default set-slice convention is applied
    Then the first three are recognised and the last two are not

  @LDLXC-I01 @unit-level
  Scenario: Every pattern a family or a naming default brings compiles
    Given every built-in family
    When each family's example is asked for and its patterns compiled
    Then no non-empty pattern compiles to nothing

  @LDLXC-X01 @unit-level
  Scenario: No family brings a collection query, which is the project's to declare
    Given every built-in family
    When each family's example is asked for
    Then its collection query pattern is empty

  @LDLXC-B07 @unit-level
  Scenario: The Go family recognises both shapes of error handling
    Given the Go family's handle patterns
    When they read "if err != nil {" and "if err := os.Remove(p); err != nil {"
    Then both lines are recognised as handling a failure

  @LDLXC-B08 @unit-level
  Scenario: The Go and TS families say how a test is written
    Given the go and ts families' examples, and a ts project that declares its own tests script
    When they read a test
    Then go reads t.Run, ts reads it, test and describe with their modifiers — a typed each table too —, each with its title
    And the project's script is read as declared

  @LDLXC-B09 @unit-level
  Scenario: The TS family recognises catch with or without its binding
    Given a try block closed by catch (e) and one closed by catch with no binding
    When the ts family's handle patterns read them
    Then both are recognised as handling, and a word merely containing catch is not

  @LDLXC-B10 @unit-level
  Scenario: The families say what an assertion is, and a project may declare only its own
    Given the Go family's example, and a Go project declaring only its assertion
    When each is read
    Then the example asserts with t.Errorf, and the project has its assertion and no way to open a test

  @LDLXC-B11 @unit-level
  Scenario: The families say how code defines a name
    Given Go, TS and Python code defining functions and types, and a project declaring its own definition
    When each family's definition reads the code
    Then it captures the names defined, and the declared one is read as declared

  @LDLXC-B12 @unit-level
  Scenario: The Go family sees an error in a field and a sentinel error
    Given the Go family
    When its handle and log patterns are matched
    Then "if result.Error != nil {" and "return ErrWalletLinkNotFound" are handling
    And "return nil, result.Error" and "return nil, ErrWalletLinkNotFound" are recording
    And "return e.Error()" is not recording

  @LDLXC-B13 @unit-level
  Scenario: Each family reads environment variables its own way
    Given the reads os.Getenv("A"), process.env.A, os.environ["A"], System.getenv("A"), env::var("A"), ENV["A"], getenv('A') and Environment.GetEnvironmentVariable("A")
    When each family's example, and the pattern of a project that declares none, reads them
    Then each family reads its own, and the project that declares none reads nothing


  @LDLXC-B14 @unit-level
  Scenario: A family knows its fallible patterns and does not impose them on a project that declared none
    Given the ts, go and python families, an unknown family, and a ts project that declared no fallible patterns
    When the family's patterns and the project's dialect are read
    Then each known family has its patterns, the unknown has none, and the project is measured with none

  @LDLXC-B15 @unit-level
  Scenario: The OCaml family reads OCaml
    Given a project declaring the ocaml family and nothing else
    When its dialect is read against an OCaml module
    Then the top-level let and let rec are exported, a local let is not, Sys.getenv_opt names the variable, the family's example reads the modules opened and qualified, and the project has no import pattern

  @LDLXC-B16 @unit-level
  Scenario: A family's fallible patterns say when a call propagates
    Given the ts family's patterns and go's HTTP pattern
    When return useQuery, an arrow whose body is an awaited fetch, return http.Get and a query kept in a variable are matched
    Then the first three match their propagates group, and the query kept in a variable does not

  @LDLXC-B17 @unit-level
  Scenario: The ts family has an example of the test handle patterns, never applied by itself
    Given the ts family with the attribute data-testid, the go family, the ts family with no attribute, a ts project that declared none, and a nested conditional handle whose branch is a template
    When the examples and the project's dialect are read
    Then the ts example reads data-testid and every branch of the conditional, none of its condition, the others give none, and the project has no patterns

  @LDLXC-B18 @unit-level
  Scenario: The chain patterns are the dialect's, and a family gives none by itself
    Given a dialect declaring imports, import names and declarations, one whose import pattern has no path group, and a ts project that declared none
    When the configs are loaded and the dialect read
    Then the first is read, the second refuses naming the field, and the ts project has no import patterns nor import resolution

  @LDLXC-B19 @unit-level
  Scenario: The families have an example of the chain patterns
    Given the ts, go, python and ocaml examples and an unknown family
    When each reads a source of its language
    Then ts reads a list across lines, a side effect, a destructured dynamic import and a flow, go reads an import and a block, python reads from-imports, ocaml reads opened modules, and the unknown family has none

  @LDLXC-B20 @unit-level
  Scenario: The families' examples of the mock shapes and the route pattern
    Given the ts, python and go families
    When their examples of mocks and of a route pattern are asked for
    Then ts reads jest.mock, a factory passed and a typed one, and name="X", a param list and addResource
    And python reads patch, and go has none

  @LDLXC-B21 @unit-level
  Scenario: The exposed patterns read a handle whose head is the caller's
    Given the ts example for testID, and a project declaring an exposed pattern with a suffix group
    When `${testID}-option-${v}` and `${prefix}${key}` are read, and the project's config loads
    Then the first gives the segment "-option-", the second an empty one, and the config loads

  @LDLXC-B22 @unit-level
  Scenario: The generic file names are the project's
    Given a dialect declaring "handler" and "index" as generic, and one declaring none
    When "Handler", "INDEX" and "metadata" are checked
    Then the first two are generic for the first dialect and none for the second, and the go example carries the usual names

  @LDLXC-B23 @unit-level
  Scenario: The ts example reads a types-only import written any of three ways
    Given "import type { A } from 'x'", "import { type A, type B as C } from 'x'", "typeof import('x')", "import { type A, B } from 'x'" and "require('x')"
    When the ts example's type_import_pattern reads each
    Then the first three are types only and the last two are not

  @LDLXC-B24 @unit-level
  Scenario: The ts family has an example of a navigation call
    Given the ts and go families
    When their navigation call is asked
    Then ts names its destination in a route group, and go has none
