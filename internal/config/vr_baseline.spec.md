<!-- @anchors
  code: VRBSN
  updated_at: 2026-12-10
  layer: config
-->
# VRBaseline — the name of a visual baseline beside its unit

> **Code**: `VRBSN`

## Overview

A visual baseline is the image a visual test compares a state's capture against, saved beside the
unit. The tool that writes it decides its name: one test runner turns the dot of
`Button.BUTTN-VR-S01.png` into a hyphen unless the name is handed to it as an array. The project
says which form it keeps in `derived.vr_baseline`, from three placeholders:

```yaml
derived:
  vr_baseline: "{unit}-{code}-VR-{state}"   # default "{unit}.{code}-VR-{state}"
```

`{unit}` is the unit's file name without its extension, `{code}` its code and `{state}` the state
(`S01`). A variant and the image extension follow the name (`-dark.png`). The visual gates
(`vr-baseline`, `vr-scenarios-tested`) and the map's capture edges read baselines by this name.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `derived.vr_baseline` | a name holding `{unit}`, `{code}` and `{state}` once each, ending with `{state}`, with no folder and no glob character; empty is the default | a placeholder missing or repeated, a name not ending with `{state}`, a folder or a glob character | this unit: refuses the configuration (`VRBSN-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `VRBSN-B01` | With no name declared, a baseline is `<Unit>.<CODE>-VR-<state>` beside the unit, as before the key existed. (`VRBaselineTemplate`, `BaselineStem`) |
| `VRBSN-B02` | A declared name is the one a state's baseline starts with, beside the unit; with no state, the name up to `{state}` without the separator before it is the prefix every state's baseline shares. (`BaselineStem`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `VRBSN-E01` | The name misses a placeholder or repeats one, does not end with `{state}`, or holds a folder or a glob character. | The configuration does not load, naming the key and the default. | The gates read the unit, the code and the state from a baseline's name; a variant and the extension follow the state; the baseline lives beside its unit. |
