---
title: "Architecture Module"
description: "How Anchors confronts a project's architecture decisions — ADRs, decision logs, requirements — with the code, the reports and one another."
---

A **module** is a package of gates for one area of conformance. The **architecture** module
confronts the decisions a project's code depends on with the code that carries them out, with
the reports that measure them, and with one another. Anchors decides nothing: it computes,
compares and reports, and the architect chooses.

```sh
anchors module list                 # the modules Anchors has
anchors module show architecture    # its gates, its method guide, the block that adopts it
```

## Records are layers

ADRs, decision logs, requirements, principles and premises are **records**: items with a code in
the project's own scheme (`ADR-0003`, `D-17`, `RNF-02`). They live in layers of their kind, and
each layer declares the pattern of its codes. Anchors proposes no folders and no file names.

```yaml
layers:
  adrs:         { kind: adr,         pattern: "docs/adr/*.md",  code_pattern: 'ADR-\d{4}' }
  decisions:    { kind: decision,    pattern: "docs/log.md",    code_pattern: 'D-\d+', statuses: { aceita: accepted } }
  requirements: { kind: requirement, pattern: "docs/req.md",    code_pattern: 'R[N]?F-\d+',
                  measured: 'RNF-\d+', accepted: 'RF-\d+' }
```

A record is a document, such as an ADR whose title holds its code, or a row of a table whose first
cell is the code. The code cites the decision it carries out by writing its code on the snippet
that decides (`// D-14: batch of 100`).

## The decision matrix (radar)

A decision compared on criteria keeps its data in the ADR, in a `radar` block:

````markdown
```radar
scale: { min: 1, max: 5 }
decisive: Business alignment
svg: radar/ADR-0003.svg
criteria:
  - { name: Business alignment, weight: 4 }
  - { name: Operability, weight: 3 }
  - { name: Economy, weight: 2 }
options:
  - name: Pub/Sub
    scores: { Business alignment: 5, Operability: 4, Economy: 4 }
    evidence: { Business alignment: "…", Operability: "…", Economy: "…" }
  - name: Kafka
    scores: { Business alignment: 3, Operability: 2, Economy: 2 }
    evidence: { … }
chosen: Pub/Sub
```

<!-- radar:start -->
<!-- radar:end -->
````

`anchors radar` writes the table between the markers and the chart at `svg:`, in the project's
`lang`. `anchors radar --recalc` writes nothing. It reports each decision whose computed winner
is no longer its choice, and the files that cite it.

| Gate | What it confronts |
| --- | --- |
| `matrix-floor` | At least 3 criteria and 2 options, every weight, every score inside the scale with its evidence, a choice that is not vetoed, and a choice other than the winner explained |
| `radar-rendered` | The table and the chart are the ones the data computes |
| `matrix-fragile` | The winner holds with equal weights and without the decisive criterion (informative) |
| `matrix-history` | An accepted decision reweighed or rescored carries a new `revisions:` row |
| `matrix-honours-guide` | Judgment: the weights, criteria and evidence follow the method guide |
| `matrix-guide-shape` | The method guide keeps its scale, criteria, weights and vetoes |

The method guide is the project's (`modules.architecture.method`). When the project declares none,
the judgment reads the [default guide Anchors ships](https://github.com/co2-lab/anchors/blob/main/modules/architecture/RADAR_GUIDE.md).

## Measures, triggers and values

A record says how it is measured and when it is revisited, and the code marks where a value a
decision fixed lives. Each one is an annotation that carries the record's code:

```markdown
| RNF-02 | 50 req/s | <!-- @measure: RNF-02 report=load/k6.json field=metrics.http_reqs.values.rate >= 50 --> |
| D-18 | Wait 1 to 60 s | <!-- @trigger: D-18 report=load/lag.json field=lag_seconds > 60 --> |
| RNF-07 | Env under 4 KB | <!-- @measure: RNF-07 report=build/budget.json field=env.largest <= 4096 warn_at=80% fail_at=90% --> |
| ADR-0003 | … | <!-- @trigger: ADR-0003 judged --> |
```

A limit (`<=`, `<`) takes its headroom in percent of the target: past `warn_at=` it informs, past `fail_at=` it fails, the limit not yet reached — a budget measured on the artifact as deployed sees the sum of many small changes before it breaks. `anchors guide measure` explains.

```go
// @param: D-14=100
const batchSize = 100
```

| Gate | What it confronts |
| --- | --- |
| `requirement-evidenced` | Each measured record's report is present, newer than the last change of the files citing it, and on target |
| `requirement-accepted` | Each accepted record is cited by a feature scenario |
| `trigger-fired` | A measurable trigger that holds sends its record to be revisited |
| `trigger-judged` | Judgment: a judged trigger's condition holds |
| `decision-parameter` | A marked value is the record's and the one the marked line holds |

The module also holds the record gates (`record-code-unique`, `record-shape`,
`record-cited-exists`, `record-cited-superseded`, `record-history-kept`, `decision-realised`) and
the C4 gates of the architecture specs (`architecture-tree`, `layer-in-container`,
`relationship-honored`, `component-specified`, `api-on-relationship`, `data-ownership`,
`containers-agree`).

## Adopting it

`anchors module show architecture` prints the block that adopts the module with its severity
lowered, so its gates inform where they would bar:

```yaml
modules:
  architecture:
    severity: { fail: inform, pending: inform }
```

Declare the record layers and paste the gates the project does not declare yet. A gate named
alone takes the rest from the catalog. Once the module's gates are green, remove the severity
and they bar.
