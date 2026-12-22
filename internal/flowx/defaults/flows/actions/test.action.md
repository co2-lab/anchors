<!-- @anchors
  code: ACTSR
  updated_at: 2026-12-22
-->
# Action: `anchors test` — run the tests the change can break

> **Code**: `ACTSR`

Runs what the PROJECT declared in `tests:` and ingests the reports the run left behind. Anchors
does not know how to run a test; the stack is the project's. It runs the declared `run:` (or
`run_changed:` over the impact path) and binds the `junit:`/`lcov:` reports to the map, the step
that usually gets forgotten.

`--changed` runs only the impact path of what changed, the SAME cut `check --changed` confronts,
so the two never disagree about what the change moves.

## Command

    anchors test --changed <file>...     the impact path of what changed
    anchors test                         the stale files of every declared suite

## Results

### ACTSR-O01 — PASSED AND INGESTED: the run's reports are in the map

### ACTSR-O02 — FAILED: a suite failed, and what it reported was ingested

A failing test is a signal too: it is recorded, and the gates that read it will say so.

### ACTSR-O03 — NOTHING TO RUN: the impact path reaches no test

Not a pass: nothing was measured. A change no test reaches is a finding of its own for the
coverage gates.

### ACTSR-O04 — NO SUITE DECLARED: `tests:` names nothing to run

Anchors cannot run what the project never declared. Run the tests by hand and ingest the reports,
or declare the suite in `tests:` so the next run does both.

### ACTSR-O05 — PASSED, NOTHING INGESTED: the suite declares no report

The tests ran and nothing was bound to the map: to the gates, the run did not happen.

Suggests: declare `junit:` (and `lcov:`) on the suite, or ingest the reports by hand.
