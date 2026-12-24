<!-- @anchors
  code: CDCNC
  updated_at: 2026-12-24
  layer: spec
-->
# CodeConforms — every code is one Anchors' rules give

> **Code**: `CDCNC`

## Overview

A code is how a file, a rule and a scenario are found, and Anchors gives codes by rules: a
file's own code is what the generator gives for the file's name (`CDGNC`), and a rule's or a
scenario's code follows one grammar — `CODE-B01`, `CODE-B01#02`, a revision `CODE-R0001`.
`header-valid` asks only that a code has the shape of one and that no other file holds it. A
code written by hand passes both and still is not the generator's, and a sub-code that leaves
the grammar is worse than odd: no gate reads `WDGTX-B1` as a rule, so no scenario is asked of
it and no test proves it — measured in this project, nine rules numbered past 99 were read by
no gate at all, and a rule's number is two digits up to 99 and three from 100 (`CNFGO-B95`).

The gate is **implicit** and **blocking**: it runs in every project without being declared, and
a failure stops the commit, since what it confronts is Anchors' own grammar, the same everywhere
(`CNFGO-B93`) — a code off the rules is read by no gate, and nothing else would stop it. A
project declares it to make it inform (`blocking: false`) or to narrow it, and switches it off
with `enabled: false`; `anchors code fix` rewrites what it charges.

**A change is charged for the codes it wrote.** An incremental check judges a change's impact
radius, and a file the change did not edit keeps the codes it had: the gate judges only the files
that changed, and `check --all` judges every file — the sweep that finds the codes already there.
Within a changed file, what it held at the base is inherited: its own code is judged when the
change writes it, a sub-code when the change adds it. A file `anchors docs build` generates is not judged — its codes are its specs', judged at the
source —, and a link's destination is a URL: its fragment is a heading's slug, not a code.

**A code chosen by hand is allowed, and says so.** The generator's spec says a person may pick
a more readable code; `@code-chosen: <why>` in the header records that decision, and the gate
then leaves the code alone. With no reason the waiver waives nothing.

**A code is stable when the file is renamed.** The names the code may come from are the file's
name now and every name git says it had before: a renamed file keeps the code it was born with.

The same reading gives the fixes `anchors code fix` writes (`CDFXC`): each own code the code
the generator gives the file now, each malformed sub-code the code it stands for — unless that
cannot be told, or would merge two rules.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted file | any node of the map, text | a binary file | this unit: it leaves without a verdict |
| the header | the `@anchors` block at the top, read in the project's comments | a file with no header, or no comments declared | `header-valid`, which charges the absence; this gate then confronts only the sub-codes |
| the own code | a `code:` of a declared length | a code of no declared shape | `header-valid` (`INCHN-B45`): it is not charged twice |
| the names | the file's name and type, its unit's name, its folder when the project says its name is a role, a markdown file's title, at every path git says it had | — | this unit, with the project's `code_lengths`, `code_prefix` and `generic_basenames` |
| the units | the codes the map's specs own, and the file's own unit | — | the map |

## Effects

