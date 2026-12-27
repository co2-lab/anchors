// @anchors
//   code: GJCGD
//   ref: GVGDG

package governance

// journeyGuide is the ruler for a journey: the combinations of the actors' states and the
// ways in, each decided by a rule of some unit, written in the product doctrine.
const journeyGuide = `# Journey guide (the combinations no single unit decides)

## The problem

A unit whose spec, feature, test and mutation are all green covers its own possibilities.
What is left breaks where several meet: the outcome depends on the state of each actor — an
account that does not exist yet, one that does, a subscription of their own, a seat from a
company — and on where they come in, and each unit was right on its own while nobody decided
the combination. A rule's ` + "`@variants`" + ` names the values of ONE discriminant inside one unit; a
journey names SEVERAL dimensions, across units.

## Where it lives

In the product doctrine (` + "`product/<name>.doctrine.md`" + `, ` + "`anchors guide product`" + `): it is already
where a rule that crosses units lives. A journey is a section of it:

    ## Journey: invite acceptance

    Entries: email-link, signup, login
    Dimensions:
    - account: none, provisional, confirmed
    - subscription: none, store-individual, store-family
    - seat: individual, family @critical
    - environment: production, review

    | Code | When | Decided by |
    | --- | --- | --- |
    | ` + "`INVTJ-J01`" + ` | account=confirmed, subscription=store-family, seat=family | ` + "`SEATS-B04`, `PRFLS-B02`" + ` |
    | ` + "`INVTJ-J02`" + ` | entry=login, account=none | impossible: login asks an account |
    | ` + "`INVTJ-J03`" + ` | environment=review | impossible: an invite of production does not exist in review |

- ` + "`Entries:`" + ` are the ways in; they are one more dimension, ` + "`entry`" + `.
- ` + "`Dimensions:`" + ` one per line, ` + "`name: value, value`" + `. Mark ` + "`@critical`" + ` the dimensions whose
  every combination among themselves must be decided; the rest are decided in pairs.
- Each row is a combination: its code is the doctrine's code with the letter ` + "`J`" + ` and a
  number; ` + "`When`" + ` fixes some dimensions — one it leaves out holds any value; ` + "`Decided by`" + `
  names the rules, of any unit, that decide what happens there, or says ` + "`impossible: <why>`" + `.
- An impossible row decides only the values it fixes: the dimensions it leaves free still
  meet elsewhere, in combinations that can happen, and are decided there.
- The environment where a datum is born and the one where it is read — production and the
  stores' review backend — is a dimension like any other.

## What the gates ask

- ` + "`journey-decided`" + `: every pair of values of two dimensions falls in a decided row — the
  pairwise coverage that finds most interaction defects at a fraction of the whole product
  —, every combination of the critical dimensions too, every row is decided, every rule it
  names exists, and every value it fixes is declared.
- ` + "`journey-proven`" + `: every row decided by rules has a scenario tagged with its code
  (` + "`@INVTJ-J01`" + `) in the feature of the unit that realizes it; the test follows as for any
  scenario, at the level its regime asks (an e2e flow where there is a screen) — and a run
  of it that passed, ingested into the map: the test named after the row's code
  (` + "`INVTJ-J01: …`" + `), its report ingested (` + "`anchors test`" + `, or ` + "`anchors ingest --junit`" + ` for an
  e2e suite), proves the row on the doctrine. Written and never run is pending; once a run
  was ingested, a row no run proves fails.

## How to write one

1. Name the dimensions from what changes the outcome, not from what the data has: if two
   values lead to the same behaviour everywhere, they are one value.
2. ` + "`anchors journey plan <doctrine>`" + ` proposes the rows that cover what is open — few, each
   fixing every dimension. Copy them, and decide each: the rule that decides it, a new rule
   where none does (in the spec of the unit that should decide — the cascade asks its
   scenario and test), or ` + "`impossible: <why>`" + `.
3. A combination no rule decides is the finding: write the rule before the row.
4. A production incident is a combination nobody decided: it becomes a row, decided, with
   its scenario.
`
