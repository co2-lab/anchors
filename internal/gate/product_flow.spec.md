<!-- @anchors
  code: PRFLA
  updated_at: 2026-12-27
  layer: spec
-->
# Product flow — the doctrine end to end, every branch decided by a rule

> **Code**: `PRFLA`

## Overview

A doctrine's rules hold for many screens, and each spec says which it realizes; a journey
decides the combinations no single unit decides. What neither said is the way through: from
where the person comes in, step by step, through every branch, to where each way ends. The
screens' Out tables said where each screen leads, and nothing tied them into one path that
says which rule decides each turn — a project with four doctrines and 140 screens had no flow
at all.

A product flow is a section of the doctrine, `## Flow: <name>` (`Fluxo:`, `Flujo:`): its
`Entry:`, the screens it leaves aside (`Out of flow:`), and a table of LEGS, one per way out
of a step — `| <CODE>-L<NN> | <step> | <when> | <next step, or end: <outcome>> | <the rules
that decide it> |`. A step is a screen, by its name, route or code, or any unit by its code (a
service, a job). Four gates confront it:

- `flow-linked` — each step names a unit of the map, and each leg between two screens follows
  a navigation the app has (an Out row or a navigation flag);
- `flow-decided` — each leg is decided by rules that exist; the doctrine's rules a step
  realizes and no leg names are a divergence;
- `flow-complete` — the entry reaches every leg, the flow ends, no step is a dead end, and
  every navigation out of a screen of the flow is a leg or said to be out of it;
- `flow-proven` — each leg has a scenario tagged with its code.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the document | a product doctrine with `## Flow:` sections | a document with none | this unit: no verdict |
| the legs | table rows opening with a `-L` code of the declared lengths | a row of another letter | this unit: it is no leg |
| the steps | a screen's name, route or code; a spec's unit code | anything else | `flow-linked`, which names it |
| the navigation | the screens' Out tables and the code's navigation flags | — | the navigation chain (`NCGNV`) |

## Effects

| Effect | Description |
| --- | --- |
| `PRFLA-B01` | A flow's section is read into its name, its `Entry:`, its `Out of flow:` screens and its legs — code, step, when, next, the rules that decide it —; a next written `end: <outcome>` (`fim:`, `fin:`) ends the flow with that outcome; a section ends at the next heading of its level or above. (`ParseProductFlows`) |
| `PRFLA-B02` | `flow-linked` fails naming each step that is no screen and no unit code of the map, each leg between two screens the app's navigation does not lead along, a flow with no entry and a flow with no leg; with all linked it passes. (`checkFlowLinked`) |
| `PRFLA-B03` | `flow-decided` fails naming each leg decided by no rule and each rule a leg names that no spec defines; the rules of the doctrine that a step's spec realizes and no leg of the flow names are a divergence, named. (`checkFlowDecided`) |
| `PRFLA-B04` | `flow-complete` fails naming a flow with no end, each leg leading to a step with no leg of its own, each leg the entry does not reach, and each navigation out of a screen of the flow that is no leg and leads to no screen listed `Out of flow:`. (`checkFlowComplete`) |
| `PRFLA-B05` | `flow-proven` fails naming each leg no feature scenario carries as a tag. (`checkFlowProven`) |
| `PRFLA-B06` | A document with no flow leaves the four gates without a verdict; with no map they are pending. |
| `PRFLA-B07` | A flow's legs (`-L`) realize no doctrine and use no field: `doctrine-realized`, `doctrine-not-duplicated` and `rule-uses-declared` leave them out, as a journey's combinations. (`isCombinationCode`) |
| `PRFLA-B08` | The catalog holds the five gates for product doctrines, informative. |
| `PRFLA-B09` | `PlanProductFlow` walks the app's navigation from the entry screen — the Out tables and the code's navigation flags — and proposes a leg for every navigation out of every screen it reaches, with the Out row's action as its `when` and its rule as what decides it, and an end where a screen leads nowhere or a stop is reached, not walking past it; the rules of the doctrine each step's spec realizes are listed by step; a leg the doctrine's flow of the same name already has is not proposed again; an entry that is no screen is an error. (`PlanProductFlow`) |
| `PRFLA-B10` | A leg may be decided by a rule of a doctrine of the map — its own or another's: `flow-decided` (and `journey-decided`) read the rules the specs and the doctrines define, not their journey rows or legs. (`definedRules`) |
| `PRFLA-B11` | A leg's next may be `flow: <name>` (`fluxo:`, `flujo:`): the way goes on in that flow, from its entry — one of the same doctrine first, then the one of any doctrine of the map. To `flow-complete` the leg ends this flow; `flow-linked` names a flow no doctrine has, or a name several doctrines give their flows. (`ParseProductFlows`, `mapFlows`) |
| `PRFLA-B12` | `flow-exceptions` asks, for each flow, that every error the spec of a step declares (its defined rules of the error letter, `-E`) decide a leg out of that step — an exception, which goes to a screen, back to a step, to an end or into another flow; the errors no leg takes are named by step. A flow with no error to take passes. (`checkFlowExceptions`, `specErrors`) |
| `PRFLA-B13` | `PlanProductFlow` proposes, for each screen it reaches, a leg for every error its spec declares that the flow of the same name takes nowhere out of it — marked an exception, the error's condition as its `when`, the error's rule as what decides it, where it goes left to whoever writes the flow. (`PlanProductFlow`) |
| `PRFLA-B14` | `FlowTree` draws each flow from its entry — every leg out of every step, an exception marked `!`, an end `■`, a leg into another flow opening that flow there from its entry —; a step already on the way is a cycle `↺`, a step already drawn is pointed at `↑`, a flow already open on the way is a cycle; a document with no flow, or no flow of the name asked, is an error. (`FlowTree`) |
| `PRFLA-B15` | A leg whose next is its own step — the way an error takes to try again — stays on the screen: `flow-linked` asks it no navigation. (`checkFlowLinked`) |
| `PRFLA-B16` | `flow-proven` and `journey-proven` ask each leg, and each decided journey row, a run that proved it too: the doctrine's signal holds the legs and rows an ingested report passed (`anchors ingest` crosses a report's codes with the doctrine's `-L` and `-J`). A tagged code no run proves is named, with how to run and ingest it; with no run ingested into the doctrine at all the verdict is pending, after one it fails. (`provenVerdict`) |

## Errors

none — a document is read as text; a spec that cannot be read defines no rule.