| Effect | Description |
| --- | --- |
| `CDCNC-B01` | A file's own code that is the code the generator gives for one of its names — its name and type, its unit's name, its folder when its name is a role in it, a markdown file's title —, at a length the project declares and with its layer's module prefix, or that code with one letter after the prefix changed, as a collision is resolved, passes; any other fails, naming the code and the codes the generator gives, and the two ways out. (`ownCodeOff`, `code.Derivable`) |
| `CDCNC-B02` | The names are read at every path git says the file had — renamed in a commit or since HEAD —, so a renamed file keeps the code it was born with. (`gitmeta.PastPaths`) |
| `CDCNC-B03` | `@code-chosen: <why>` in the header waives the own code; written with no reason it waives nothing, and the failure says the reason is missing. |
| `CDCNC-B04` | An own code of no declared shape is not confronted by this gate — the shape is `header-valid`'s —, and a file with no header has no own code to confront; its sub-codes still are. |
| `CDCNC-B05` | A token shaped like a rule's code whose prefix, in any case, is a unit of the map and that leaves the grammar — the prefix or the letters not upper case, more than two letters, a number not of two digits up to 99 or three from 100, a suffix not of two — fails, naming the token, its line and what of it leaves; a revision's four digits are its grammar, and a prefix that is no unit is not read. (`malformedSubCodes`) |
| `CDCNC-B06` | A spec defining a rule — at the start of a line, an item, a heading or a table's first cell — under another unit's code fails, naming the rule, its line and its own unit. (`foreignDefinitions`) |
| `CDCNC-B07` | A binary file leaves without a verdict. |
| `CDCNC-B08` | The catalog holds the gate for every governed kind, blocking, and `init` does not seed it: it runs undeclared. (`ImplicitCatalog`) |
| `CDCNC-B09` | `PlanCodeFixes` gives each own code the gate fails the code the generator gives the file now — an owner's, a file whose header refs no unit, from the unit's name, another's from its name and type —, unique against every code of the map and every code the plan gave; it marks an owner's fix as the unit's. (`PlanCodeFixes`) |
| `CDCNC-B10` | `PlanCodeFixes` gives each malformed sub-code the code it stands for — prefix and letters upper case, the number in two digits up to 99 and three from 100, the suffix in two digits. |
| `CDCNC-B11` | `PlanCodeFixes` gives no code, saying what a person decides, to: a number past 999 or three letters; a token whose rule the spec defines while it defines the code it stands for too — renaming would merge two rules —; a rule defined under another unit's code; a unit's code held as the own code of a file that refs it; an own code more than one file holds — which keeps it is a judgment, and the fix names the others —; an own code the generator finds no free code for. |
| `CDCNC-B12` | `RewriteSubCodes` rewrites, in a text, only the tokens it is given, each as its code, and says how many. (`RewriteSubCodes`) |
| `CDCNC-B13` | In a check that names the files changed — `--changed`, `--index`, `--base` —, a file of the impact radius the change did not edit is skipped, saying so: a change is charged for the codes it wrote. `--all` names none and judges every file. (`Config.Alterados`) |
| `CDCNC-B14` | A file carrying the marker `anchors docs build` writes is skipped, saying so: its codes are the specs' it was built from, judged at their source; `PlanCodeFixes` plans no fix in it, since the next build would write it back. (`doct.IsGenerated`) |
| `CDCNC-B15` | A markdown link's destination — `](target)` — and a reference definition's — `[label]: target` — are not read for sub-codes: a fragment is the slug markdown makes of a heading, not a code; the link's text still is. (`withoutLinkTargets`) |
| `CDCNC-B16` | A file whose name the project calls generic (`dialect.generic_basenames`) also passes with any code the generator gives climbing its folders (`CFPCD-B05`), at its path or a past one; `PlanCodeFixes` gives it the first of them free, as `new` and `code` do. (`genericCandidate`, `code.GenericCandidates`) |
| `CDCNC-B17` | In an incremental check, what the file held at the base the change is measured from is inherited: its own code is judged only when the change wrote it — a new file, or a `code:` that differs from the base's —, and a malformed sub-code or a foreign definition only as many times as the change added it. A file renamed in the change is read at its past path; `--all` has no base and judges what every file holds. (`contentAtBase`, `Config.ChangedBase`) |
| `CDCNC-B18` | The codes a failure offers are free: none another node of the map carries as its file code, or as the code of another unit; and a file that is not the spec of a unit that has one is not offered the code of the unit's name, which is the spec's. The acceptance is unchanged: only what is offered. (`freeCandidates`) |
| `CDCNC-B19` | An own code in stem form conforms, for a layer with no module prefix: the unit's stem — its letters read in order from the unit's name (without a test or spec marker on it), the first its first — and one or two letters read in order from a word of the file's type: its layer or kind, or the suffix its name carries after the unit's (`vr.test`). `UCMHK` of `useAdminCommand.ts` in `admin-hook`; `SIDHK`, with a letter the name lacks, does not. (`InStemForm`, `stemName`, `typesOf`) |
| `CDCNC-B20` | The fix gives a file that is not its unit's spec, with no generic name and no module prefix, a code in stem form: its unit's stem — the one a file of the unit already holds in stem form, or the first of the name's stems (the unit's code first, when read from the name) no other unit's code begins with and no other unit took in the plan —, and the first letters of its types not taken; every file of a unit shares one stem, and no two units one. A unit with no free stem keeps the name-and-type code. (`stems`, `codeFor`) |
| `CDCNC-B21` | With `codes.unique_stem` on, a code that conforms but whose stem — the one it is read as from its unit's name, else its letters less the type's two — another unit's codes share diverges, naming those units and the code the fix gives, unless its unit keeps the stem: the first to hold it in stem form, else the first holder. A code the change inherited is not charged. The fix rewrites it with a stem no other unit holds. Off, a shared stem passes and the fix leaves it. (`sharedBy`, `keeperOf`, `freeCode`, `stemOfCode`, `takenCodes`) |

## Errors

none — a file it cannot read as text leaves without a verdict, and a plan over a node it cannot read leaves the node out.
