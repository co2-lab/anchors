<!-- @anchors
  code: LKPOU
  updated_at: 2026-12-26
  layer: apoio
-->
# Lookup — where a code lives, who uses a name, what a unit holds

> **Code**: `LKPOU`

## Overview

An agent spends most of its calls around an edit: a search for a code or a name, then a read of
each hit. This unit answers those questions from the map, the files the map holds and the last
check, in one call each. It reads and stores nothing of its own. The `where`, `refs` and
`unit show` commands print what it answers, and the MCP tools return it as JSON.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the map | the graph the last build wrote, with its signals | no map | `LKSPL`: refuses, naming `anchors map build` |
| the argument | a file of the map, a unit's code, a file's own code, a rule's code (`CODE-B01`) | anything else | this unit: `KindNone` |
| the files | the map's nodes, read from the root; external nodes are skipped | an unreadable file | this unit: it is left out of the answer |
| the comments and definitions | the project's `comments:` and the dialect's `definition:` | none declared | this unit: nothing is blanked, and no line is told apart as a definition |
| the last check | its findings and when it ran | none | `LKSPL`: no findings, no date |

## Effects

| Code | Effect |
| --- | --- |
| `LKPOU-B01` | `Resolve` says what the argument names: a file of the map (with its unit's code), a rule code whose unit is in the map, a unit's code, or a file's own code (read as its unit's); anything else is `KindNone`. Codes are compared in upper case. |
| `LKPOU-B02` | `UnitOf` lists the unit's pieces ordered spec, feature, test, code, then the rest; each rule its spec declares, in code order, with its places and proof; the lines of the map's files outside the unit that carry the code, in its derived forms too; and the last check's findings on its files that neither passed nor were skipped. |
| `LKPOU-B03` | A rule's places are the first line of its unit's spec that carries the code, the lines of its features tagged `@CODE`, and the lines of its tests that carry the code, each as a whole word. |
| `LKPOU-B04` | A rule's proof is `frozen` when the spec freezes it, `proven` when the spec's fresh proofs prove each of its scenarios, `stale` when its proof is stale, and `unproven` otherwise, with the suites that proved it and when the tests last ran (else when they were ingested). |
| `LKPOU-B05` | `RuleOf` answers the rule from its unit's spec and its citations outside the unit. A unit with no spec has the rule's places and no proof. |
| `LKPOU-B06` | `Citations` match the code as a whole word, so `CODE-B1` does not match `CODE-B10`. Comments are included, and external nodes and the skipped files are left out. |
| `LKPOU-B07` | `RefsOf` finds the name as a whole word outside comments (as `comments:` say them). A line where the dialect's `definition:` captures the name, in any group but `owner`, is a definition, and every other line is a use. Each hit keeps its line as written, `context` lines on each side, its file's unit and kind and, in a test, the nearest rule code above it within 60 lines. The tests of the units that use the name close the answer. With no `definition:` for any file read, the answer says so. |
| `LKPOU-B08` | A unit's rules come in a view alone (`unit show --view`): `rules` gives each rule's code, its proof's state, its spec line cut to 200 characters and its tests' lines cut to 110 — a unit that fits a reader's context —; `judge` gives each rule's spec line and its tests' lines whole, each test with its body: the lines below it up to the first less indented, a closing bracket as indented, the next line carrying a rule's code, or 60 lines. Any other view is refused. (`RulesView`, `testBody`) |
| `LKPOU-B09` | A unit shows the reasons judges left kept in the map on its files — gate, verdict, reason, date —, each marked stale when its file's rev moved since. (`UnitOf`) |
| `LKPOU-B10` | `RulesOf` gives a unit's rules as `UnitOf` gives them — each with its places and proof — without reading who cites the unit, for a reader that needs only the rules (a query); a code no spec of the map has gives none. Each file of the unit is read once, and a line is matched against a rule's expression only when it carries the code. (`RulesOf`, `rulesOf`, `cached`, `lines`, `firstLine`) |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `LKPOU-E01` | A file of the map cannot be read. | It is left out of every list. Nothing fails. @resilient: a missing file holds no line to answer | One unreadable file must not take the answer away. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
