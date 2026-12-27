// @anchors
//   code: GPCGA
//   ref: GVGDG

package governance

// productGuide é a régua da DOUTRINA DE PRODUTO — a regra que atravessa alvos. Este guia
// embutido casa com a versão do binário; a IA o lê antes de escrever qualquer doutrina.
const productGuide = `# Product doctrine guide (the rule that cuts across targets)

Every spec in Anchors has a TARGET: it describes one unit, and co-location ties the four
ends of the unit to the same directory. That is the model's strength — every rule has an
address, and the gate knows where to confront it.

It is also its limit. In a real application many business rules **cut across targets**:
"the credit limit holds for signup, for simulation and for approval" belongs to none of
the three screens — it belongs to the product the three serve.

Without a place for it there were only two ways out, and both are bad:

- DUPLICATE the rule in all three specs, and accept they diverge at the first change;
- pick an ARBITRARY owner, leaving the other two referencing, implicitly, a rule that
  lives somewhere that is not theirs.

Product doctrine is that place.

## Where it lives

    product/<name>.doctrine.md

In the root, outside the target tree, on the same precedent as ` + "`plans/`" + `. The
` + "`product`" + ` kind comes from the PATH: a doctrine born elsewhere is read as a plain
doc, and the spec realizing it points at a file the map does not recognise.

## What it looks like

    <!-- @anchors
      code: LIMIT
      updated_at: 2026-01-15
    -->
    # Credit limit — what holds wherever money moves

    > **Code**: ` + "`LIMIT`" + `

    ## Overview

    Why this rule exists, and what it costs when it is broken. Write the REASON, not
    just the rule: whoever reads it later needs to know what was being defended.

    ## Rules

    ### LIMIT-R03 — the limit is never exceeded
    ### LIMIT-R04 — the limit is reassessed each cycle

The rule grammar is the SAME as the specs': a code, one of the three catalogued forms
(heading, table row, bold bullet), and a letter stating its nature.

## How a spec realizes it

With the ` + "`@realizes`" + ` TAG, on the line of the rule that concretises it:

    ### CRED-V01 — blocks submit above the limit    @realizes LIMIT-R03

The tag, and not a table column, because a catalogued rule has three valid forms and a
column exists only in one of them — with a column, referencing doctrine would force the
spec to change format.

**It is 1 to MANY**: several specs realize the same rule, and one spec realizes several.
That is exactly what the concept exists to allow, and it is why no gate here demands
parity of counts the way ` + "`unit-complete`" + ` does.

## What the spec writes, and what it does NOT

State HERE only what is specific to this unit, and let ` + "`@realizes`" + ` carry the
rest. Copying the doctrine's text back into the spec recreates the defect the whole axis
exists to eliminate: two texts saying the same thing diverge at the first change, and no
gate sees it because both are well-formed.

    WRONG   ### CRED-V01 — the credit limit is never exceeded   @realizes LIMIT-R03
    RIGHT   ### CRED-V01 — disables submit when the amount is above the limit   @realizes LIMIT-R03

## The gates

    plan-doctrine-exists      does the doctrine the PLAN cites exist?
    doctrine-realized         is the doctrine tied to any spec?
    spec-doctrine-exists      does the doctrine the SPEC cites exist?
    doctrine-not-duplicated   does the spec copy the doctrine's text?

` + "`doctrine-realized`" + ` INFORMS and does not fail: a rule decided today to be
implemented next cycle is legitimate work. But it does not go quiet either — a rule
written and never realized is a product decision that never reached the code.

## The way out: ` + "`@TBD`" + `, not ` + "`@no-*`" + `

    @TBD: <reason>       the piece does not exist YET — DEBT, stays visible
    @no-<thing>: <reason>  it will NEVER exist — permanent waiver

On this axis almost every case is the first: the cross-cutting rule is DECIDED before it
is implemented, and that is how product works. A bare marker waives nothing — the reason
is mandatory.

## What doctrine is NOT: the grouping tag

` + "`@feature: checkout`" + ` in a file header is a GROUPING label — it says what slice
the file belongs to, alongside ` + "`@experimental`" + ` and ` + "`@legacy`" + `. Nothing
reads it: no gate, no edge.

The two answer different questions. The tag groups the FILES of a slice; doctrine decides
the RULES that cut across units. A slice may have doctrine, doctrine may span slices, and
neither implies the other. The reasons are written down in the vertical-grouping doctrine
(` + "`VRGRV`" + `).

## Shared data: the rule above the units that write it

When units of different modules write the same data (their headers say ` + "`writes: OrgSeat`" + `),
each is right on its own and nothing says how their writes meet. The rule that reconciles
them lives here, and names the data on its line:

    ### SEATS-R02 — an accepted seat replaces the family plan it covers   @data: OrgSeat

Each writing unit realizes it (` + "`@realizes SEATS-R02`" + ` on the rule of its spec that concretises
it); ` + "`shared-write-decided`" + ` names the data written together with no rule, and the writing
unit that does not realize it.

## Journeys: the combinations no single unit decides

When an outcome depends on the state of several actors and on where one comes in, the
doctrine declares a journey — its dimensions, and each combination decided by the rules
that decide it, or said to be impossible. Its rows carry the letter ` + "`J`" + ` and realize nothing
by themselves: the rules they name do. ` + "`anchors guide journey`" + ` explains how to write one,
and ` + "`anchors journey plan <doctrine>`" + ` proposes the rows that are open.

## Product flows: the doctrine end to end, every branch decided

A journey decides combinations; it does not say the way through. A product flow does: from
where the person comes in, step by step, through every branch, to where each way ends — and
which rule decides each turn. It is a section of the doctrine:

    ## Flow: checkout

    Entry: CartScreen
    Out of flow: HelpScreen, SettingsScreen

    | Leg | Step | When | Next | Decided by |
    | --- | --- | --- | --- | --- |
    | CHKOT-L01 | CartScreen | pays | PaymentScreen | CARTS-A01 |
    | CHKOT-L02 | PaymentScreen | the card is refused | end: nothing is charged | CHKOT-I01 |
    | CHKOT-L03 | PaymentScreen | the card is accepted | ReceiptScreen | CHKOT-R02 |
    | CHKOT-L04 | PaymentScreen | the payment service is down | PaymentScreen | PYMNT-E01 |
    | CHKOT-L05 | PaymentScreen | the session expired | flow: sign in | PYMNT-E02 |
    | CHKOT-L06 | ReceiptScreen | closes | end: the order is placed | RCPTS-B01 |

- A step is a screen — by its name, route or code — or any unit by its code (a service, a
  job): a flow goes through what is not a screen too.
- One row per LEG — one way out of one step. Several legs from the same step are its
  branches. The next is another step, ` + "`end: <outcome>`" + ` where that way finishes, or
  ` + "`flow: <name>`" + ` where it goes on in another flow, from that flow's entry — of this doctrine
  first, then of any: flows splice into one another.
- A flow is the tree of what can happen, not the way things go well: every error the spec of
  a step declares (` + "`-E`" + `) is a leg out of it — an EXCEPTION, decided by the error's rule —
  that goes to a screen, back to the same step to try again, to an end, or into another
  flow.
- Each leg names the rules that decide it: the screen's Out rule that makes the move, and
  the doctrine's rules that turn the flow there. Its code carries the letter ` + "`L`" + ` and,
  like a journey's row, realizes nothing by itself: the rules it names do. A project that
  declares ` + "`rule_types`" + ` adds ` + "`- { letter: L, term: Leg }`" + `.
- ` + "`Out of flow:`" + ` lists the screens the flow's screens can reach and the flow leaves aside.

The gates, informative by default (` + "`on: [product]`" + `):

- ` + "`flow-linked`" + ` — every step names a unit of the map, and a leg between two screens
  follows a navigation the app has (an Out row, or a navigation flag in the code; a leg back to its own step, trying again, needs none — in a
  file no screen specifies, such as a route file, a flag counts for the screen whose rule it
  names: ` + "`@navigates: PYMNT [CARTS-B04]`" + `), and every flow a leg goes on in exists;
- ` + "`flow-decided`" + ` — every leg is decided by rules that exist; a rule of this doctrine that
  a step's spec realizes and no leg names is a divergence: the flow passes through it and
  does not say where it turns;
- ` + "`flow-complete`" + ` — the entry reaches every leg, the flow ends, no step is a dead end,
  and every navigation out of a screen of the flow is a leg or goes to a screen out of flow;
- ` + "`flow-exceptions`" + ` — every error the spec of a step declares is a leg out of that step;
- ` + "`flow-proven`" + ` — every leg has a scenario tagged ` + "`@<CODE>-L<NN>`" + `, end to end, from
  the entry through the leg, and a run of it that passed, ingested into the map (the test
  named after the leg's code; ` + "`anchors ingest --junit <report>`" + ` for an e2e suite proves the
  leg on the doctrine). Written and never run is pending; once a run was ingested, a leg no
  run proves fails.

Two commands help, and write nothing:

- ` + "`anchors flow plan <doctrine> --entry <screen> [--stop <screen>,…] [--name <flow>]`" + ` drafts a
  flow from the navigation already declared: a leg for every Out row and flag reached from
  the entry, with its action and rule; a leg for every error each screen declares, with its
  condition; an end where a screen leads nowhere or a stop is reached; and, under the table,
  the doctrine's rules each step realizes. Legs the flow of that name already has are left
  out. Without ` + "`--stop`" + ` it walks the whole app: cut each flow where its way ends.
- ` + "`anchors flow tree <doctrine> [--flow <name>]`" + ` draws the flows as the tree of their
  possibilities — exceptions marked ` + "`!`" + `, ends ` + "`■`" + `, a splice opening the flow it goes on
  in, ` + "`↺`" + ` for a cycle and ` + "`↑`" + ` for a step already drawn.

The process flows — how the WORK goes, from adoption to a release — are another thing:
` + "`anchors guide process`" + `.

## Freezes: what is kept as it is, recorded here

A FREEZE keeps a part of the project as it is, by decision, until someone thaws it — and the
doctrine is where it is recorded, because it is a decision of the same kind. Each freeze is
an entry coded with the letter F, with its reason, under a section of its own:

    ## Freezes

    - **LIMIT-F01** — the plan mode ships next quarter

Every place it covers carries its code: ` + "`frozen: LIMIT-F01`" + ` in a header, ` + "`@frozen: LIMIT-F01`" + `
on a rule's or a heading's line. A frozen doctrine rule, section or document freezes the spec
rules that realize it. Write them with ` + "`anchors freeze --reason \"…\" --unit/--rule/--file`" + `, list them
with ` + "`anchors freeze show`" + `, and thaw with ` + "`anchors thaw LIMIT-F01`" + `; the gate
` + "`freeze-consistent`" + ` asks that every mark names a recorded freeze and every freeze marks
something. A freeze entry is not a rule to realize.

## The plan seeds doctrine too

A plan does not promise only the specs of the units; it promises the PRODUCT RULES they
will realize. Cite the path in backticks, like a spec:

    seeds ` + "`product/limit.doctrine.md`" + `

`
