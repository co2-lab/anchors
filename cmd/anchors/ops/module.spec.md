<!-- @anchors
  code: MDLOU
  updated_at: 2026-12-05
  layer: comando
-->
# Module — the conformance modules, their gates, and the block that adopts one

> **Code**: `MDLOU`

## Overview

A module is a package of gates for one area of conformance (CNFGO-B89). `anchors module` says
what each one holds and how a project adopts it: the gates to declare, the method guide in effect,
and the `anchors.yaml` block that adopts it with its severity lowered, so the project sees where
the module would bar before it bars. It writes nothing, and proposes no structure. The record
layers are the project's to declare.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a module's name | one of the modules Anchors has | another | this unit: refused (MDLOU-E01) |
| the configuration | the project's, or none | one that does not load | the configuration |

## Effects

| Effect | Description |
| --- | --- |
| `MDLOU-B01` | `module list` says each module Anchors has, with how many gates it holds. (`newModuleListCmd`) |
| `MDLOU-B02` | `module show` says each gate of the module — what it measures, the kinds it reads, a judgment said, the ones the project declares marked —, the method guide its judgments read and whose it is, and the block that adopts it: the module with `severity: { fail: inform, pending: inform }` and, by name, the gates the project does not declare yet. (`newModuleShowCmd`, `printModule`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MDLOU-E01` | The module named is not one Anchors has. | The command fails naming the ones it has. | A block for a module that does not exist would not load. |
