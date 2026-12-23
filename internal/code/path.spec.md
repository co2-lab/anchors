<!-- @anchors
  code: CFPCD
  updated_at: 2026-12-23
  layer: infra
-->
# CodeFromPath — the most meaningful unique code for a unit, given its file path

> **Code**: `CFPCD`

## Overview

When a code is generated for a file rather than a name, the file name is not always the unit's name.
In `functions/manage-metadata/handler.ts` the unit is "manage-metadata": "handler" is a role inside the
folder, shared by every sibling unit. For such generic file names (handler, index, main, types, route,
routes, schema, config, resource, mod) the parent folder is the identity, and the code is generated from
it. When the parent folder's code is taken — seventeen `handler.feature` files of one project met
in one name —, the folders above tell the files apart: the grandparent's first letter and the parent's
letters filling the rest, then more of the grandparent and less of the parent, then the same with the
folder above, up to the root. Otherwise the code comes from the file name.

The unit's base name drops the artifact suffixes, so the spec, the feature and the test of a unit all
compress the same name as its code file. The result is always unique against the codes already taken,
using the generator's deterministic collision resolution (`CDGNC`): given the same taken codes the answer
is the same, although which of two colliding units gets the clean code depends on which was created
first.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the unit path | a file path relative to the project root | — | the caller (`anchors new`, `anchors init`) |
| the codes taken | the codes already in use in the project's map | — | the caller |

## Effects

| Effect | Description |
| --- | --- |
| `CFPCD-B01` | Whether a file's name is generic is the caller's to say, from the project (`dialect.generic_basenames`): no list of names is built in. |
| `CFPCD-B02` | A unit whose file name the caller says is generic takes its code from its parent folder's name; one with no parent folder keeps its own name. (`GenerateFromPath`) |
| `CFPCD-B03` | The code comes from the unit's name the caller gives — the basename without what the project's layers add to it (`config.UnitName`) —, so every artifact of a unit compresses the same name. (`GenerateFromPath`) |
| `CFPCD-B04` | A file name that is not generic gives the generator's code for that name when it is free. |
| `CFPCD-B05` | When the parent folder's code is taken, a generic file name takes the first free code climbing the folders: for each folder above the parent, nearest first, its first letter and the parent's letters filling the rest, then its first two letters and one fewer of the parent's, while the parent keeps one; a folder's and the parent's letters are those the generator compresses their names to. Every one taken, the parent's code with the collision tiebreak. (`GenericCandidates`) |
| `CFPCD-B06` | With the layer's module prefix, the prefix leads every code of the climb and the folders fill what it leaves. (`GenerateFromPathWithPrefix`) |
| `CFPCD-B07` | A name too short to fill the code (`V0`, `V10`, a generic file's folder `src`) takes the letters of the folders above it, nearest first, before any X: `videos/V0/V0.spec.md` gives `V0VDS`, `videos/src/index.ts` gives `SRCVD`. A folder named as the name itself is skipped, and X pads only what the folders cannot fill. The filled code is derivable, as is one letter apart from it (the collision tiebreak), and it is offered before the padded one; a padded code already written is still accepted. A name that fills the code is not touched. (`FilledFromPath`, `DerivableFromPath`, `rawAt`, `varyUnique`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `CFPCD-I01` | Two units with the same base name get different codes, and the same path with the same taken codes gets the same code. | generates for `models/metadata`, takes it, generates for `repositories/metadata` twice, and compares |

## Errors

none — every path yields a code; collisions are resolved by the generator (`CDGNC-B08`), not failed.

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
