<!-- @anchors
  code: CDGNC
  updated_at: 2026-12-25
  layer: infra
-->
# CodeGenerator — the short, stable identity code suggested for a unit's name

> **Code**: `CDGNC`

## Overview

Every specifiable unit carries a short, unique and stable code that prefixes its rules and crosses
spec, feature and test. This unit suggests that code from the unit's name: it compresses the name into
the project's code length, and resolves a collision against the codes already taken. The suggestion is
not aesthetics: what matters is uniqueness in the project's namespace, and a person may still pick a
more readable code by hand.

The compression follows the shape of the name. Generic suffixes such as "Screen" carry no identity and
are dropped first. A name of many words keeps the initials; a name of a few words takes letters from
each word; a single word takes its consonants, then its vowels. Short results are padded with X. A
project that groups codes by module may ask for a module prefix, which the code then starts with.

The generated length follows the project: it is the smallest length the project declares, so during a
migration from one length to another the new codes stay readable by every tool of the project. The same
padding rule completes an existing code of the wrong length, which preserves the choice of whoever named
it instead of generating a different code.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the unit name | a name made of ASCII letters, digits and the separators `-`, `_` and space | — | this unit: any name yields a code, an empty one yields only padding |
| the codes taken | the codes already in use in the project's map | — | the caller (`anchors new`, `anchors code`) |
| the declared code lengths | the project's `code_lengths`, each between 2 and 8 | lengths out of range | the configuration loader, which refuses them before they arrive |

## Effects

| Effect | Description |
| --- | --- |
| `CDGNC-B01` | A generic suffix (Screen, Component, Modal, Sheet, Layout, Overlay, View, Page) is removed before compressing; a name that is only the suffix is kept whole. (`StripGeneric`) |
| `CDGNC-B02` | The name is split into words at `-`, `_` and spaces, where a lowercase letter or a digit meets an uppercase letter, and between an acronym and the capitalised word after it. |
| `CDGNC-B03` | A name with at least as many words as the code length takes the initials of its first words. (`Generate`) |
| `CDGNC-B04` | A name of two words up to one fewer than the code length gives each word the same share of letters (its initial, then its consonants), and any slot left is filled from the joined words, consonants first. |
| `CDGNC-B05` | A single word gives its consonants in order, then its vowels and digits, so a word that starts with a vowel does not start its code with it. |
| `CDGNC-B06` | The code is upper case, padded with X up to the code length; padding an existing code applies the same rule and cuts it to the code length. (`Pad`) |
| `CDGNC-B07` | With a module prefix, the code starts with the prefix in upper case (cut to the code length) and the rest comes from the name's initial and consonants. (`GenerateWithPrefix`) |
| `CDGNC-B08` | A code not taken is returned as generated; a taken one is varied deterministically, trying every other letter in the last position, then in the one before, never changing the positions of the module prefix. (`GenerateUnique`, `GenerateUniqueWithPrefix`) |
| `CDGNC-B09` | The module prefix of a module name is its initial and its first consonant, padded with X to two characters. (`ModulePrefix`) |
| `CDGNC-B10` | The generated length is the smallest declared code length of at least 2; loading the project's configuration applies it, and an empty list leaves the length unchanged. (`SetSlots`) |
| `CDGNC-B11` | A name's letters are taken without their accents (`à` → `a`, `ç` → `c`), and any other character outside A–Z and 0–9 ends a word: the code is always letters and digits, whatever language the name is written in. (`asciiName`) |
| `CDGNC-B12` | A code is generated at a given length, apart from the length the generator emits, without changing it: the same compression at that number of slots. (`GenerateAt`) |
| `CDGNC-B13` | A code is derivable from names when it is the code generated for one of them at the code's own length — a length the project declares —, with the module prefix when there is one, or that code with one letter after the prefix changed, as a collision is resolved; otherwise the codes generated for the names at that length are returned as what was expected, and a code of a length the project does not declare is derivable from nothing. (`Derivable`) |
| `CDGNC-B14` | A name's ordinal prefix — digits and a separator, `02-identidade`, `001_init` — is dropped before compressing: it says where the unit stands, not what it is; a name that is only the number, or whose number joins a word (`2fa`), is kept whole; a code generated with the ordinal's digits, before they were dropped, is still derivable. (`StripOrdinal`) |
| `CDGNC-B15` | In a name of two or more words — a dot ends one too, as `V10.script` —, a word of letters and a number (`V10`, `S01`) enters the code whole, its initial and every digit, the slots left shared by the other words: `V10 feature` gives `V10FT`, never `V1FTV`, a code read as the `V1`'s; a code the generator gave before, with the number cut or the dotted name compressed as one word, is still derivable. (`numberedPick`) |
| `CDGNC-B16` | A code holds only A–Z and 0–9: every other character of a name — the brackets, parentheses and at sign of a route folder (`[slug]`, `[...all]`, `(group)`, `@slot`) — ends a word, and a word's initial is its first letter or digit; `page.tsx` under `selo/[slug]` is filled with the folder's letters as `PGAES`, never `PGAE[`. (`wordsOnly`, `codeChars`) |
| `CDGNC-B17` | A unit's stems are read in order from its name, its first letter first, a vowel inside a word only when too few other letters are left; they come with more word initials first, then with more letters of the later words, then with the earlier letters — useAdminCommand gives UAC, then UCM; useFeed UFD. A type gives its letters from its last word first (`admin-hook` HK, `feature` FT), then the earlier words, each type in turn. (`StemCandidates`, `TypeLetterCandidates`, `InStemForm`, `StemOf`, `TypeLetters`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `CDGNC-I01` | The same name and the same taken codes always give the same code, and a resolved collision is never a taken code. | generates twice for the same inputs and compares, and checks the resolved code is not in the taken set |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `CDGNC-X01` | Does not guarantee a free code when every variation is taken: it then returns the generated code, taken as it is. | The search is bounded to single-position variations; a namespace that full is a project decision (a longer code length), not something the generator can invent. |

## Errors

none — every name yields a code (an empty name yields only padding), and a saturated namespace is the boundary X01, not a failure.

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
