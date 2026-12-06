<!-- @anchors
  code: BRPRB
  updated_at: 2026-12-06
  layer: spec
-->
# BranchPropagate — what a branch must carry back, refused when it is overdue

> **Code**: `BRPRB`

## Overview

The branch flow says what each branch may receive (`merges:`); nothing said what must come
back. A release branch received thirty hotfixes after a version went to the stores, nothing
asked them to return to review and develop, and the release met them all at once — a merge
of hours, and a back-merge of hundreds of conflicts (reported from a project).

`branch_flow.propagate` declares it (`BFSBR-B07`): every commit of a source reaches the
branches it propagates to. What is confronted is one set — the commits of the source that what
goes up will not contain. Within `propagate_within` a missing commit only informs. Past it,
or at once with no window, work goes up only if it already holds every overdue source: the
merge that carries a source over does, and so does work built on a branch that already
received it; anything else is refused, saying which branch to bring into which, how many
commits and which pull requests their subjects name.

The same confrontation runs where work goes up: the pre-push hook, with the refs git sends
(`--pre-push`); `anchors branch check` on a pull request — its merge will hold the base and
the head —; and `branch check --push` on the commit a push brought. Each branch is read at its
remote-tracking ref when the copy has one, fetched fresh before a push is confronted, else at
the local branch; a branch the copy does not have leaves its pair unconfronted, saying so.
No rule of the server, no pull request opened by Anchors: the refusal says what to do, and a
person or an agent does it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the flow | `branch_flow.propagate` and `propagate_within` | none declared | this unit: nothing is confronted |
| a branch | its remote-tracking ref, else its local branch | a branch the copy does not have | this unit: the pair is skipped, saying why |
| what goes up | the commits a push sends; a pull request's base and head | a deletion | this unit: it pushes nothing |

## Effects

| Effect | Description |
| --- | --- |
| `BRPRB-B01` | Each declared pair says the commits of the source the destination lacks, when the oldest was committed, and whether it waited past `propagate_within` — any missing commit, with no window. (`propagationReport`) |
| `BRPRB-B02` | A branch the copy does not have leaves its pair unconfronted, saying which. |
| `BRPRB-B03` | Past the window, work that does not hold an overdue source is refused, naming for each pair the branch to bring into which, how many commits, the pull requests their subjects name (`#64–#76` when in sequence) and the oldest date. (`propagationVerdict`, `pullRequestsOf`) |
| `BRPRB-B04` | Work that holds every overdue source passes: the merge carrying it over, and work built on a branch that received it. |
| `BRPRB-B05` | Within the window, the missing commits inform and the work goes up. |
| `BRPRB-B06` | `--pre-push` reads the refs git sends — local ref, local sha, remote ref, remote sha — and confronts each commit pushed, after fetching the flow's branches; a deletion pushes nothing. (`prePushPropagation`) |
| `BRPRB-B07` | `anchors branch check` confronts a pull request with what its merge will hold, its base and its head; `branch check --push` confronts the commit pushed; with no `propagate`, nothing is confronted. (`checkPullPropagation`) |
| `BRPRB-B08` | `anchors branch propagation` says each pair's state for a person; with `--json` it writes `anchors.propagation/v1`; with no `propagate` declared it says so. (`propagationText`) |
| `BRPRB-B09` | The pre-push hook keeps the refs git sends and hands them to the propagation step, which a binary older than it skips. |
| `BRPRB-B10` | With `--conflicts`, each pair the destination lacks commits of also says the files the merge of the source into it would leave in conflict, or why they cannot be told (`BRDSB`). (`conflictsLine`) |

## Errors

none — a branch git cannot compare leaves its pair unconfronted, saying why.
