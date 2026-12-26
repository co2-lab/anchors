<!-- @anchors
  code: QRYUA
  updated_at: 2026-12-26
  layer: infra
-->
# Query — SQL over what Anchors keeps of the project

> **Code**: `QRYUA`

## Overview

An agent that joins or counts what several searches found chains greps and writes a script for
each question. Anchors already keeps most of the answer: the map's nodes and edges, the units'
rules and their proof, the judgments, the test evidence, the last check's findings, the issues,
the progress file's tasks and the gates. This unit builds those as tables of an SQLite database
in memory, adds `grep(pattern, glob)` over the files' text, and answers a statement that reads.
The language is SQLite's SQL, open and documented: nothing is invented.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the map | its nodes, edges, judgments and signals | no map: the tables of the map are empty | `anchors map build` |
| the statement | SQLite's SQL that reads: SELECT, WITH, VALUES, EXPLAIN | a statement that writes: refused | `Run` |
| grep's pattern and glob | an RE2 expression; a glob of `*`, `**`, `?` and `{a,b}` | an expression that does not compile: the statement fails, saying so | `grep`, `globRE` |

## Effects

| Effect | Description |
| --- | --- |
| `QRYUA-B01` | The tables are built from the inputs: `nodes` and `edges` from the map; `judgments` from each node's verdicts, `current` when given at the node's revision; `evidence` from each test node with results; `findings` from the last check; `issues` from each file of `issues/` by its state and header; `tasks` from the progress file, by demand and stage, a counting line saying its kind; `gates` from anchors.yaml; `rules` from each unit's spec, with its line, proof and how many scenarios and tests carry it. (`Open`, `fill`, `issueHead`) |
| `QRYUA-B02` | A statement reads only: one that opens — past comments — with anything but SELECT, WITH, VALUES or EXPLAIN is refused before it runs, and the database is opened read only besides. (`Run`, `readOnly`, `ErrWrite`) |
| `QRYUA-B03` | A statement's `:name` parameters take the values given by name, and its answer is its columns and its rows, text as text. (`Run`, `Result`) |
| `QRYUA-B04` | `grep(pattern, glob)` answers a JSON array of `{file, line, text}` and one field per named group, for each line of a file the glob takes that the pattern matches; it skips `.git`, `node_modules`, `.anchors`, `vendor`, hidden folders and binary files. A glob takes `*` within a folder, `**` across folders, `?` one character and `{a,b}` either. (`grep`, `globRE`) |
| `QRYUA-B05` | The rules are built only when the statement names their table: the other tables answer without reading the units' files. (`Needs`, `Inputs.Need`) |
| `QRYUA-B06` | The schema says every table, column and function with what it holds, for `--schema` and the guide. (`Schema`, `Functions`, `SchemaText`) |
| `QRYUA-B07` | An answer is kept under a key of its statement, its parameters and the fingerprint of its inputs — the path, size and time of change of each input file and of each file under each input folder, a missing one counted too —, and given again while the key holds; past 200 answers the oldest go. A statement that calls grep() is never kept: it reads files the fingerprint does not follow. (`Fingerprint`, `CacheKey`, `Cacheable`, `Cached`, `Keep`) |
| `QRYUA-B08` | An answer saved under a name of lowercase letters, digits and `_` is read by a later statement that names `saved_<name>` as a table with its columns and rows; a name never saved is refused, saying how to save it. (`Save`, `SavedNames`, `loadSaved`, `Inputs.Saved`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `QRYUA-E01` | grep's pattern or glob does not compile | the statement fails with `grep:` and what did not compile | A wrong expression must say so, not answer nothing. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
