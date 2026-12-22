<!-- @anchors
  code: ADOCA
  updated_at: 2026-12-22
-->
# Adoption — from the folder to the first plan

> **Code**: `ADOCA`

The flow `anchors init` opens. Before it there is no decision to take; every one is born from it.

The branch is easy to skip in prose ("discover only if the project does NOT exist yet"). As a
flow, the discovery interview is the ONLY way from an empty folder to a Structure.

## Assembly

### ADOCA-T01 — configure the project

Fits: `ACINI` (`anchors init`)

Results:

- `ACINI-O01` STRUCTURE INFERRED → `ADOCA-T03`
- `ACINI-O02` EMPTY FOLDER → `ADOCA-T02`

### ADOCA-T02 — discover what the project IS

Fits: `ACGPJ` (`anchors guide project`)

Five themes and a closing review, one question at a time: purpose and form, language and runtime,
architecture and paradigm, macro structure and file conventions, tooling and formatting, then the
review of contradictions. Without it, the Structure of an empty folder would be a guess.

Results:

- `ACGPJ-O01` DISCOVERY DONE → `ADOCA-T01` (now init has something to infer from)

### ADOCA-T03 — build the map

Fits: `ACMAP` (`anchors map build`)

The watcher, `impact` and `check` need the map to exist.

Results:

- `ACMAP-O01` MAP UP TO DATE → `ADOCA-T04`
- `ACMAP-O02` STAMP LOST → `ADOCA-T04`

### ADOCA-T04 — put the line in motion

Fits: `ACWCH` (`anchors watch start`)

Results:

- `ACWCH-O01` WATCHER RUNNING → `ADOCA-T05`
- `ACWCH-O02` ALREADY RUNNING → `ADOCA-T05`

### ADOCA-T05 — ready to plan

The project has a Structure, a map and a running line.

> @terminal
