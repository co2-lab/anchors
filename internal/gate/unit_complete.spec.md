<!-- @anchors
  code: UNCMA
  updated_at: 2026-12-21
  layer: gate
-->
# UnitComplete — the pieces that realize a spec EXIST

> **Code**: `UNCMA`

## Overview

Confronts a spec of a GOVERNED layer against the simplest question of the unit: **do the pieces
that realize it exist?** The code it specifies, the feature that covers it, and the test
that proves it.

It exists because the relational gates FAIL OPEN by construction. Without a test linked, the
feature↔test confrontation returns "nothing to confront yet" instead of failing; without code,
the dependency one likewise. The side effect is grave: a lone spec, with no
implementation at all, crosses ALL the gates and the pipeline concludes "can promote" — the green
certifying work that does not exist.

This gate closes the hole from the positive side. Instead of asking "do the pieces match?" — which
requires that they exist —, it asks "do the pieces exist?".

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted artifact | any map node | — (the gate does not choose the target) | the gate engine, which routes by the declared `on:` |
| the map | a built graph, or none | — (an absent map is a case, not an error) | this unit: without a map the verdict is undetermined, never approval |
| the target's layer | a governed layer, a recognized one, or none declared | — | this unit, by the regime declared in the Structure |
| the per-unit waiver | the mark with a written reason beside it | a bare mark, without a reason | this unit: a waiver without a why does not waive |

## Effects

| Effect | Description |
| --- | --- |
| `UNCMA-B01` | An artifact that is not a spec leaves without a verdict: only the spec has a unit to demand. |
| `UNCMA-B02` | A RECOGNIZED layer (declarative regime) leaves without a verdict: it has neither spec nor unit by definition. |
| `UNCMA-B03` | Without a map the verdict is UNDETERMINED. Approving without being able to look would be asserting what was not measured. |
| `UNCMA-B04` | A spec with the three pieces linked passes. |
| `UNCMA-B05` | A spec missing some piece fails, and the verdict NAMES which ones are missing and where each one is born. |
| `UNCMA-B06` | The layer may waive a piece as a block, declared in the Structure. |
| `UNCMA-B07` | The unit may waive a piece in the spec itself, with a written reason — it is the granularity the per-layer waiver does not reach. @realizes DWODC-R01 |
| `UNCMA-B08` | A piece declared TO BE DEVELOPED (`@TBD`) leaves the verdict a declared DIVERGENCE, never approved: it is DEBT, and it stays visible until someone writes it. Measured before the fix: `@TBD` shared a bucket with the permanent waiver, and a spec declaring three unwritten pieces came out green — the honest declaration erased the pending work from the radar. @realizes DWODC-R02 @realizes DWODC-R03 |
| `UNCMA-B09` | A waiver written on a line that DEFINES a rule — its table row, its heading (`### CODE-S01: …`) or its bullet — is that rule's, not the unit's: only a marker on a line of its own waives a piece of the unit. Measured before the fix: the reference app had 308 unit failures, 293 of them per-rule `@no-code:` in table rows read as a unit waiver of code, feature and test. |
| `UNCMA-B10` | A waiver written in a rule's body — under the heading that is the rule's code, up to the next heading of its level or above — is that rule's, and waives nothing of the unit; the unit's waivers are the ones written outside any rule, its table rows and its definition lines. (`unitWaiver`) |
| `UNCMA-B11` | The contradiction between a waived test and the feature's scenarios (UNCMA-I02) names the marker the spec wrote and its line — `@no-test`, else `@no-feature`, else `@no-code`, each of the last two waiving the test with its own piece —; with `@no-code` it adds that the marker waives code, feature and test together, and how to waive one piece alone. (`testWaiverMarker`, `unitWaiverLine`) |
| `UNCMA-B12` | A spec that declares `@no-code` at unit level while a module is tied to it as its code (`specifies`) fails, naming the line and the module: the waiver says the unit has no module, the map says it has one. (`checkUnitComplete`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `UNCMA-I01` | The test is reached in TWO hops — spec → feature → test —, because the one that points at the test is the feature. Checking the test directly on the spec would accuse the whole project of missing tests. | links the unit in two hops and verifies that the gate considers it complete |
| `UNCMA-I02` | Waiving the test and writing a scenario in the feature is a CONTRADICTION, and fails. The two assertions do not coexist: either the scenario is real and someone must prove it, or it should not exist. | declares the waiver, links a feature with a scenario, and verifies the failure |
| `UNCMA-I03` | Waiving the test requires saying WHERE the proof is, and the place has to exist. An orphaned reference fails. | declares the waiver pointing at a nonexistent target and verifies the failure |
| `UNCMA-I04` | The waiver holds only for the declared piece. Waiving one never waives the others. | declares the waiver of one piece and verifies that the rest remain demanded |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `UNCMA-X01` | Does not confront whether the pieces MATCH one another — only whether they exist. | Matching is the work of the relational gates. This one exists precisely because they fail open when the piece does not exist; doing both here would duplicate the ruler. |
| `UNCMA-X02` | Does not judge the QUALITY of any piece. | An empty test satisfies this gate, and that is correct: the ruler here is EXISTENCE. The one that confronts the content is another gate, and confusing the two would make this one fail for a reason it does not know how to measure. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `UNCMA-E01` | A test the map lists is no longer on disk while the gate looks for the test that the `@no-test` reference points at. | That test is passed over and the search goes on through the others: the reference still resolves to a test that is on disk, and fails as orphaned (`UNCMA-I03`) only when none is. | The map can be older than the tree (a test deleted since the last build): a file that is gone proves nothing, and one stale node must not fail a reference that another test resolves. <!-- @resilient: a stale map node is expected between builds, and the next map build removes it --> |
| `UNCMA-E02` | A feature the spec is `covered-by` is no longer on disk while the gate counts the scenarios that would contradict `@no-test`. | That feature is passed over and the next covered feature is counted: a scenario in a feature that is on disk still fails as a contradiction (`UNCMA-I02`). | A feature that is gone asserts no behaviour, so it cannot contradict the waiver; stopping at it would hide the scenario of the feature that is there. <!-- @resilient: a stale map node is expected between builds, and the next map build removes it --> |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
