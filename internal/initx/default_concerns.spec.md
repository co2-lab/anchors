<!-- @anchors
  code: DFCND
  updated_at: 2026-12-14
  layer: infra
-->
# DefaultConcerns — the starting list of concerns init offers

> **Code**: `DFCND`

## Overview

The `concerns:` list `init` writes when the project accepts it: the subjects that cut across any
stack, each with the question a plan's answer settles, in the language of the run. It is an
example the project edits in its own anchors.yaml — a project with no screen answers
accessibility with "does not apply" in one line, or removes it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the language of the run | any language the catalog carries | — | the i18n catalog, falling back to English |

## Effects

| Effect | Description |
| --- | --- |
| `DFCND-B02` | Init writes Anchors' own board flow into the configuration whole, creating the `workflow:` block when there is none and keeping flows already declared. (`SeedFlows`) |
| `DFCND-B01` | The list is security, performance, privacy, observability and accessibility, in that order, each with a question in the language of the run; every name passes the configuration's grammar. (`DefaultConcerns`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DFCND-E01` | REF[DFCND-B02]: a configuration with flows of its own keeps them; seeding never writes over a declared flow | — <!-- @resilient: keeping the declared flow is the outcome, not a failure; nothing is lost to record --> | — |

