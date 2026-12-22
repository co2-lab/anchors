<!-- @anchors
  code: ACDLV
  updated_at: 2026-12-22
-->
# Action: `anchors deliver` — record what was delivered

> **Code**: `ACDLV`

Closes a stage by recording, in `changes/`, three things: what you say you did (`--intent`), what
the ruler did not decide and you chose alone (`--decision`), and what you KNOW is not proved
(`--uncovered`).

The last two look optional and are not: a silent decision is the origin of most defects that get
past the gates. Declaring them separates assumed debt from forgetting, and gives the review its
scope. After it, the watcher queues the review task.

## Command

    anchors deliver --stage <stage> --unit <unit> --file <file>... \
      --intent "…" --decision "…" --uncovered "…" --date <YYYY-MM-DD>

## Results

### ACDLV-O01 — DELIVERY RECORDED: the record is in `changes/`, and the review is queued
