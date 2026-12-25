<!-- @anchors
  code: EDSTD
  updated_at: 2026-12-25
  layer: mapa
-->
# EdgeStamping — recording on each relation that it was confronted, with what result, and since when

> **Code**: `EDSTD`

## Overview

Gates run per node; validation is recorded per relation. This unit is the glue between the two: given
the verdicts of the nodes a `check` confronted, it stamps the relations whose BOTH ends were confronted —
only then has the relation really been re-validated. The stamp records both ends' revisions and the
verdict, and that is what lets the relation go stale by itself the next time either end moves.

The stamp records CHANGE, not verification. Its date answers "since when is this relation as it is", so
re-confronting and finding the same revisions and the same verdict keeps the date; a new revision or a
new verdict moves it. A stamp with no date takes today's, or the gap would be preserved forever.

A waiver is a person's decision, and the mechanical check does not confirm it: both ends passing their
gates says nothing about why a rule was waived. The check leaves a waived stamp as it was; when an end
moves, the relation goes stale and a person decides again.

A judgment gate is answered by a person or an AI about ONE target, which no two-ended round can cover. So
a single relation, or every relation touching a node, can be stamped directly, and when the gate is named
its verdict is also recorded as a judgment of its own — a field the check never rewrites, because the
check rewrites the stamp on every round and would otherwise erase what was already answered. A judgment
holds while both ends keep the revisions it was given at; when either moves, it is a question again.

Judging keeps a waiver too, with one difference from the check, and it is chosen: a waiver answers ONE
gate's question. Another gate's verdict answers a different question, so it is recorded as that gate's
judgment and the waived stamp stays; the gate that waived, judging again, is a person answering the same
question again and replaces its own waiver; and a new waiver always lands. Keeping every waiver against
every judgment would leave a waiver its own gate could never undo; replacing it on any judgment would let
an unrelated gate erase a person's decision, which is what the check already refuses to do.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the node verdicts of a round | any list of confronted nodes, each passed or failed | — | the caller: only nodes it confronted are listed |
| the date | the text the caller gives as today | — | the caller: the package never reads the clock |
| a relation or a node to judge | any pair of ids or any node id | a pair with no relation, a node with no relation | this unit: a missing relation answers false, a node with none stamps zero |
| the gate name | a judgment gate's name, or nothing | — | this unit: with no name, no judgment is recorded |

## Effects

