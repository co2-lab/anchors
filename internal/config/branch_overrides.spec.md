<!-- @anchors
  code: BROVB
  updated_at: 2026-11-28
  layer: config
-->
# Branch overrides — what a branch pattern changes of the push's demands and of the gates

> **Code**: `BROVB`

## Overview

A project whose agents push to feature branches all day asked the push to run only what is
cheap there — a secret leaked, the types — and every gate where the work lands. One
configuration for every branch could not say both. `branch_overrides:` changes, on the branches
a pattern matches, the push's demands and the gates:

```yaml
branch_overrides:
  "feat/*":
    push_review: { require_gates: false }   # fields of push_review:, replacing the project's
    only_gates: [secrets, typecheck]        # the only gates that run on these branches
    gates:                                  # any field of a gate, by its name
      line-coverage: { blocking: false }
```

A pattern is read as `branch_flow:` reads one (BFSBR): a glob, or `re:` and a regular
expression. A run takes the override of the branch it confronts (CGPCH-B103, PRCMS-B10) — the
pull request's base in CI, where the work lands, so a feature branch's loosened gates never
confront what reaches develop. A protected branch takes no override: what only merges reach
is confronted whole. A gate the override turns non-blocking without a `severity` drops the one
it declared. What the project declares stays as it is: the docs, the map and the catalog read
the gates the file declares.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a pattern | a glob or `re:` and a regular expression, matching no protected branch | a pattern that is none, one matching a branch of `branch_flow.protected` | this unit: refuses the configuration (`BROVB-E01`) |
| `only_gates`, `gates` | the names of gates the project declares; under `gates`, the fields a gate has, `name` apart | another name, another field, `name` | this unit: refuses the configuration (`BROVB-E01`) |
| `push_review` | the fields of `push_review:` (PSRSA) | another field, a value PSRSA refuses | this unit: refuses the configuration (`BROVB-E01`) |
| the branch | what the run names (`ApplyBranch`) | none | the caller: no override is taken |

## Effects

| Effect | Description |
| --- | --- |
| `BROVB-B01` | On a branch a pattern matches, the gates are only those `only_gates` names, when given, in their declared order, each with the fields `gates` gives in place of its own, and `push_review` has the fields the override gives in place of the project's; the declared gates are left as they were, and the run is told the branch, the pattern and how many of the declared gates run. (`ApplyBranch`, `overlayGate`) |
| `BROVB-B02` | A branch no pattern matches, or no branch at all, takes nothing: the gates and the push's demands are the declared ones. (`ApplyBranch`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `BROVB-E01` | A pattern matches a protected branch or is no pattern; `only_gates` or `gates` names a gate not declared; a gate's override has a field gates lack, renames the gate, or leaves levels out of order; `push_review` has a field it lacks or a value it refuses. | The configuration does not load, naming the pattern and the field. | An override no run could take would be found only on the branch it loosened, or would loosen where the work lands. |
| `BROVB-E02` | Two patterns match the branch of the run. | The run fails naming both. | Which of the two wins would be the order of the file. |
