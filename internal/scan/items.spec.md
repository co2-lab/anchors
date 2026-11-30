<!-- @anchors
  code: ARITR
  updated_at: 2026-11-30
  layer: scan
-->
# Artifact items — the things another tool's file holds, each with its code, version and revision

> **Code**: `ARITR`

## Overview

An artifact of another tool — an API contract, a data model, an architecture workspace, a set of
design tokens — holds many things a spec answers for, each with its own code and version: an
operation, a schema, a table. Anchors reads none of their syntaxes. A layer names, as paths of
keys, where its items are in the file read as YAML or JSON, or in the JSON its `converter` prints
for a format that is neither:

```yaml
layers:
  api-contract:
    kind: contract
    pattern: "contracts/*.openapi.yaml"
    headless: true
    items:
      - { kind: operation, select: "paths.*.*", name: operationId, code: x-anchors-code, version: x-anchors-version }
      - { kind: schema, select: "components.schemas.*", name: $key, code: x-anchors-code, version: x-anchors-version }
  data-model:
    kind: schema
    pattern: "db/*.dbml"
    converter: "npx dbml2json"      # the content on stdin, the path as $1, JSON on stdout
    items:
      - { kind: table, select: "tables.*", name: name }
```

Each item becomes part of the file's node, keyed `<kind>:<name>`, with its code, its version and
the revision of its own content. The spec whose code an item carries references the artifact
(GRBLG-B34), so a change to either reaches the other.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a selector's `select` | keys separated by `.`, `*` for every key of a map or element of a list | — | the configuration (CNFGO-E14) |
| `name`, `code`, `version` | a scalar field of the item, `$key` for the last key on the path; `fields` the item's map whose keys are its fields (`properties`) | a field that is missing or not a scalar | this unit: the item is named by its key, with no code or version |
| the file | YAML or JSON, or anything its converter turns into JSON | another content, a converter that fails | this unit: no items, and why (`ARITR-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `ARITR-B01` | The layer's selectors find the artifact's items, each named by its `name` field or, with none, by its key, keyed `<kind>:<name>`, with its code and version, its fields — the keys of the map `fields` names, sorted —, a revision of its own content in a canonical form, the revision of its payload — the content without its code, version, the versions it serves and every `x-anchors-` field —, the names its `$ref`s point to, the versions its `serves` list names, and the contract kind its selector says it is a twin of (`twin:`): an item's revision moves with its content alone, and its payload's not with a version bump. (`itemsOf`, `selectPath`, `keysOf`, `withoutMeta`, `refsOf`, `listOf`, `ItemsOf`) |
| `ARITR-B02` | A layer's converter receives the file's content on stdin and its path as `$1`, and what it prints is read as JSON; what it printed is kept under `.anchors/cache/converter/`, by the converter and the content, so the same file is not converted twice. (`convert`) |
| `ARITR-B03` | A selector of every depth (`select: "**"`) finds each map holding its leaf key — a design token's `$value` —, named by its path of keys joined by dots, in sorted order. (`leaves`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `ARITR-E01` | The converter fails, or the content is not YAML or JSON. | No items, and why — with what the converter said —, which `map build` prints and the node keeps. | An artifact whose items vanish in silence would read as one with nothing in it. |
