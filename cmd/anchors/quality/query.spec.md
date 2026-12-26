<!-- @anchors
  code: QRYUE
  updated_at: 2026-12-26
  layer: comando
-->
# QueryCommand — `anchors query`

> **Code**: `QRYUE`

## Overview

`anchors query` asks the project in SQL (QRYUA): a statement given as text, read from a file,
or named — the project's `<query.dir>/<name>.sql`, else a recipe Anchors ships. It prints the
rows as columns, or `anchors.query/v1` with `--json`; `--schema` says every table and
`--list` every named query. The MCP tool `query` runs it with a name and its parameters.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the argument | a statement, a name of lowercase letters, digits and hyphens, or nothing with `-f` | an unknown name: refused, saying where to write it | `ResolveQuery` |
| `--param` | `name=value`, repeatable; a leading `:` is dropped | a pair with no `=`: refused | `parseParams` |

## Effects

| Effect | Description |
| --- | --- |
| `QRYUE-B01` | The statement is the argument's text, the file `-f` names, or a named query: the project's `<query.dir>/<name>.sql` (`queries/` when not declared) before a recipe of the same name. (`ResolveQuery`, `namedQuery`, `Recipes`) |
| `QRYUE-B02` | The answer prints its columns aligned, each value cut at 120 characters on one line, with how many rows; `--json` prints `anchors.query/v1`. (`printTable`, `newQueryCmd`) |
| `QRYUE-B03` | `--list` names the project's queries and the recipes, each once, saying which is whose; `--schema` prints every table, column and function, as JSON with `--json`. (`queryNames`, `newQueryCmd`) |
| `QRYUE-B04` | Each `--param name=value` is given to the statement's `:name`. (`parseParams`, `RunQuery`) |
| `QRYUE-B05` | A statement asked again while the map, anchors.yaml, the progress file, the last checks, `issues/`, the saved answers it reads and Anchors itself did not change is answered from the cache without loading the map, saying so; `--fresh` asks again. `--save <name>` keeps the answer as `saved_<name>`, and the last answer is written to `.anchors/query-last.txt`. (`RunQuery`, `queryInputs`, `binaryStamp`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `QRYUE-E01` | A name no query of the project nor recipe has, a `--param` with no `=`, or no statement at all | refused, saying `--list`, the folder to write it in, or `name=value` | The way out is in the message. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
