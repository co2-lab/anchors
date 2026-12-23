<!-- @anchors
  code: LKSPL
  updated_at: 2026-12-23
  layer: comando
-->
# LookupCommands — `anchors where`, `anchors refs`, `anchors unit show`

> **Code**: `LKSPL`

## Overview

The three commands print what the lookup unit (`LKPOU`) answers. They read the map, the config
and the newer of the two last checks. The text form is short: a line per piece, rule or hit,
lists cut at `--limit`. `--json` gives the whole answer for a reader or an MCP tool.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the map | `anchors.map.yaml` at the root | missing or unreadable | this unit: refused, naming `anchors map build` |
| the last checks | `.anchors/check-last-changed.json` and `check-last-all.json` | missing or unparsable | this unit: the newer readable one is used, else none |
| `--limit` | a count, 0 for all | — | this unit |

## Effects

| Code | Effect |
| --- | --- |
| `LKSPL-B01` | `where <code\|file>` answers a rule code with its proof (state, suites, when), its spec line, scenarios and tests (each naming when there is none), and its citers outside the unit. It answers a unit code or a file of a unit with the unit. `--json` prints `anchors.where/v1`. (`newWhereCmd`) |
| `LKSPL-B02` | A unit is printed as its pieces, then its rules counted by proof state. `where` lists only the rules not proven. `unit show` gives each rule one line with its state and the lines of its spec, scenarios and tests. Then come the last check's open findings on its files, each with whether it bars, and the citers. (`printUnit`, `ruleLines`) |
| `LKSPL-B03` | `refs <name>` prints the definitions, then the uses. Each hit names its file, line, unit and (in a test) rule, and shows its lines around it, numbered and with the hit marked. The answer ends with the tests of the units that use the name, and says when no `definition:` told definitions apart. A unit or rule code is answered as `where` answers it. `--json` prints `anchors.refs/v1`. (`newRefsCmd`) |
| `LKSPL-B04` | `unit show <file\|code>` answers the unit. `--json` prints `anchors.unit/v1`. (`newUnitCmd`) |
| `LKSPL-B05` | A list longer than `--limit` stops there and says how many more there are, and that `--limit 0` and `--json` give them all. The findings come from the newer of the two last checks, each detail cut to its first line. (`lookupInputs`) |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `LKSPL-E01` | The argument names nothing in the map, or names a file outside any unit. | Refused. `where` points at `anchors refs` for a name, and `unit show` points at `anchors map build` for a new file. | The way out is named instead of an empty answer. |
| `LKSPL-E02` | The map cannot be loaded. | Refused, naming `anchors map build`. | Without the map there is nothing to answer from. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
