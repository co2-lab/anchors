<!-- @anchors
  code: CLPNC
  updated_at: 2026-12-25
  layer: comando
-->
# CliPanel — what a project's panel reads, written in one process, each part in its own command's protocol

> **Code**: `CLPNC`

## Overview

A panel of the project — a board, the checks, the runs, the branches, the progress, the
roadmap — ran eight commands each time it refreshed, and each loaded the map again: on a large
project, over four seconds and 500 MB a read (reported from a project). `anchors panel --json`
runs the same commands in one process and writes their documents together, as
`anchors.panel/v1`. Each part is exactly what its own command writes, in that command's
protocol, so a reader of the part reads it as it reads the command; the panel adds no format of
its own over them. The map is read once from disk and then from its cache (`.anchors/cache/`).

A part that has nothing to say — no check kept yet, a CI not reachable — does not fail the
panel: it is in `errors`, with what its command said, and the other parts are written. `took`
says how long each part took, so a slow part is seen. The board part keeps the work in hand: the
tickets open, those resolved within `--resolved-since` (7 days by default), at most `--limit`
(500). `--only` and `--skip` choose the parts; `--offline` asks the CI nothing and gives its
result as last read.

A part runs as a part of the panel's run: it records no run of its own for the monitor, opens
no journal event and says no notice — the panel is the one command that ran. The parts run one
after another, never at once: a part borrows the process's output to be read, and two at once
would mix theirs.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project root | `--root`, passed to every part | — | this unit |
| the parts | `--only`, `--skip`: part names | a name no part has | this unit: it chooses nothing |

## Effects

| Effect | Description |
| --- | --- |
| `CLPNC-B01` | `anchors panel --json` writes `anchors.panel/v1`: by part, the document the part's command writes, unchanged; a part whose command writes no document is in `errors` with the last lines its command said, and the others are written. `took` gives each part's time in milliseconds, and `anchorsVersion` the binary that wrote it. Without `--json` it refuses: it is read by a panel. The command is added to the tree by `Register`, given the entry point's own root to run the parts in; given none — a reader of the help, as the site's generator — it refuses to run. |
| `CLPNC-B02` | `--only` keeps only the parts named, `--skip` leaves the parts named out. |
| `CLPNC-B03` | A part runs as a part of the panel: it records no run of its own, opens no journal event and says no notice; the process's output is the panel's again once the part ends. |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CLPNC-E01` | REF[CLPNC-B01]: a part whose command fails, panics, or whose output cannot be borrowed | the part is in `errors` with why; the others are written | one part with nothing to say must not leave the panel empty |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
