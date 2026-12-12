<!-- @anchors
  code: CNCRN
  updated_at: 2026-12-12
  layer: config
-->
# Concerns — the subjects every open plan answers

> **Code**: `CNCRN`

## Overview

`concerns:` lists the subjects that cut across every target — security, performance, privacy,
observability, accessibility, what the project names — and that every open plan answers
(`plan-concerns`). The project chooses the list: Anchors seeds a starting one on `init` and
never decides which subjects matter.

```yaml
concerns:
  - name: security
    ask: who may do what, and which threats apply
  - name: performance
    ask: the time, memory and volume budget
```

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `name` | lower case, a letter first, words joined by hyphens | anything else, or a name repeated | this unit, refusing the file on load |
| `ask` | any text, or nothing | — | this unit |

## Effects

| Effect | Description |
| --- | --- |
| `CNCRN-B01` | A concern declares its name and an optional question; the names are read in the declared order, and a concern's question by its name — empty when it has none or is not declared. (`ConcernNames`, `ConcernAsk`) |
| `CNCRN-B02` | A name outside the grammar, or declared twice, refuses the file, naming the concern and how a plan cites it. (`validateConcerns`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CNCRN-E01` | REF[CNCRN-B02]: a name outside the grammar, or repeated, refuses the file before any gate reads it | — | — |
| `CNCRN-E02` | REF[CNCRN-B01]: with no configuration, no concern is declared and no question is read | — | — |
