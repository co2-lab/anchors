<!-- @anchors
  code: FLPLF
  updated_at: 2026-12-27
  layer: spec
-->
# FlowPlan — `anchors flow plan`: a product flow drafted from the app's navigation

> **Code**: `FLPLF`

## Overview

A product flow (`PRFLA`) says the way through a doctrine: every step, every branch, the rule
that decides each turn. Its raw material is already declared — each screen's Out table, the
code's navigation flags, each spec's `@realizes` —, and writing the flow by hand from it meant
walking 140 screens one by one. This command walks the navigation from an entry screen and
prints the section to write (`PlanProductFlow`): a leg for every navigation out of every
screen reached, with the Out row's action and rule, an end where a screen leads nowhere or
where `--stop` says the way finishes, and, under the table, the doctrine's rules each step
realizes — where each turns the flow is the author's to say. It writes nothing and invents
nothing: the steps, the moves and the rules are the project's.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the doctrine | a file path, relative to the root or absolute | a file that cannot be read | this unit: the command fails with the read error |
| the entry | `--entry`, or the first of `navigation.entry` | none of the two | this unit: the command fails saying where to declare it |
| the project | a root with an `anchors.yaml` and a map | none | this unit: the command fails saying how to create it |

## Effects

| Effect | Description |
| --- | --- |
| `FLPLF-B01` | The command prints the flow section — its name (the entry's, or `--name`), `Entry:`, an `Out of flow:` to fill, and a row per proposed leg numbered after the doctrine's last `-L` and carrying its code: the Out action as its `when` (or a placeholder), `end: <outcome>` for an end, and the Out rule as what decides it (or a placeholder) —, then the doctrine's rules each step realizes, by step. (`flowPlanText`) |
| `FLPLF-B02` | A flow whose every navigation is already a leg says so. |
| `FLPLF-B03` | Without `--entry` the plan starts at the first route of `navigation.entry`. |
| `FLPLF-B04` | `anchors flow tree <doctrine> [--flow <name>]` prints the tree of the doctrine's flows (`FlowTree`), or fails when the document has none. |

## Errors

| Code | Condition | Response |
| --- | --- | --- |
| `FLPLF-E01` | No `--entry` and no `navigation.entry`, or a doctrine that cannot be read. | The command fails saying where the flow starts, or with the read error. |
