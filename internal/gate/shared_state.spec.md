<!-- @anchors
  code: SHSTS
  updated_at: 2026-12-05
  layer: spec
-->
# SharedState — what two units write answers to a rule above both, and a copy says what happens when the item is gone

> **Code**: `SHSTS`

## Overview

Two interactions between units carry no import, and so no rule of either unit sees them
(`SPEC_TYPES.md` §6).

**Data written together.** When units of different modules write the same data — their
headers say `writes: OrgSeat` —, each is right on its own and nothing says how their writes
meet. The rule reconciling them lives above both, in the product doctrine, and names the
data on its line (`@data: OrgSeat`); each writing unit realizes it (`@realizes`).
`shared-write-decided` names, on each writing file, a data other units write too with no
such rule, or a rule its unit does not realize.

**A copy of what another unit changes.** A file that keeps a copy of a data — its header
says `caches: Invoice` — shows or acts on what may already be gone: another unit removed it
between the read and the action. The rule acting on it names the data and its variants,
`@variants: present, gone`, and `variants-proven` asks a scenario of each.
`cache-gone-decided` names, on the unit's spec, each cached data no rule decides that way.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the writers | the headers' `writes:` of the map's code files, by unit | a file of no unit | this unit: it leaves without a verdict |
| the rules | the product doctrines' rule lines carrying `@data:` | — | this unit, read once per run |
| the copies | the `caches:` of the code files the spec specifies | — | the scan (`RPSCR-B64`) |

## Effects

| Effect | Description |
| --- | --- |
| `SHSTS-B01` | A data a code file writes that another unit writes too, with no product rule naming it with `@data:`, fails, naming the data and the other units. (`checkSharedWriteDecided`) |
| `SHSTS-B02` | A data written together whose rules the file's unit does not realize — no line of its spec carries `@realizes` and the rule — fails, naming the data, the other units and the rules. (`realizesRule`) |
| `SHSTS-B03` | A data only the file's unit writes, or one ruled and realized, passes; a file writing nothing, one of no unit, and a node that is not code leave without a verdict; with no map the gate is pending. |
| `SHSTS-B04` | A data the spec's code keeps a copy of with no rule naming it and `@variants:` including `gone` fails, naming the data. (`checkCacheGoneDecided`) |
| `SHSTS-B05` | A copy decided by such a rule passes; a spec whose code caches nothing, and a node that is not a spec, leave without a verdict; with no map the gate is pending. |
| `SHSTS-B06` | The catalog holds both gates, informative: `shared-write-decided` for code, `cache-gone-decided` for specs. |

## Errors

none — a file that cannot be read writes and caches nothing.