| Effect | Description |
| --- | --- |
| `EDSTD-B01` | A round stamps only the relations whose two ends were both confronted in it, and reports how many it stamped. |
| `EDSTD-B02` | The round's verdict on a relation is issue when either end failed, and ok when both passed. |
| `EDSTD-B03` | A round never rewrites a waived stamp: its verdict, date and revisions stay as they were. |
| `EDSTD-B04` | A stamp records both ends' current revisions, so the relation is fresh right after it and stale again when either end moves. |
| `EDSTD-B05` | The stamp's date stays where it was when the revisions and the verdict are unchanged, and moves to the given date when either changes. |
| `EDSTD-B06` | A stamp with no date takes the given date even when nothing else changed. |
| `EDSTD-B07` | One relation can be stamped by its two ends; stamping a relation that does not exist answers false and stamps nothing. |
| `EDSTD-B08` | Stamping one relation with a gate named records the gate on the stamp and a judgment of that gate on the relation. |
| `EDSTD-B09` | Stamping a node stamps every relation that touches it, coming in or going out (a waiver aside, B14), reports how many, and with a gate named records that gate's judgment on each. |
| `EDSTD-B10` | A node counts as judged by a gate only while some relation touching it holds that gate's judgment at both ends' current revisions; another gate's judgment never answers for it. |
| `EDSTD-B11` | A judgment survives the next round of the check, which rewrites the stamp. |
| `EDSTD-B12` | A relation holds one judgment per gate: judging again replaces it, and keeps its date when the verdict and revisions are the same. |
| `EDSTD-B13` | The stale relations are listed: the never stamped and those with an end moved since the stamp. |
| `EDSTD-B15` | A snapshot of the stamps, taken before a round stamps its copy of the map, lets the round carry to the map as it is on disk only the stamps it changed; a stamp another process changed since the snapshot is kept as theirs and counted, and an edge the map on disk does not have is left out (`EdgeStamps`, `ApplyStampChanges`). |
| `EDSTD-B16` | Moving a file from one revision to another carries along everything measured at the first — its signal, proofs, coverage and mutation, the closures of the tests that reach it, and its edges' stamps and judgments —, and leaves what was measured at any other revision, and every other file, as they were. (`RebaseRev`) |
| `EDSTD-B17` | Keeping a file's evidence moves, from every earlier revision it holds to the current one, the scenario proofs and execution, the closures other tests recorded, and its edges' stamps and judgments; the node's revision becomes the current one. Coverage and mutation, which name lines, move only when lines are kept, and the node's shared revision stays while it stamps them. The declaration — the revisions carried, the current one, the reason, the day, and whether lines went along — is recorded on the node itself — never as a signal, which would say something was measured —, the latest five kept; a file with nothing at an earlier revision carries nothing and records nothing; an unknown file is left alone. (`KeepEvidence`) |
| `EDSTD-B18` | A mechanical repair (`check --fix`) carries only the evidence that held at the file's revision before it: a signal already stale then — a mutation run on an older content — stays stale, where a declared change carries every earlier revision. (`KeepFixedEvidence`) |
| `EDSTD-B19` | A rebuild carries the evidence of a file whose revision moved and whose evidence revision held — what held at its previous revision, as a repair does: its proofs, the closures of the tests that reach it, its edges' stamps —; coverage and mutation go along only when its line revision held too — the coverage is moved line by line when only comments changed (`EDSTD-B26`) —, and nothing is recorded on the node, for nobody declared anything. A file whose evidence changed is carried nothing; a map written before evidence revisions reads a file's old revision as its evidence. (`CarryUnchangedEvidence`) |
| `EDSTD-B20` | A spec whose rule definitions alone changed — its rest held — is carried too, with the proven scenarios of the rules that changed, each variant `#NN`, marked stale; their proof stays recorded, and the others stand. A spec whose rest changed is carried nothing. (`CarryUnchangedEvidence`, `StaleCodes`) |
| `EDSTD-B21` | A stale scenario is fresh again when a run proves it, and leaves the stale ones when no suite proves it any more; the author keeping the evidence clears them all. The fresh proofs are the proven ones without the stale. (`FreshProven`, `ClearStale`) |
| `EDSTD-B22` | Advancing a node to its file's content moves its revisions and carries the evidence they show unchanged, saying whether the revision moved and whether the evidence went along; an unknown file is left alone. (`AdvanceTo`) |
| `EDSTD-B23` | Each file the new build moved has the evidence of its content at the map's revision read again by today's rule — the content read from the commit's copy, or the index's, taken only when its hash is that revision: a map written before evidence revisions, or by an older rule, compares an edit with what today's rule makes of the old content. (`FillOldEvidence`) |
| `EDSTD-B24` | A judgment given on a node with no edge is kept on the node, at its revision, and survives a rebuild; every judgment records the revision of the configuration the map was built with, and a gate whose judgment is about the configuration (`stale_on_config`) holds it only while that revision is the map's. (`JudgedBy`, `StampNodeByGate`) |
| `EDSTD-B25` | A file git moved since HEAD is the same node at its new path: before a rebuild carries the previous map, the node, the edges at it, and the closures and doubles of the tests that name it move to the new path, so its evidence is carried as any file's — the same revision keeps it, the same evidence carries it, another drops it. A move is taken only from a path the new map no longer has to one the previous map does not have (the user, 2026-11-02). (`FollowMoves`) |
| `EDSTD-B26` | When a file's evidence revision held and its line revision did not — only comments changed —, its coverage measured at the previous revision is moved to the new one line by line: the i-th line the old evidence read is the i-th of the new, for the lines each suite instrumented and covered and the branches no suite took; it stays fresh. Nothing is moved when a comment that steers the coverage tool changed (`coverage_directives`), or when the map does not know the old layout (written before it was recorded); the mutation is never moved. (`lineMapping`, `remapCoverage`) |
| `EDSTD-B27` | `CarryRecode` renames, in the map before a recode, every scenario code its signals hold under a renamed unit — proofs per suite and in union, stale scenarios, parked proofs, failures' rules — to the new unit's, and carries each rewritten file's evidence to its new revision as a mechanical repair does: only what held at its revision before. (`CarryRecode`) |
| `EDSTD-B28` | A judgment records the ruler revision its gate was given (`SetRuler`), on the edge and on a node with no edge, and holds only while a later check asks with the same ruler; a judgment recorded before rulers were — or a reader that asks none — holds as before, and `RulerMoved` says a judgment fell only because the ruler changed. (`SetRuler`, `JudgedAgainst`, `RulerMoved`) |
| `EDSTD-B14` | Judging a node or a single relation keeps a waived stamp recorded by another gate, or when no gate is named, and still records the judging gate's judgment; the gate that recorded the waiver replaces it, and a new waiver always replaces the stamp. |
| `EDSTD-B29` | A `mentions` edge is stamped and judged at its places and what each cites (`MentionRevs`), not at its ends' revisions: a place at its paragraph's revision — a header's at the citing file's —, a rule at its revision in the spec, a unit at the cited file's. An edit to another rule or paragraph leaves a judgment holding; an edit to a cited rule or a citing paragraph moves it. (`EndRevs`, `MentionRevs`) |
| `EDSTD-B30` | A judgment that answers for each edge of a type going out of a node (`EdgesJudged`) is `issue` when one holds as an issue, `ok` when every one holds and passed, and names the edges whose judgment does not hold; it says the node has none of them when no such edge goes out. (`EdgesJudged`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `EDSTD-I01` | Two rounds over the same graph, with the same verdicts on the same date, produce the same stamps. | stamps two identical graphs on the same date and compares |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `EDSTD-X01` | The package never decides the date: every stamp carries the date the caller passed. | The map is versioned; a clock read here would make the file change on its own. |

## Errors

none — a relation or node that does not exist is normal input answered by B07 (false) and B09 (zero stamped); stamping works on the graph in memory and cannot fail.

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
