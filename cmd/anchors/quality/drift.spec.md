<!-- @anchors
  code: DRFTC
  updated_at: 2026-12-12
  layer: comando
-->
# Drift — the work done under a directive that changed since

> **Code**: `DRFTC`

## Overview

`anchors drift` lists the work done under a directive that changed since, so the new directive
reaches it as planned work, a batch at a time, instead of as a wall of red or not at all:

- targets a judgment gate judged against an older ruler — its guide, its question or an Anchors
  guide the question names changed (RLRVG) —, or before rulers were recorded;
- specs that realize a product doctrine that changed after they were confronted with it;
- closed plans silent on a concern the project declares now (CNCRN) — `plan-concerns` does not
  charge a closed plan, and this is where it is seen.

`--markdown` prints the list as the phases of a revision plan, `judgment_batch` targets per
phase, to paste into a plan made with `anchors new plan`.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the subject | nothing, a judgment gate's name, a judgment gate's guide, a product doctrine's path, or `concerns` | anything else | this unit: refused, naming what it accepts |
| the map | a built map | none | this unit: refused, with how to build it |

## Effects

| Effect | Description |
| --- | --- |
| `DRFTC-B01` | A target whose judgment would hold but for its ruler is listed as judged against an older ruler, under its gate; a target that changed is not drift. (`driftItems`) |
| `DRFTC-B02` | A target whose judgment holds and was recorded with no ruler is listed as judged before rulers were recorded. |
| `DRFTC-B03` | A spec whose realizes edge was stamped against an older revision of its doctrine is listed under the doctrine. |
| `DRFTC-B04` | A closed plan that does not answer a declared concern is listed under the concern; an open plan is not — `plan-concerns` charges it. |
| `DRFTC-B05` | A subject narrows the list: a judgment gate's name or guide to that gate, a doctrine's path to it, `concerns` to the plans; any other subject is refused naming what it accepts. |
| `DRFTC-B06` | `--markdown` prints one phase per batch of `judgment_batch` targets of the same source, each phase titled by what drifted, all in one phase per source at 0. (`driftPhases`) |
| `DRFTC-B07` | With nothing drifted it says so; otherwise it lists each group with its targets and how to revise them as a plan. (`printDriftItems`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DRFTC-E01` | The root cannot be resolved, the configuration does not load or the map is missing. | The command fails naming the cause; with no map it says to run `anchors map build`. | A drift read from no map would say nothing drifted. |
| `DRFTC-E02` | REF[DRFTC-B05]: a subject that is no judgment gate, guide, doctrine nor `concerns` is refused naming what is accepted | — | — |
| `DRFTC-E03` | A plan that cannot be read, a target the map does not hold, or a progress file that does not parse. | The item is skipped and the rest is listed. <!-- @resilient: drift lists what it can read; the unreadable plan or progress is reported by the doctor and by its own gates --> | One unreadable plan must not hide the drift of the others. |
