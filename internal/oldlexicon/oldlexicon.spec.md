<!-- @anchors
  code: OLDLS
  updated_at: 2026-12-04
  layer: apoio
-->
# OldLexicon — what the binary before format 8 knew of each language

> **Code**: `OLDLS`

## Overview

Anchors reads only what a project declares, and knows no language beyond how its files comment
(DLCTI, CMNTS). The binary before format 8 knew more: it filled every empty dialect field from
a family's lexicon, and knew the shapes of imports, test handles, routes and mocks by itself.
This table is that knowledge, frozen. It has one use: `anchors migrate` crossing format 8
writes, once, what the old binary applied, so an upgrade changes no verdict (MGSYN). The tests
use it as fixtures of real-world patterns. No gate, no tip of the doctor and no `anchors init`
reads it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a family | a family name, in any case (`ts`, `Go`) | a family with no example | this unit: gives none (`OLDLS-B03`) |
| an attribute | the attribute a project marks its elements with (`testID`) | an empty one | this unit: gives no test handles |

## Effects

| Effect | Description |
| --- | --- |
| `OLDLS-B01` | Each family has an example of the lexicon the gates read — with its statement end, signature end, limits and guards —, handed out as a copy and never applied by itself: `anchors init` and `anchors migrate` write it, the doctor offers it (`FamilyLexicon`). |
| `OLDLS-B02` | The family name is matched ignoring case. (`FamilyLexicon`) |
| `OLDLS-B03` | An unknown family has no example; the known families are listed in alphabetical order for the messages that name them (`KnownDialectFamilies`). |
| `OLDLS-B04` | Every family's example carries the two naming conventions (the set-promise and the set-slice verbs, `NamingExample`); a project declares its own, or none. |
| `OLDLS-B05` | The default set-promise convention recognises the verb after a provider prefix (a cloud-provider list call) and never inside another word (allocate, callback, enlistment). |
| `OLDLS-B06` | The default set-slice convention is a query verb opening the name, followed by a slice word (first, recent, top, page…). |
| `OLDLS-B07` | The Go family recognises both shapes of error handling: `if err != nil` and `if err := f(); err != nil`. The second is the commoner, and matching only the first left the handling of most Go code invisible to the failure gates. |
| `OLDLS-B08` | The Go and TS families' examples say how a test is written, its title in a `title` group — Go by `t.Run(`, TS by `it`/`test`/`describe`, also as `.only`, `.skip` or `.each(table)`, the table maybe typed (`.each<Kind>(table)`) —, and a project's own `tests` is read as declared. |
| `OLDLS-B09` | The TS family recognises a `catch` as handling a failure with or without its binding: `catch (e) {` and `catch {`. |
| `OLDLS-B10` | The Go and TS families' examples say what an assertion is (`tests.assertion`). A project's `tests` is read as declared: one declaring only its assertion has no way to open a test, one with its own script no assertion. |
| `OLDLS-B11` | The Go, TS and Python families say how code defines a name (`definition`) — Go's functions, methods and types, TS's functions, classes and constants bound to an arrow function, Python's `def` and `class` — and a project's own is read as declared. A capture group named `owner` is the type a member belongs to, not the name: Go's captures a method's receiver type. |
| `OLDLS-B12` | The Go family also sees an error held in a field and a sentinel error: `if result.Error != nil` and `return ErrNotFound` handle a failure, and `return nil, result.Error` and `return ErrNotFound` propagate it, which records it as `fmt.Errorf` does; `return e.Error()`, which turns the error into text, propagates nothing. |
| `OLDLS-B13` | Each language family's example says how its code reads an environment variable (`env_read`), capturing the name; what is read is the project's own pattern, and with none `EnvReadPattern` is empty. |
| `OLDLS-B14` | A family knows what can fail in its stack and what handles it (`FamilyFalliblePatterns`: React Query, SWR, fetch and axios for `ts`, a type argument taken; HTTP and SQL for `go`; `requests` for `python`; each with the `name` group that says the function a failure cites), and does not impose them: a project that declared no `fallible_patterns` is measured with none until it adopts them. |
| `OLDLS-B15` | The OCaml family reads an exported function as a top-level `let` or `let rec`, an environment read as `Sys.getenv` or `Sys.getenv_opt` with a literal name, and a loop as `for` or `while`; its example of the chain reads a module opened (`open`, `open!`) or qualifying a name, and is never the project's import pattern by itself. |
| `OLDLS-B16` | A family's fallible patterns say, in their `propagates` group, when a call hands its failure to the caller: for `ts` a call `return`ed or an arrow's body, with or without `await`; for `go`'s HTTP and `python`'s `requests`, a call `return`ed. A call kept in a variable propagates nothing. |
| `OLDLS-B17` | The `ts` family has an example of the test handle patterns for the attribute a project marks its elements with — a conditional handle read as a region, every literal of its branches, nested or not, and none of its condition —; another family, or no attribute, has none; and the example is never applied by itself — a project that declared none is measured with none. (`FamilyTestHandles`) |
| `OLDLS-B18` | `dialect.imports` (a `path` group), `import_names` and `declarations` (a `name` or a `default` group) are the patterns the chain gates read, checked on load like any dialect pattern; a family gives none of them, nor its import resolution, by itself. (`Imports`, `ImportNames`, `Declarations`) |
| `OLDLS-B19` | The `ts`, `go`, `python` and `ocaml` families have an example of the chain patterns — `ts`: imports with lists across lines, side effects, `require`/`import()` and a flow's `runFlow:`, the names they bring, the declarations at the top level and export lists, type imports, the extensions; `go`: single imports and import blocks, top-level declarations; `python`: `from … import` and `import`; `ocaml`: modules opened or qualifying a name, resolved by name —; another family has none. (`FamilyChain`) |
| `OLDLS-B20` | The `ts` family has an example of the mock shapes — `mock_detect` for `jest.mock`/`vi.mock`, the contract, a factory passed and a factory typed — and of `route_pattern` — `name="X"`, a stack's param list, `addResource('x')` —; `python` one of `mock_detect` (`patch`); another family none; never applied by themselves. (`FamilyMocks`, `FamilyRoutePattern`) |
| `OLDLS-B21` | `dialect.test_handles.exposed` may capture a `suffix`: the segment a unit adds to a head its caller gives. The `ts` example reads it in a template opening on a value — `${testID}-option-${v}` gives `-option-`, `${prefix}${key}` an empty one. (`FamilyTestHandles`) |
| `OLDLS-B22` | `dialect.generic_basenames` lists the file names that are a role in their folder (`handler`, `index`), compared ignoring case; every family's example carries the usual ones, and none is applied by itself. (`IsGenericBasename`, `ExampleGenericBasenames`) |
| `OLDLS-B23` | The `ts` example's `type_import_pattern` reads an import of types only written any of three ways: `import type {…}`, braces whose every name is a type — `import { type A, type B as C }` —, and `typeof import('…')`, which its imports read as a statement of its own; braces holding one value name, and a `require('…')`, are no types-only import. (`FamilyChain`) |
| `OLDLS-B24` | The `ts` family has an example of a navigation call, its destination in the group `route`; another family has none. (`FamilyNavigationCall`) |

## Invariants

| Code | Statement | Why |
| --- | --- | --- |
| `OLDLS-I01` | Every pattern a built-in family or a naming default brings compiles. A built-in pattern that did not compile would be read as undeclared, and the gate would approve in silence. | resolves every known family and compiles each of its non-empty patterns |

## Exclusions

| Code | Statement | Why |
| --- | --- | --- |
| `OLDLS-X01` | No family brings a collection query: that pattern is always the project's to declare. | The query that returns many records is vendor-specific (a DynamoDB project and a SQL project look nothing alike); a built-in guess would name one vendor's API and be blind to the rest. |

## Errors

none — the table is data; an unknown family has no example.
