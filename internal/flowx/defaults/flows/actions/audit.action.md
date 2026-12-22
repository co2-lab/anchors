<!-- @anchors
  code: ACAUD
  updated_at: 2026-12-22
-->
# Action: `anchors audit` — everything open on one file

> **Code**: `ACAUD`

Gathers everything open about ONE file, gates and doctor, to fix it in one pass.

It exists because opening a file is expensive: if you are going to open it, fix everything it has,
instead of coming back three times for three different findings.

## Command

    anchors audit <file>

## Results

### ACAUD-O01 — SOMETHING OPEN: the dossier lists what is open

### ACAUD-O02 — NOTHING OPEN: the file has no pending item
