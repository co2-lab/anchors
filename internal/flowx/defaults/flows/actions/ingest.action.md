<!-- @anchors
  code: ACING
  updated_at: 2026-12-22
-->
# Action: `anchors ingest` — turn a test report into proof

> **Code**: `ACING`

Reads the test runner's reports (JUnit, lcov, mutation) and writes their signals into the map. A
test run that is not ingested proves nothing: the gates read the map, not the terminal where the
tests passed.

Each proof is stamped with the content its files had when the run happened, so a file changed
after the run makes the proof stale.

## Command

    anchors ingest --junit results.xml --lcov coverage.info
    anchors ingest --mutation mutation.json

## Results

### ACING-O01 — SIGNALS WRITTEN: the run's proofs are in the map

### ACING-O02 — REPORT REFUSED: the report could not be read

A missing file, a format the reader does not know, a report older than the files it speaks of.
Nothing was written, and the gates still see the run as missing.
