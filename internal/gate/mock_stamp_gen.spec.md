<!-- @anchors
  code: MSGMA
  updated_at: 2026-12-22
  layer: gate
-->
# MockStampGenerator — writes the missing `@contract` stamps, and never rewrites one

> **Code**: `MSGMA`

## Overview

A project adopting `mock-stamped` has every double of a governed module unstamped at once.
Measured in the project that asked for this: 1278 `jest.mock`/`vi.mock` calls, none stamped.
Stamping by hand is not viable, and a hand-written stamp is also the one most likely to point at
the wrong snippet.

The generator writes, above each double that has none, the stamp the gate recomputes. It is built
from the gate's own functions, so a stamp it writes is exactly the stamp the gate checks. Measured
on that project, on a copy: 1214 stamps in 278 files, and afterwards `mock-stamped` 278 ✓, 0 ✗.

**It only ADDS.** An existing stamp is never rewritten, even when it diverges. A divergence is the
gate saying the double may have drifted; a tool that refreshed it would let whoever edits the test
regenerate the stamp to match their own mock, and the stamp would certify itself.

Exposed as `anchors stamp [tests...]`, with `--dry-run`.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the test content | any text | — | this unit |
| the double pattern | `derived.mock_detect`, with one capture group | an undeclared pattern | this unit: refuses to run, since no double can be found |
| the export pattern | `derived.export_detect` or the dialect's | none declared | this unit: every stamp then covers the whole module |
| the map | a built graph | — | the command: it loads the map before calling |

## Effects

| Effect | Description |
| --- | --- |
| `MSGMA-B01` | `GenerateStamps` writes a stamp that passes the gate, and a later change to the stamped snippet fails it. |
| `MSGMA-B02` | A specifier matching several files resolves to the one sharing the longest directory prefix with the test; a tie is skipped and reported, never guessed. |
| `MSGMA-B03` | Each export of the module (by the project's export pattern) that the double's call names — inside its parentheses, the test's strings and comments blanked as its syntax says; no object literal of a language is read — gets its own stamp, anchored on that export and covering its block — a change to another member does not make it diverge. |
| `MSGMA-B04` | With no export named by the call (an automock, for instance), one stamp covers the whole module — which is what an automock replaces. |
| `MSGMA-B05` | A double of a module outside the map (a third-party library) is not stamped. |
| `MSGMA-B06` | A whole-module stamp starts after the module's `@anchors` header, so an edit that only rewrites the header (`updated_at:`, which `check --fix` bumps on every edit) does not make it diverge. |
| `MSGMA-B07` | A key added later to an already-stamped double gets its own stamp when no existing stamp of that module covers its export (same anchor, or a range containing it); the existing stamps are left untouched, and a second run adds nothing. |
| `MSGMA-B08` | A package that shares a project file's basename is not stamped: a bare name of one segment is the project's only as a file at the root, never as a file of that name in some folder. |
| `MSGMA-B09` | A double over a member of an imported binding (`derived.mock_member_detect`) is a double of the module the binding comes from: the gate asks its stamp, and `GenerateStamps` writes one for the member it names. |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `MSGMA-I01` | An existing stamp is never rewritten, even when it diverges. | runs the generator over a test with a divergent stamp and verifies the content is untouched |
| `MSGMA-I02` | A line that occurs more than once in the module never anchors a stamp — the gate refuses an ambiguous anchor. | stamps a module whose first line is repeated and verifies the gate passes |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `MSGMA-X01` | Does not refresh a divergent stamp. | Refreshing would let the stamp certify itself; a divergence calls for a person looking at the double. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MSGMA-E01` | The project's `derived.mock_detect` does not compile as a regular expression, or has no capture group. | `GenerateStamps` returns the error and the content unchanged; no stamp is written. | The pattern is the only way to find a double: a broken one would find none, and an empty result would read as "nothing to stamp" in a test full of doubles. The error sends the author to fix the configuration. |
| `MSGMA-E02` | The project does not declare `derived.mock_detect`. | `GenerateStamps` returns an error naming `derived.mock_detect`, and the content unchanged. | Without the pattern no double can be found; returning no stamps and no error would claim the test has no double to stamp. |
| `MSGMA-E03` | The file the map resolves a double to is no longer on disk. | That double is listed as skipped, with a reason naming the file that could not be read; the other doubles of the test are still stamped. | A stamp is a hash of the real module's snippet, and a file that is not there has no snippet to hash. Reporting it as skipped tells the author which double is still unstamped, and one stale map node must not block the stamps the rest of the test can get. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
