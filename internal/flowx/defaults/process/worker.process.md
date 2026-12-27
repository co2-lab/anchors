<!-- @anchors
  code: WORKR
  updated_at: 2026-12-27
-->
# Worker — the cycle of whoever does a task from the queue

> **Code**: `WORKR`

The most travelled flow: every task goes through it.

A FLOW does not redraw the work. It FITS actions, and says what to do with each result they
offer. The actions live in `process/actions/` and are reusable: the `map build` here is the same
piece the adoption flow fits, written once.

What the flow adds is the LINK, and that is where rules stop depending on memory. A rule that is
prose ("NEVER close with a blocking gate red") becomes a missing link: the BARRED result has no
link to `done`.

The order inside a task is write, test, ingest, confront. A test run that is not ingested proves
nothing to the gates, and a confrontation before the tests ran judges yesterday's proof.

## Assembly

### WORKR-T01 — pull the next task

Fits: `ACNXT` (`anchors next`)

Results:

- `ACNXT-O01` TASK PULLED → `WORKR-T02`
- `ACNXT-O02` QUEUE EMPTY → `WORKR-T10`

### WORKR-T02 — put in the map the file the task names

Fits: `ACMAP` (`anchors map build`)

`impact` and `check` read the MAP, not the disk: a new file exists for them only after this piece.
Without it both answer "not in the map", and the round is lost looking for why.

Results:

- `ACMAP-O01` MAP UP TO DATE → `WORKR-T03`
- `ACMAP-O02` STAMP LOST → `WORKR-T03`

### WORKR-T03 — compose the step's procedure

Fits: `ACWRK` (`anchors work <step> --for <target>`)

Results:

- `ACWRK-O01` PROCEDURE COMPOSED → `WORKR-T04`
- `ACWRK-O02` TARGET OUTSIDE THE STRUCTURE → `WORKR-T11`

### WORKR-T04 — write the step's artifact

The step says what is written: the spec, the code and its feature, the tests. Anchors generates no
content; whoever works writes it.

The usual order is spec, then code, then test. Code written before its spec is a legitimate path
only when it is DECLARED: a waiver in the commit message says the spec comes after, and why, so
the gate that asks for it reads a decision instead of an oversight.

A review task writes nothing: it confronts what was delivered, and it has a flow of its own.

- `WORKR-T05` (the artifact is written)
- `WORKR-T09` (the spec comes after the code: declare it)
- `WORKR-T17` (the task is a review)
- `WORKR-T18` (the plan or the spec contradicts itself, or did not cover this)

### WORKR-T05 — run the tests the change can break

Fits: `ACTSR` (`anchors test --changed <file>`)

Results:

- `ACTSR-O01` PASSED AND INGESTED → `WORKR-T07`
- `ACTSR-O02` FAILED → `WORKR-T04` (back to writing)
- `ACTSR-O03` NOTHING TO RUN → `WORKR-T07`
- `ACTSR-O04` NO SUITE DECLARED → `WORKR-T06`
- `ACTSR-O05` PASSED, NOTHING INGESTED → `WORKR-T06`

### WORKR-T06 — ingest the reports by hand

Fits: `ACING` (`anchors ingest`)

Results:

- `ACING-O01` SIGNALS WRITTEN → `WORKR-T07`
- `ACING-O02` REPORT REFUSED → `WORKR-T05` (run again, so the report is fresh)

### WORKR-T07 — confront

Fits: `ACHCK` (`anchors check --changed`)

Results:

- `ACHCK-O01` PROMOTABLE → `WORKR-T12`
- `ACHCK-O02` BARRED → `WORKR-T08`
- `ACHCK-O03` JUDGMENT PENDING → `WORKR-T13`
- `ACHCK-O04` OUTSIDE THE STRUCTURE → `WORKR-T11`
- `ACHCK-O05` STALE MAP → `WORKR-T02` (rebuild the map and confront again)

### WORKR-T08 — barred: choose the way out

A blocking gate is red, and there are three honest ways on. None of them is closing the task.

- `WORKR-T04` (fix what the verdict points at)
- `WORKR-T09` (the gate cannot be met here: declare a waiver)
- `WORKR-T14` (treat the issue the gate opened, now or as debt)

### WORKR-T09 — declare the waiver

Fits: `ACWVR` (`anchors commit-msg -m "… [skip-<gate>@<CODE>: reason]"`)

The waiver travels in the commit message, and the delivery repeats it as a decision.

Results:

- `ACWVR-O01` WAIVER ACCEPTED → `WORKR-T12`
- `ACWVR-O02` WAIVER REFUSED → `WORKR-T08`

### WORKR-T10 — nothing to do

Not an error: `anchors next` exits 0. The legitimate end of the round.

> @terminal

### WORKR-T11 — the target is not governed by the Structure

Not "passed". Either a layer is missing from `layers:`, or the file should not be there, and both
are decisions for whoever knows the project, not for the worker.

> @terminal

### WORKR-T12 — record what was delivered

Fits: `ACDLV` (`anchors deliver`)

The intent, the decisions taken alone (a waiver is one), and what is known not to be proved (a
debt is one). The record gives the review its scope.

Results:

- `ACDLV-O01` DELIVERY RECORDED → `WORKR-T15`

### WORKR-T13 — judge what no script computes

Fits: `JUDGE` (the judge flow)

Results:

- `JUDGE-T05` NOTHING TO JUDGE → `WORKR-T07`
- `JUDGE-T06` VERDICT RECORDED → `WORKR-T07` (confront again)

### WORKR-T14 — treat the issue the gate opened

Fits: `ISSUE` (the issue flow)

Results:

- `ISSUE-T04` TREATED → `WORKR-T07` (confront again)
- `ISSUE-T05` DEBT ASSUMED → `WORKR-T12` (deliver, naming the debt in `--uncovered`)

### WORKR-T15 — close the task

Fits: `ACDON` (`anchors done <id>`)

Results:

- `ACDON-O01` CLOSED → `WORKR-T16`
- `ACDON-O02` NO ID → `WORKR-T15` (the pulled task has an id; use it)

### WORKR-T16 — the watcher already queued the next step

Fits: `ACWTC` (the watcher, which fires on its own)

This step is nobody's work: it already happened. When the artifact was saved, the watcher
classified the change and queued the next step. It is drawn because it is what keeps the cycle
going; without it, the worker would seem to depend on someone remembering what comes next.

Results:

- `ACWTC-O01` TASK QUEUED → `WORKR-T01` (pull again)
- `ACWTC-O02` IGNORED → `WORKR-T01` (the change asked for no work; the queue decides)

### WORKR-T17 — review what was delivered

Fits: `REVIS` (the review flow)

Results:

- `REVIS-T05` REVIEWED, NOTHING FOUND → `WORKR-T15`
- `REVIS-T06` NOTHING TO REVIEW → `WORKR-T15`
- `REVIS-T07` REVIEWED WITH FINDINGS → `WORKR-T14`

### WORKR-T18 — the work stopped

The plan or the spec contradicts itself, or did not cover what the task met. Choosing alone would
be the silent decision the delivery record exists to prevent.

> @terminal
