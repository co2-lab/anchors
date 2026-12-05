<!-- @anchors
  code: JRPLJ
  updated_at: 2026-12-05
  layer: spec
-->
# JourneyPlan — `anchors journey plan`: the rows that decide what a journey leaves open

> **Code**: `JRPLJ`

## Overview

`journey-decided` (`JRNYO`) names the combinations a journey leaves open, and with many
dimensions they are many: three of three values and one of two already ask 27 pairs.
Writing a row per pair would bury the decision under repetition. This command proposes
few rows that hold every open combination — each fixing a value of every dimension, none
falling in what an impossible row fixes (`PlanJourney`) —, numbered after the doctrine's
last combination and carrying its code, with the last column left for whoever decides: the
rules that decide the row, or `impossible: <why>`. It writes nothing: the decision is a
person's, and a row copied undecided still fails the gate.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the doctrine | a file path, relative to the root or absolute | a file that cannot be read | this unit: the command fails with the read error |
| the project | a root with an `anchors.yaml` | none | this unit: the command fails saying how to create it |

## Effects

| Effect | Description |
| --- | --- |
| `JRPLJ-B01` | For each journey with open combinations, the command prints how many are open and the rows that decide them, numbered after the doctrine's last `-J` and carrying the doctrine's code, each fixing every dimension, the last column left to decide. (`journeyPlanText`) |
| `JRPLJ-B02` | A journey with nothing open says every combination is decided. |
| `JRPLJ-B03` | A document with no journey says so, pointing at `anchors guide journey`. |

## Errors

| Code | Condition | Response |
| --- | --- | --- |
| `JRPLJ-E01` | The doctrine cannot be read | the command fails with the read error |
