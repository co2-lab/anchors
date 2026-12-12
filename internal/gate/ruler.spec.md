<!-- @anchors
  code: RLRVG
  updated_at: 2026-12-12
  layer: gate
-->
# RulerRev — the revision of what a judge reads

> **Code**: `RLRVG`

## Overview

The ruler of a judgment is what the judge reads to answer it: the gate's guide (a file of the
project or a URL), the gate's question and every Anchors guide the question or the guide names
(`anchors guide <name>`), which ship inside the binary. A judgment records the revision of its
ruler (EDSTD-B28), and holds only while the ruler is the same: a guide that changes asks its
targets again, as a target that changes does.

Without it, a judgment whose gate declared no `governs:` edge was kept on the target's own edges,
and nothing about the guide reached it: a project changed its guide and every target kept the
verdict given against the old one.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the gate | any gate | — | this unit: a gate that is not a judgment has no ruler |
| the guide | a path relative to the root, or a URL | one that cannot be read | this unit: an unread ruler is empty, and moves nothing |
| the Anchors guides | the map the governance commands register | a name it does not hold | this unit: an unknown name adds nothing |

## Effects

| Effect | Description |
| --- | --- |
| `RLRVG-B01` | A judgment gate's ruler revision changes when its guide's content changes, when its question changes, and when an Anchors guide its question or guide names changes; it stays the same otherwise. (`RulerRev`, `SetEmbeddedGuides`) |
| `RLRVG-B02` | A gate that is not a judgment, or whose guide cannot be read, has an empty ruler revision. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RLRVG-E01` | REF[RLRVG-B02]: a guide that cannot be read gives an empty ruler, which moves no judgment | — | — <!-- @resilient: an unread guide moves nothing and the judgment gate still runs; a guide URL that answers nothing fails the check before any gate runs (judgmentGuides), which is where it is said --> |
