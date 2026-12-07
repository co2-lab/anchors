<!-- @anchors
  code: MTCNM
  updated_at: 2026-12-07
  layer: spec
-->
# MutantsConcluded — every surviving mutant carries its answer

> **Code**: `MTCNM`

## Overview

A surviving mutant is a change to the code the tests did not notice, and it is one of three
things: a test that is missing, a mutation with no observable effect, or a behaviour no rule
decided — the code chose, and nobody else did. `mutation-score` counts the survivors; it
cannot tell them apart, and only a person can. Left uncounted, the third is the costly one:
the natural way out is a test that kills the mutant, and that test pins as decided what
nobody decided, while the spec never learns of it.

The gate asks each survivor its answer, on its own line or the comment line right above it:
killed by a test (the next run no longer reports it), `@equivalent: <why>`, or
`@spec-gap: <issue>` — the spec is to change, and the survivor waits (⏸) for that decision.
When the rule is written the mark is removed, and the cascade that follows any rule change
asks the scenario, the test and the code.

The lines are the ones the mutation run measured, at its revision (`SGINA-B37`); a run of
another revision may have its lines moved, and is not read: `mutation-score` asks for the
run again. The past — survivors killed by a test before this gate existed — is audited by
the procedure `anchors guide test` teaches.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted artifact | a code node of the map | any other kind | this unit: it leaves without a verdict |
| the mutation signal | the lines where mutants survived, at the run's revision | no run ingested, or a run of another revision | `mutation-score`, which asks for the run |
| the conclusions | `@equivalent:` or `@spec-gap:` with a reason, on the survivor's line or the line above | a mark with no reason | this unit: a bare mark concludes nothing |

## Effects

| Effect | Description |
| --- | --- |
| `MTCNM-B01` | A survivor with no conclusion on its line or the line above fails, naming how many and their lines, with the three ways out. (`checkMutantsConcluded`) |
| `MTCNM-B02` | A survivor marked `@equivalent: <why>` is concluded. |
| `MTCNM-B03` | A survivor marked `@spec-gap: <issue>` waits for the spec (⏸), naming its lines, when no survivor is left open; one left open fails first. |
| `MTCNM-B04` | A mark with no reason concludes nothing, and the failure says so, naming its lines. |
| `MTCNM-B05` | A file with no survivor passes. |
| `MTCNM-B06` | A node that is not code, a file with no mutation run ingested, and a run of another revision leave without a verdict, saying why. |
| `MTCNM-B07` | The catalog holds the gate for code, informative and among the gates that wait for an ingested signal. |
| `MTCNM-B08` | The survivors asked a conclusion are read as `mutation-score` reads the score: the isolated run's when current, else the full run's, else the last ingestion's; a scope kept before its lines were recorded gives none, and the signal's are read. (`survivedLines`) |

## Errors

none — the gate reads the file and its signal; what it cannot read leaves without a verdict.
