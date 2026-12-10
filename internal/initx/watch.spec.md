<!-- @anchors
  code: WTSGW
  updated_at: 2026-12-10
  layer: infra
-->
# WatchSuggestion — what init offers the project to watch, from its stack

> **Code**: `WTSGW`

## Overview

init offers, as an example the project edits in its own `anchors.yaml`, the outputs its stack writes
and the workers its test runners leave, found by the stack's markers at the root: a `package.json`
and its lockfile, a `Cargo.toml`, a `pyproject.toml` or `requirements.txt`. It is never a rule of
Anchors: what a stack writes is the project's to name.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project's root | a folder, with or without the markers | — | init's caller |
| `package.json` | JSON with `dependencies` and `devDependencies` | a file that is not JSON | this unit (`WTSGW-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `WTSGW-B01` | Every suggestion watches the worktrees, stale after 3 days, and warns below 10% of free memory. (`WatchSuggestion`) |
| `WTSGW-B02` | A `package.json` suggests its dependencies as a `build`, made again by the install of the lockfile found (pnpm, yarn, bun, npm), and the coverage as a `cache`; the jest or vitest it declares suggests its workers, with an age, a memory share and CPUs in tiers by the machine. (`WatchSuggestion`, `jsTestRunners`) |
| `WTSGW-B03` | A `Cargo.toml` suggests `target` as a `build` made again by `cargo build`; a Python project its environment as a `build` and its caches as a `cache`. (`WatchSuggestion`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `WTSGW-E01` | The `package.json` does not read as JSON. | No test runner's workers are suggested; the rest is. | A suggestion is an example: a broken manifest is the project's to fix, and init goes on. <!-- @resilient: the manifest that does not parse is reported by the project's own install --> |
