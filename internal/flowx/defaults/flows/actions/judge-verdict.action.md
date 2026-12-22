<!-- @anchors
  code: ACJVD
  updated_at: 2026-12-22
-->
# Action: `anchors judge` — record the verdict

> **Code**: `ACJVD`

Records the verdict of a judgment gate on a target. `--reason` is NOT a verdict sentence: it is
the whole REPORT, and it becomes the issue's body, verbatim.

The stamp carries the target's revision, so the verdict AGES when the target changes and the gate
asks again. That is what keeps a "pass" from holding forever over a file that is already another.

## Command

    anchors judge <target> --gate <g> --verdict pass|fail|waived --reason "<REPORT>"

## Results

### ACJVD-O01 — PASSED: the target meets the conformance points

Resolves the earlier issue, if there was one.

### ACJVD-O02 — FAILED: the target breaks one or more points

Opens the issue with the report. That is why the report matters: without it, someone will process
the target again later just to find out what to fix.

### ACJVD-O03 — WAIVED: the point does not apply to this target

The third verdict. It exists because one guide governs several kinds of target, and a point
written for a screen does not apply to a model: forcing `pass` or `fail` there would assert what
was not measured.
