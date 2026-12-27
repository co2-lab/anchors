<!-- @anchors
  code: JRNYO
  updated_at: 2026-12-27
  layer: spec
-->
# Journey — the combinations no single unit decides, each decided by a rule

> **Code**: `JRNYO`

## Overview

A unit whose spec, feature, test and mutation are all green covers its own possibilities.
What is left breaks where several meet: the outcome depends on the state of each actor and
on where they come in, each unit is right on its own, and nobody decided the combination. A
rule's `@variants` names the values of one discriminant inside one unit; a journey names
several dimensions, across units (`SPEC_TYPES.md` §6).

A journey is a section of the product doctrine — already where a rule crossing units lives
—: `## Journey: <name>`, its `Entries:` (one more dimension, `entry`), its `Dimensions:`
one per line with their values, some marked `@critical`, and a table of rows
`| <CODE>-J<NN> | dimension=value, … | <rules> |`. A row fixes some dimensions — the others
hold any value — and is decided by the rules, of any unit, that decide what happens there,
or by `impossible: <why>`. An impossible row decides only what it fixes: the dimensions it
leaves free still meet in combinations that can happen, and are decided there.

`journey-decided` asks every pair of values of two dimensions to fall in a decided row —
pairwise, the coverage that finds most interaction defects at a fraction of the product —,
every combination of the critical dimensions too when there are more than two, every row to
be decided, every rule it names to exist and every value it fixes to be declared.
`journey-proven` asks a scenario tagged with the code of each row decided by rules. The
journey's rows realize no doctrine by themselves and use no field: the rules they name do.
`PlanJourney` proposes the rows that decide what is open.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted artifact | a product doctrine of the map | — | the gates' `on: [product]` |
| the journey | a `## Journey` (or `## Jornada`) section, until a heading of its level | a document with none | this unit: it leaves without a verdict |
| the rows | table rows opening with a `-J` code of the declared lengths | a row of another letter | this unit: it is no combination |
| the rules | the rules the map's specs define | — | the specs' reading (`definedRequirements`) |

## Effects

| Effect | Description |
| --- | --- |
| `JRNYO-B01` | A journey's entries are a dimension named `entry`; each dimension line gives its name and values, and `@critical` marks it; a row gives its code, what it fixes and what decides it — rule codes, or `impossible: <why>`. (`ParseJourneys`) |
| `JRNYO-B02` | The required combinations are every pair of values of two dimensions, every value when the journey has one dimension, and every combination of the critical dimensions when more than two are critical. (`Required`) |
| `JRNYO-B03` | A row decided by rules holds every value it fixes and every value of a dimension it leaves free; an impossible row holds only what it fixes. (`Uncovered`) |
| `JRNYO-B04` | `journey-decided` fails naming the combinations no decided row holds, up to eight with how many more, and the way to write the rows. (`checkJourneyDecided`) |
| `JRNYO-B05` | `journey-decided` fails naming a row decided by nothing, a row fixing a dimension or a value the journey does not declare, and the rules a row names that no spec defines; a journey with no dimension fails saying so. |
| `JRNYO-B06` | `journey-proven` fails naming each row decided by rules that no feature scenario carries as a tag; an impossible row asks no scenario. (`checkJourneyProven`) |
| `JRNYO-B07` | A document with no journey leaves both gates without a verdict; with no map they are pending. |
| `JRNYO-B08` | `PlanJourney` proposes rows that, decided, leave nothing open; each fixes every dimension, and none falls in a combination an impossible row fixes. (`PlanJourney`) |
| `JRNYO-B09` | A journey's rows (`-J`) realize no doctrine and use no field: `doctrine-realized`, `spec-realizes-doctrine` and `rule-uses-declared` leave them out. (`isJourneyCode`) |
| `JRNYO-B10` | The catalog holds both gates for product doctrines, informative. |
| `JRNYO-B11` | A journey's row may name, among what decides it, a leg of a product flow of any doctrine of the map (`-L`): `journey-decided` reads it as existing, and a code no spec defines and no flow has is still missing. (`flowLegCodes`) |

## Errors

none — a document is read as text; a spec that cannot be read defines no rule.
