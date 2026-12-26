---
title: Asking the project in SQL
description: "anchors query — one SQL statement over the map, the rules, the last check, the issues, the progress and the files' text."
---

An agent that wants to know "which rules no test proves", "which files hold a TODO, by unit" or
"how much open work each demand still has" usually chains searches, reads each hit and writes a
script to join and count what it found. Each step is a tool call, often a permission prompt, and
the script is thrown away. Anchors already keeps most of the answer. `anchors query` asks it in
one statement.

The language is **SQL, in SQLite's dialect**: open, documented, known to every agent. Nothing is
invented.

```bash
anchors query "SELECT code, spec, line FROM rules WHERE proof <> 'proven'"
anchors query unproven-rules                 # a named query
anchors query -f queries/report.sql          # a statement in a file
anchors query --schema                       # every table and column
anchors query --list                         # the named queries and the recipes
```

A statement reads only: it opens with `SELECT`, `WITH`, `VALUES` or `EXPLAIN`, and anything else
is refused. `--json` prints `anchors.query/v1`, `{protocol, columns, rows}`.

## The tables

| Table | One row per |
| --- | --- |
| `nodes` | file the map governs: `id`, `kind`, `code`, `layer`, `rev`, `frozen`, `work_task`… |
| `edges` | relation of the map: `from_id`, `to_id`, `type`, `origin` |
| `rules` | rule a spec writes: `code`, `unit`, `spec`, `line`, `text`, `proof`, `scenarios`, `tests` |
| `judgments` | verdict a judgment gate gave: `node`, `gate`, `verdict`, `current` |
| `evidence` | test file with results: `passed`, `failed`, `skipped`, `line_coverage` |
| `findings` | finding of the last check: `gate`, `target`, `verdict`, `blocks`, `detail` |
| `issues` | file in `issues/`: `state`, `kind`, `gate`, `target`, `owner` |
| `tasks` | task of the progress file: `demand`, `stage`, `weight`, `state`, `tally`… |
| `gates` | gate of anchors.yaml: `name`, `check`, `measures`, `blocking`, `on` |

`anchors query --schema` and `anchors guide query` describe every column. The map is read as it
stands: rebuild it after editing (`anchors map build`). The rules are built only when a
statement names their table, since they read each unit's files.

## The files' text: `grep()`

`grep(pattern, glob)` reads the project's files (`.git`, `node_modules`, `.anchors`, `vendor` and
hidden folders left out) and answers a JSON array of `{file, line, text}`, plus one field per
named group of the pattern. The pattern is RE2; the glob takes `*` within a folder, `**` across
folders and `{a,b}`. Read it with `json_each`:

```sql
-- the TODOs by unit
SELECT n.code, count(*) AS todos
FROM json_each(grep('TODO', '**/*.go')) j
JOIN nodes n ON n.id = j.value->>'file'
GROUP BY n.code ORDER BY todos DESC;
```

## The cache, saved answers and the last answer

An answer is kept in `.anchors/query-cache/` and given again, without loading the map, while its
inputs stand: the map, anchors.yaml, the progress file, the last checks, `issues/`, the saved
answers it reads and Anchors itself. A statement that calls `grep()` is asked each time.
`--fresh` asks again. `--save <name>` keeps an answer as the table `saved_<name>`, joined by later
queries, and the last answer is written to `.anchors/query-last.txt` to read again.

```bash
anchors query "SELECT code, unit FROM rules WHERE tests = 0" --save untested
anchors query "SELECT unit, count(*) FROM saved_untested GROUP BY unit"
```

## Named queries and parameters

A query the project asks often is a file, `queries/<name>.sql` (the folder is `query.dir` in
[anchors.yaml](/docs/anchors-yaml/)), run as `anchors query <name>`. A parameter is `:name` in the
statement, given as `--param name=value`. Versioned with the project, the query is reviewed like
code, and an agent calls it by name instead of writing it again. The MCP tool `query` takes a
`name` and its `params`.

Anchors ships recipes under these names; a project's query of the same name wins:

| Recipe | Answers |
| --- | --- |
| `unproven-rules` | the rules no passing test proves at their revision |
| `rules-without-tests` | the rules no test carries |
| `blocking-findings` | the last check's findings that bar |
| `findings-by-gate` | how many findings each gate gave in the last check |
| `stale-judgments` | the verdicts given at a revision the file left |
| `open-tasks` | the progress file's tasks to do or in progress |
| `failing-tests` | the test files with a failing case |
| `units-without-tests` | the units whose files include no test |
| `grep` | the lines under `:glob` that match `:pattern` |

## More examples

```sql
-- the units with a rule no test carries
SELECT unit, count(*) AS rules FROM rules WHERE tests = 0 GROUP BY unit;

-- the gates that barred in the last check, by layer
SELECT f.gate, n.layer, count(*) FROM findings f JOIN nodes n ON n.id = f.target
WHERE f.blocks = 1 GROUP BY f.gate, n.layer;

-- the open work of each demand, judgments and findings included
SELECT demand, sum(weight) FROM tasks WHERE state IN ('todo', 'doing') GROUP BY demand;
```
