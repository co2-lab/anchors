<!-- @anchors
  code: BFSBR
  updated_at: 2026-12-25
  layer: config
-->
# BranchFlow — which branch merges into which, and which branches take no commit

> **Code**: `BFSBR`

## Overview

A release flow goes one way: work branch, then review, then production, with hotfixes taken from
production. Nothing said so, and a flow run backwards — commits on the production branch, the review
branch aligned from it — went unnoticed until someone read the history. `branch_flow:` says it in the
configuration: for each base branch, the head branches a pull request may merge into it, and the
branches that take no commit of their own.

```yaml
branch_flow:
  merges:
    review:     [develop, "hotfix/*"]
    production: [review, "hotfix/*"]
    develop:    [review, production, "hotfix/*"]
  protected: [review, production]
  transitions:
    - {from: develop, to: review, label: promotion}
    - {from: production, to: develop, label: back-merge}
    - {from: "hotfix/*", to: production, label: hotfix}
```

`transitions` label a merge from one branch into another in the project's own words. Anchors gives a
label no meaning: it repeats it to whoever reads the flow, which may turn it into a pull request's
label.

A branch is named by a glob whose `*` does not cross `/`, or by a regular expression after `re:`. The
commands that confront a merge or a commit read this unit (`anchors branch`).

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `merges` | base pattern → list of head patterns | — | the configuration |
| `protected` | list of branch patterns | — | the configuration |
| `transitions` | list of from pattern, to pattern and a label | an entry with a field missing | this unit: refuses the configuration (`BFSBR-E01`) |
| a pattern | a glob, or `re:` and a regular expression | anything else | this unit: refuses the configuration (`BFSBR-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `BFSBR-B01` | A merge of a head into a base is allowed when the base's entry names a pattern the head matches; refused, the base's heads are named. The entry naming the base exactly wins over a pattern that matches it. (`MergeAllowed`) |
| `BFSBR-B02` | A base no entry names takes any head, unless it is protected: a protected branch takes only what an entry allows. With no `branch_flow:`, nothing is guarded. |
| `BFSBR-B03` | A branch pattern is a glob whose `*` does not cross `/` — `hotfix/*` names `hotfix/login`, not `hotfix/a/b` —, or a regular expression after `re:`, matched whole. (`BranchMatches`) |
| `BFSBR-B04` | The bases a head merges into are the bases the flow names by their own name whose entry takes the head, sorted; a base written as a pattern names no one branch and is left out, as is the head itself. (`BasesOf`) |
| `BFSBR-B05` | A merge's label is the label of the first transition, in the order written, whose `from` matches the head and whose `to` matches the base; none matching, it has no label. (`TransitionOf`) |
| `BFSBR-B06` | The entry ruling a base is the one naming it exactly, else the first pattern, sorted, that matches it; the entries taking a head are every key whose heads match it, patterns included, sorted. (`EntryOf`, `EntriesTaking`) |
| `BFSBR-B07` | `propagate` names, for a branch or a pattern of branches, the branches every commit of it must reach, each a branch's own name; `propagate_within` is how long a commit may wait before work is refused, in days (`2d`) or a duration (`12h`), zero when not declared. (`PropagateWindow`, `PropagateKeys`, `IsBranchPattern`) |
| `BFSBR-B08` | An entry is the list of destinations, or `{to, mode, within}`: its mode is what it declares, else `required`; `warn` informs and never refuses. Its window is its own `within`, else `propagate_within`. The list form is written back when the entry says nothing else. (`PropagateTargets`, `UnmarshalYAML`, `MarshalYAML`, `PropagateModeOf`, `PropagateWindowOf`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `BFSBR-E01` | A pattern of `merges`, `protected` or `transitions` is neither a glob nor a regular expression, or a transition lacks `from`, `to` or `label`. | The configuration does not load, naming `branch_flow` and the pattern or the transition. | A pattern matching nothing would leave the flow it guards unguarded. |
| `BFSBR-E02` | `propagate` names a pattern as a destination, a branch propagating to itself, a pattern source that does not say its mode, an entry with no destination, a mode other than `warn` or `required`, a key the entry does not know, or a window (`propagate_within`, `within`) that is no number of days nor duration — a window reads as `Nd` or a Go duration, the form a command's flag takes too (`ParseWindow`). | The configuration does not load, naming `branch_flow` and what is wrong. |
