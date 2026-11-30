<!-- @anchors
  code: DSGTD
  updated_at: 2026-11-30
  layer: gate
-->
# Design gates — the design as files, confronted with the code and the specs

> **Code**: `DSGTD`

## Overview

The design lives in the repository as files, whatever tool drew it — Penpot, Figma, Tokens Studio,
or none: the tokens in the W3C format, read as a layer's items at any depth
(`select: "**"`, `leaf: "$value"`, ARITR), an inventory of components with the spec code in each,
and a frame per state of a spec (`design/frames/<CODE>-S02.png`). A layer of the design says how
the code uses a token (`token_pattern:`, its first group the token's path).

```yaml
layers:
  tokens:
    kind: design
    pattern: "design/tokens/*.json"
    headless: true
    token_pattern: 'token\(["'']([\w.]+)["'']\)'
    items: [{ kind: token, select: "**", leaf: "$value" }]
  frames: { kind: design, pattern: "design/frames/*.png", headless: true }
```

- `token-defined`: every token the code uses exists in the tokens.
- `states-designed`: every state a spec registers has its frame.
- `inventory-specified`: every component of the inventory names a spec.

A raw value where a token is required — a colour in a screen — is the layer's `forbid:` rule,
which exists already.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the uses | the matches of every design layer's `token_pattern` | no pattern declared | this unit: skipped |
| the frames | images of layers of kind `design`, named `<CODE>-<state>` or `<Unit>.<CODE>-<state>` | none | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `DSGTD-B01` | Every token the code uses defined, every state a spec registers with its frame, and every component of an inventory with a spec of the map pass; with no token pattern, no state, or no frame in the design, the gate is skipped. (`checkTokenDefined`, `checkStatesDesigned`, `checkInventorySpecified`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DSGTD-E01` | A token the design does not define, a state with no frame, a component with no spec. | The gate fails, naming each. | A design and a code that disagree are found by the user first. |
