<!-- @anchors
  code: PLCNP
  updated_at: 2026-12-12
  layer: gate
-->
# PlanConcerns — an open plan answers every concern the project declares

> **Code**: `PLCNP`

## Overview

A project declares in `concerns:` the subjects that cut across every target — security,
performance, privacy, what it names — and this gate asks every open plan to answer each one:
the spec, doctrine or risk that carries it, or why it does not apply.

A plan that never weighed a subject closes as well as one that did. Its objective, phases and
definition of done are all well formed, and nothing says the subject was left out; the specs it
seeds inherit the silence, and the code inherits it from them.

The answer is one line, `@concern <name>: <answer>`, so it reads the same in any language and a
grep finds every answer of the project. A closed plan is history and is not charged: the work
it did is revised by a new plan, not by rewriting the old one.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted artifact | any map node | — | the gate engine, by `on: [plan]`; another kind leaves without a verdict |
| the declared concerns | `concerns:` of anchors.yaml, each with a name and an optional question | a malformed or repeated name | the configuration, which refuses it on load (`CNCRN`) |
| the plan's content | any text | — | this unit |
| the plan's state | the progress file's demand for the plan, and its freeze | — | the progress unit (`DMLDD-B20`) |

## Effects

| Effect | Description |
| --- | --- |
| `PLCNP-B01` | A declared concern the plan does not answer FAILS, naming the concern and its question. (`checkPlanConcerns`) |
| `PLCNP-B02` | An answer is a line `@concern <name>: <answer>`, read after list, quote or emphasis marks; an answer that is empty or starts with TODO counts as not answered and is named as still TODO. (`ConcernAnswers`) |
| `PLCNP-B03` | With every declared concern answered, the gate passes, saying how many. |
| `PLCNP-B04` | An answer naming a concern the project does not declare fails, naming the declared ones — a typo, or a concern to add. |
| `PLCNP-B05` | A closed plan — its demand's work done, or frozen — is skipped: it is the record of what was decided, and the skip points at `anchors drift concerns`. A plan with no demand is open. |
| `PLCNP-B06` | With no `concerns:` declared, or on an artifact that is not a plan, the gate skips: there is nothing for a plan to answer. |
| `PLCNP-B07` | The failing message shows both ways to answer — the carrier, or "does not apply" with the reason — and points at `anchors guide plan`. |
