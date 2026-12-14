<!-- @anchors
  code: FLWSO
  updated_at: 2026-12-14
  layer: config
-->
# Flows — the board's workflows

> **Code**: `FLWSO`

## Overview

`workflow.flows` declares the board's workflows: the columns a card passes through, the moves
between them, who may make each move and what it requires. Every column and move has an `id` —
what Anchors writes and reads behind the scenes: the `anchors:<id>` label, the protocol, the
commands — and a `name`, what a person reads. A project with no flow declared works by Anchors'
own (`DefaultFlow`), which `anchors workflow --yaml` writes as the block to paste.

```yaml
workflow:
  flows:
    - id: feature
      name: Feature
      default: true
      branches: { only: ["feat/*"], never: [main] }
      columns:
        - { id: to-do, name: To do, category: todo, initial: true }
        - { id: doing, name: Doing, category: doing, active: true, claims: true, wip: 3, branch: "feat/{card}-*" }
        - { id: done, name: Done, category: done, final: true, resolution: done }
      transitions:
        - { id: start, name: Start, from: to-do, to: doing, who: [agent, human] }
        - id: finish
          name: Finish
          from: doing
          to: done
          requires: [pr-merged, { gate: "vr-*", clean: diverge, scope: card }]
```

A column's roles are a closed vocabulary, each one something Anchors acts on: `category` (todo,
doing, waiting, done), `initial` / `initial_for`, `final` with its `resolution` (done, cancelled,
discarded), `active`, `claims`, `needs_person`, `review`, `attention`, `backlog`, `wip`, `branch`. A move's
`requires` is a check Anchors knows (pr-open, pr-approved, pr-merged, ci-green,
blocking-gates-pass, comment, judged), a gate — a name or a pattern — clean up to a level
(`fail`, `diverge`, `pending`) on a scope (`card`, `branch`, `project`), or the branch the move is
made from.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a flow, column or move | an id (lower case, words joined by hyphens) and a name | none, or an id repeated | this unit, refusing the file |
| a role, who, requirement, then | the words of its vocabulary | any other | this unit, refusing the file |
| a gate pattern | a name or glob matching a declared gate | one matching none | this unit, refusing the file |
| a branch pattern | a glob, with `{card}`, `{kind}`, `{code}` | an unreadable glob | this unit, refusing the file |

## Effects

| Effect | Description |
| --- | --- |
| `FLWSO-B01` | The project's flows are the declared ones, or Anchors' own when it declares none; Anchors' own is valid by the same rules, with the columns future, to-do, in-progress, ready-to-review, in-review, ready-to-test, in-test, ready-to-release, production, needs-user, done and discarded. (`FlowsOf`, `FlowsDeclared`, `DefaultFlow`) |
| `FLWSO-B02` | A card follows the first flow whose `applies_to` takes its kind or a label, else the default flow, else the first; it is born in the column initial for its kind, else the initial one. (`FlowFor`, `InitialColumn`, `Column`) |
| `FLWSO-B03` | The moves that leave a column are those naming it in `from`, and the `*` moves when the column is not final. (`MovesFrom`) |
| `FLWSO-B04` | A requirement is read as a check's name or as a map, and written back the same way. (`FlowRequirement`, `FlowFrom`) |
| `FLWSO-B05` | A flow is refused when an id is missing or repeated, a word is out of its vocabulary, a final column has no resolution or a resolution is on a column that is not final, a move cites a column that does not exist or leaves a final one without `reopen`, no column is initial or final, a column is reached from no initial one or leads to no final one, a requirement is not exactly one of a check, a gate or a branch, a gate pattern matches no declared gate, or more than one flow is the default. (`validateFlows`) |
| `FLWSO-B09` | The names of Anchors' own flow — the flow, its columns and its moves — are in the project's language (`lang:`), or English when the catalog has none; the ids never change. A declared flow keeps the names the project wrote. (`flowName`) |
| `FLWSO-B07` | A flow may have one column with `attention: true` — where the cards waiting for a person show, whatever column they are in —, which is no initial nor final column and needs no move into it; a second one, or one that is initial or final, refuses the file. Anchors' own flow has it, `needs-user`. (`AttentionColumn`) |
| `FLWSO-B08` | `workflow.events` says where the cards' events go — `files`, `hook`, both — and how many stays the state keeps per card (20 by default, 0 for all); a destination of no name, a hook store with no command or URL, a hook with no hook store, or a hook with both a command and a URL refuses the file. (`EventsTo`, `TrailKeep`, `validateEvents`) |
| `FLWSO-B06` | A card in a column carries the label `anchors:<id>` in a backend of labels: every column but a final one resolving it as done — there the issue is closed —; the labels of all flows are listed once each. (`FlowLabel`, `LabelColumns`, `FlowLabels`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `FLWSO-E01` | REF[FLWSO-B05]: a flow a board could not follow refuses the file before any command reads it | — | — |
