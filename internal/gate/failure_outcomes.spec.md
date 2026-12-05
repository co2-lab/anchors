<!-- @anchors
  code: FLOTF
  updated_at: 2026-12-05
  layer: spec
-->
# FailureOutcomes — each failure a provider declares is answered by who imports it

> **Code**: `FLOTF`

## Overview

The failure gates confront a unit with itself: `failure-declared` asks a failure for each
fallible source, and `failure-handled` asks a handling path for each declared failure. A
file the unit imports counts as a fallible source, and the unit answers it by citing it
once (`FLRAI-B21`). None of that asks what each failure of the provider MEANS to the
consumer, and that is where a defect hides: the provider returns "invalid invite", the
consumer has a generic handling for every 401 that means "session ended", every gate
passes, and nobody chose to show the second for the first.

The doctrine says the border has a side that declares and one that answers
(`SPEC_TYPES.md` §6). A provider — a unit whose file the consumer's code imports, by its
`@dep:` flags — declares its outcomes, its `-E` rules. The consumer answers each on a line
of its spec: `@answers: <UNIT>-E03` (several by comma) on the line of the failure that
handles it, or `@answers: <UNIT>-*: <why>` — a generic handling that holds for every
outcome not answered by name, with the reason it holds. A failure the provider marks
`@resilient` is absorbed there and asks no answer.

An answer is a reference to a contract, not a rule shared between units: the line
carrying it is no citation for `cross-unit-citation` (`CRUCT`). An answer to an outcome the
provider no longer declares is drift — renamed or retired there — and is named.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted artifact | a spec of the map | any other kind | this unit: it leaves without a verdict |
| the providers | the units of the files the spec's code imports (`depends-on` edges from its specified code), each with a spec | an import of no unit, or a unit with no spec | this unit: it is no provider |
| the outcomes | the provider spec's `-E` rules, less those marked `@resilient` | a retired failure | the failure gates' reading (`declaredFailures`) |
| the answers | `@answers:` marks on the spec's lines, by code or `<UNIT>-*:` with a reason | a wildcard with no reason | this unit: it answers nothing |

## Effects

| Effect | Description |
| --- | --- |
| `FLOTF-B01` | Each outcome of a provider the spec answers neither by name nor by its provider's wildcard fails, named with the provider's spec, with the two ways to answer. (`checkFailureOutcomesAnswered`) |
| `FLOTF-B02` | `@answers: <UNIT>-E03, <UNIT>-E04` answers those outcomes; `@answers: <UNIT>-*: <why>` answers every other outcome of that provider. |
| `FLOTF-B03` | A wildcard with no reason answers nothing. |
| `FLOTF-B04` | An answer to an outcome the provider does not declare fails, named as drift. |
| `FLOTF-B05` | A failure the provider marks `@resilient` asks no answer. |
| `FLOTF-B06` | The providers are the units of the files the spec's specified code imports; the spec's own unit and a unit with no spec are no providers, and a spec whose code imports no provider with a declared failure leaves without a verdict. (`providersOf`) |
| `FLOTF-B07` | A node that is not a spec leaves without a verdict; with no map the gate is pending. |
| `FLOTF-B08` | A line answering with `@answers:` is no citation for `cross-unit-citation`. |
| `FLOTF-B09` | The catalog holds the gate for specs, informative. |

## Errors

none — a provider spec that cannot be read is no provider, and with no map the gate is pending.
