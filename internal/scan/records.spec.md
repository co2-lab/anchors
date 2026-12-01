<!-- @anchors
  code: DCRCD
  updated_at: 2026-12-01
  layer: scan
-->
# Decision records — the decisions the code depends on, in the project's own codes

> **Code**: `DCRCD`

## Overview

The decisions a project's code depends on — its ADRs, its minor decisions, its requirements, its
principles — are records in its own scheme of codes (`ADR-0003`, `D-17`, `RNF-02`), kept in the
files of layers of their kind (`kind: adr`, `decision`, `requirement`, `principle`, `premise`)
that declare the pattern of their codes (`code_pattern`) and, when the project writes statuses in
its own words, their canonical names (`statuses: { aceita: accepted }`).

```yaml
layers:
  adrs:      { kind: adr,      pattern: "docs/adr/[0-9]*.md", code_pattern: 'ADR-\d{4}' }
  decisions: { kind: decision, pattern: "docs/decisions.md",  code_pattern: 'D-\d+', statuses: { aceita: accepted } }
```

A record is a document — an ADR, whose code is in its title or header — or a row of a table whose
first cell is the code — a log. Its status is one of `proposed`, `accepted`, `superseded`,
`rejected`, `deprecated`; a superseded one names its successor (`superseded by D-21`); a decision
no code carries out says so with the no-code mark and its reason. A file cites a record by writing its code, as a rule
is cited — that is how the code says what decision it realises.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `code_pattern` | a regular expression | another | the configuration (CNFGO-E17) |
| a status | a canonical name, or a word the layer maps to one, starting the cell | another | this unit: kept as written, which `record-shape` reports |

## Effects

| Effect | Description |
| --- | --- |
| `DCRCD-B01` | A log's rows whose first cell is a code are records, each with its kind, line, status — in the project's words, a synonym starting the cell —, the successor of a superseded one and why one is realised by no code, from its no-code mark. (`extractRecords`, `statusOf`) |
| `DCRCD-B02` | A document whose title or header names a code is one record, its status and successor read from its text; a layer with no code pattern has no records. (`extractRecords`, `ExtractRecords`) |
| `DCRCD-B03` | The record codes a file names, by every record layer's pattern, are its citations, sorted and once each; a record file's own codes are not citations of it; a gate reads a cell's citations the same way. (`recordCites`, `CitesIn`) |
| `DCRCD-B04` | A layer that names its columns (`columns:`) reads each field of a row from the cell under the header it names — without emphasis, code marks and case —, its status from its status column alone, and the record codes the row names other than its own as the record's citations. (`fieldsOf`, `rowCites`) |
| `DCRCD-B05` | Each kind of record has its own canonical statuses: a risk is open, mitigated, accepted or closed; a threat's control planned, implemented, tested or accepted; a vulnerability open, fixed or accepted; the rest proposed, accepted, superseded, rejected or deprecated. (`StatusesOf`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
