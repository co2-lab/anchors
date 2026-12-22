<!-- @anchors
  code: ACMAP
  updated_at: 2026-12-22
-->
# Action: `anchors map build` — put the disk in the map

> **Code**: `ACMAP`

Scans the project and rebuilds `anchors.graph.yaml`: the nodes, the edges, and the validation
stamps the rebuild keeps.

It is the piece most repeated across flows, always for the same reason: `impact` and `check` read
the MAP, not the disk. A new file exists for them only after this action.

## Command

    anchors map build

## Results

### ACMAP-O01 — MAP UP TO DATE: the graph reflects the disk

### ACMAP-O02 — STAMP LOST: the rebuild did not find a node that had a validation

A warning, not a failure: removing a node legitimately removes its stamps. What the action does is
turn a silent loss into a visible one; an adversarial review's report is expensive to redo.
