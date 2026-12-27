<!-- @anchors
  code: PROCS
  updated_at: 2026-12-27
-->
# The process — from an empty folder to a published version

> **Code**: `PROCS`

The process every project follows, at its widest. Each step fits a whole flow, in order: adopt,
the project's own steps before the plan, plan, work the queue, deliver, and let the pipeline
publish. Where a flow ends, this one says where the work goes next.

Anchors sets the rule and helps check it; the agents do the work. This flow is the rule at its
widest: whoever wants to know "where is the work, and where does it go" starts here
(`anchors process show lifecycle`, `anchors process next <step>`).

## Assembly

### PROCS-T01 — adopt the project

Fits: `ADOCA` (the adoption flow)

Results:

- `ADOCA-T05` READY TO PLAN → `PROCS-T02`

### PROCS-T02 — the project's own steps before the plan

> @slot: before_plan

What a project does between adoption and the plan is its own: a prototype, a validation with the
people who will use it, a spike. Anchors does not prescribe it; it gives it a place. Each flow the
project lists in `process.before_plan` in `anchors.yaml` runs here, in order, and the last one's
ends lead to the plan. With none listed, the work goes straight to the plan.

- `PROCS-T03` (no step of the project's left before the plan)

### PROCS-T03 — plan

Fits: `PLANO` (the plan flow)

Results:

- `PLANO-T04` THE LINE STARTED → `PROCS-T04`

### PROCS-T04 — work the queue

Fits: `WORKR` (the worker flow)

Every task the plan queued passes through it, and so do the tasks each saved artifact queues
after it.

Results:

- `WORKR-T10` QUEUE EMPTY → `PROCS-T05`
- `WORKR-T11` OUTSIDE THE STRUCTURE → `PROCS-T07`
- `WORKR-T18` THE WORK STOPPED → `PROCS-T07`

### PROCS-T05 — deliver

Fits: `ENTRG` (the delivery flow)

Results:

- `ENTRG-T11` WITH THE PIPELINE → `PROCS-T06`

### PROCS-T06 — the pipeline confronts and publishes

Fits: `PIPEL` (the pipeline flow)

Results:

- `PIPEL-T05` BACK TO WHOEVER WORKS → `PROCS-T05`
- `PIPEL-T06` PUBLISHED → `PROCS-T08`
- `PIPEL-T07` TAG WITHOUT RELEASE → `PROCS-T06` (fix, tag again, and the pipeline runs again)

### PROCS-T07 — the work stopped

Fits: `TRAVA` (the stalled flow)

Results:

- `TRAVA-T06` BACK IN THE QUEUE → `PROCS-T04`
- `TRAVA-T09` CLOSED WITHOUT DELIVERY → `PROCS-T04`

### PROCS-T08 — version published

> @terminal
