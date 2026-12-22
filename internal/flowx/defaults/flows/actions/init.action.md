<!-- @anchors
  code: ACINI
  updated_at: 2026-12-22
-->
# Action: `anchors init` — configure the project

> **Code**: `ACINI`

Scans the project DETERMINISTICALLY (no AI), proposes a Structure, and confirms it with questions,
arriving at a correct `anchors.yaml`.

The bulk is inferred from disk. The questions cover only the HUMAN decisions: co-location, layer
granularity, which guides govern which tags.

It triggers the adoption flow: before it there is no decision to take, and every other one is born
from it.

## Command

    anchors init                    interactive
    anchors init --non-interactive  emits the questions as JSON, or applies the answers

## Results

### ACINI-O01 — STRUCTURE INFERRED: the project has code and the disk answered

### ACINI-O02 — EMPTY FOLDER: nothing to infer from

The project does not exist yet. There is no layer to propose and no language to detect, and a
Structure coming out of here would be a guess dressed as configuration.
