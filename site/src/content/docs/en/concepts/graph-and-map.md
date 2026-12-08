---
title: "The Graph & Dependency Map"
description: "How Anchors builds a directed acyclic graph (DAG) of your entire project to calculate impact and propagation."
---

Modern software systems are not flat lists of files. They are interconnected webs of dependencies: a database query depends on a domain model, an API handler depends on a service, and a user interface depends on an API contract.

Anchors models your entire repository as a **Directed Acyclic Graph (DAG)** of anchors and files.

---

## 1. What is the Anchors Graph?

When you run `anchors analyze` or evaluate gates, Anchors scans your project and builds an in-memory graph where:
- **Nodes** are project artifacts: specs, feature files, test files, source code files, doctrine guides, plans, and feature flags.
- **Edges** are formal relationships between artifacts:
  - `governs`: Spec -> Code (the spec dictates how the code behaves).
  - `covered-by`: Spec -> Feature (the feature file tests the spec).
  - `tested-by`: Feature -> Test (the test code executes the feature scenario).
  - `depends_on`: Code -> Code (import/call dependency between modules).
  - `realizes`: Spec -> Doctrine (the spec realizes a higher-level product doctrine).
  - `flagged-by`: Unit -> Flag (the unit is governed by a feature flag).

```
  [ Product Doctrine ]
           │
           │ (realizes)
           ▼
    [ Order Spec ] ──────(governs)───────► [ Order Code ]
           │                                      │
           │ (covered-by)                         │ (depends_on)
           ▼                                      ▼
   [ Order Feature ] ──(tested-by)──► [ Payment Service ]
           │
           ▼
     [ Order Test ]
```

---

## 2. Why the Graph Matters

Traditional linters only look at one file at a time in isolation. They cannot detect systemic architectural issues.

Because Anchors maintains a project-wide graph, it can execute **relational gates**:
1. **Detecting Circular Dependencies**: The [`circular`](/docs/gates/circular/) gate traces topological cycles across layers.
2. **Boundary Enforcement**: The [`layer-boundary`](/docs/gates/layer-boundary/) gate prevents domain entities from importing infrastructure or UI layers.
3. **Change Propagation**: When an anchor changes, Anchors traverses downstream edges to identify all impacted units that must be re-verified.
4. **Ghost Detection**: The [`revision-orphans`](/docs/gates/revision-orphans/) gate discovers specs that were removed or renamed while leaving orphaned test code behind.

---

## 3. Querying the Graph with the CLI

You can inspect the dependency graph directly using the Anchors CLI:

```bash
# Visualize the topological order of all units
anchors graph --format=tree

# Check impact wave if a specific unit changes
anchors wave src/services/billing/invoice.spec.md

# Inspect inbound and outbound edges for an anchor
anchors inspect BILL-B01
```

---

## 4. Where the Graph Lives

The graph is versioned in two files at the project's root, both written by Anchors and committed by the team:

| File | Holds | Changes when |
| --- | --- | --- |
| `anchors.graph.yaml` | the structure: nodes, layers, edges, stamps and judgments | the code, the specs or the configuration change |
| `anchors.signals.jsonl` | the evidence measured on the nodes: proofs, coverage, mutation, run times, the proofs set aside | a test run is ingested (`anchors test`, `anchors ingest`) |

The evidence changes at every ingestion with no line of code changed, so it lives apart: the map's diff stays about structure, and neither file grows past what a git host accepts. The signals file has one compact JSON line per measured node, so a merge and a diff deal with the nodes that changed. Neither file is compressed: git stores text as deltas, and a compressed file would change whole at every write.

Inside both files a node is named by a **key** — the first twelve hex digits of the sha256 of its path —, and its path is written once, as the node's `id:`. The edges' ends and the files a test's closure read carry the key. `anchors map show <file>` reads them back as paths.

`anchors install-hooks` registers a merge driver for each file: the map's unites the stamps of both sides, and the signals file's keeps, for each node, the side that ingested last. Commit the two files together; a map written by an Anchors before format 9 is converted by `anchors migrate`.

A report no suite of `tests:` declares — a run of a few tests under a name of its own — is kept under its path until a full run of the declared suite measures the same scenarios or files again, and then dropped. Ingest a partial run under the declared suite's report path, or name it with `--suite`, so it replaces instead of piling up.

---

## 5. Related Concepts

- [The Unit](/docs/concepts/unit/): The local cluster of nodes forming each unit.
- [Project Layers](/docs/layers/): The architectural boundaries defining allowed edges in the graph.
- [Propagation & Impact](/docs/concepts/propagation-and-impact/): How changes travel across graph edges.
