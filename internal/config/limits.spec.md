<!-- @anchors
  code: LMTSI
  updated_at: 2026-12-10
  layer: config
-->
# Limit — a threshold that depends on the machine it runs on

> **Code**: `LMTSI`

## Overview

A project runs on a laptop of 2 CPUs and on a server of 32; one number fits neither. A limit is
one value (`2`, `4GB`), a share of the machine (`50%`), or tiers by the machine's capacity — the
first that matches wins, one with no `when` is the default:

```yaml
max_cpu:
  - when: {cpus: "<=2"}
    value: 1
  - when: {cpus: ">6", memory: ">=32GB"}
    value: 4
  - value: 2
```

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a limit | a scalar value, or a list of tiers each with a `value` and an optional `when` | a mapping, a tier with no value, a `when` with nothing in it | this unit: refuses the configuration (`LMTSI-E01`) |
| a value | a number or a share (`2`, `50%`) for a count, a size or a share (`4GB`, `25%`) for bytes | anything else | this unit (`LMTSI-E01`) |
| a condition | `cpus` and `memory`, each an optional comparison (`<=`, `<`, `>=`, `>`, `==`) and a number or a size | anything else | this unit (`LMTSI-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `LMTSI-B01` | A limit is read as one value or as a list of tiers, and written back as it was written. (`Limit`, `UnmarshalYAML`, `MarshalYAML`, `Single`, `IsSet`, `IsZero`) |
| `LMTSI-B02` | For a machine, the first tier whose condition holds is the one, a tier with no condition is the default, and the one picked says which it was; with none for the machine, the limit is not set there. (`Pick`) |
| `LMTSI-B03` | A value reads as a count — a number, or a share of the whole asked — or as bytes — a size, or a share of the whole asked. (`Count`, `Bytes`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `LMTSI-E01` | A limit that is neither a value nor a list, a tier with no value or a value of the wrong kind, or a condition that is empty or does not read. | The configuration does not load, naming the field. | A limit that does not read limits nothing, and a condition that does not read would pick the default on every machine in silence. |
