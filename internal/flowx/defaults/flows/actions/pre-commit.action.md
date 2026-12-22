<!-- @anchors
  code: ACPRC
  updated_at: 2026-12-22
-->
# Action: the PRE-COMMIT — the gate nobody calls

> **Code**: `ACPRC`

Installed by `anchors install-hooks`, and from then on nobody types it: it fires on `git commit`,
over the staged files.

It runs the gates of the commit's phase over what is staged (`anchors verify --phase pre-commit
--staged`): incremental, only what the commit touches. The commit-msg hook then reads the message,
and the waivers in it.

## Trigger

    git commit          over the staged files

## Results

### ACPRC-O01 — COMMIT PASSED: no blocking gate red

### ACPRC-O02 — BARRED BY A GATE: a blocking gate failed on what is staged

Suggests: fix it, or declare a waiver in the commit message with `[skip-<gate>@<CODE>: why]`
(`anchors guide waivers`).

### ACPRC-O03 — BARRED FOR A MISSING MAP: a GOVERNED file outside the map

The case that catches whoever does not know it. A new file that matches a layer but that
`map build` has not registered yet: outside the map NO gate confronts it, and the commit would
certify work nobody checked.

Suggests: `anchors map build`, and commit again.

### ACPRC-O04 — IGNORED: a file the Structure does not govern

`package.json`, a lockfile, a CI file. Anchors has no jurisdiction over them, and barring here
would charge a ruler to whoever never accepted it.
