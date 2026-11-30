<!-- @anchors
  code: ARGTR
  updated_at: 2026-11-30
  layer: gate
-->
# Architecture gates — the architecture specs confronted with one another and with the code

> **Code**: `ARGTR`

## Overview

The architecture specs (ARSPR) say what the system is, level by level, in C4's words. These gates
confront them with one another and with the code:

- `architecture-tree`: each spec sits where its level and its parent say.
- `layer-in-container`: every code layer is held by exactly one container.
- `relationship-honored`: code in one container depends on another only along a relationship.
- `component-specified`: a component names a spec of the map.
- `api-on-relationship`: an HTTP relationship names operations the contract has (SCBNS).
- `data-ownership`: every store is owned by one container.
- `containers-agree`: in `none` or `dsl` mode, the specs and the other source agree on the containers.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a spec | one with an architecture (ARSPR) | another | this unit: skipped |
| a level | 1 to 4, a range, `landscape`, `deployment`, `dynamic` | another | this unit: fails (`ARGTR-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `ARGTR-B01` | An architecture spec whose element is the one its level details — level 1 or 2 a `software-system`, 3 a `container`, 4 a `component` —, whose parent is an architecture spec one level up or at its level, and whose `details` names a row of that element in the parent's tables, detailed by no other child, passes. (`checkArchitectureTree`, `levelRange`, `detailsIn`) |
| `ARGTR-B02` | Every code layer held by exactly one container, every dependency between code of two containers along a relationship from the first to the second, every component a spec of the map, every HTTP relationship on operations of the contract, and every store owned by one container pass. (`checkLayerInContainer`, `checkRelationshipHonored`, `checkComponentSpecified`, `checkAPIOnRelationship`, `checkDataOwnership`) |
| `ARGTR-B03` | In `architecture_mode: none` the architecture specs and `containers:` agree on the containers and their layers; in `dsl` the specs and a workspace's items of kind `container` agree on their names; in another mode, with one source, the gate is skipped. (`checkContainersAgree`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `ARGTR-E01` | A level that is none, an element its level does not detail, a parent that is no architecture spec or not one level up, a child with no `details`, `details` naming no row, or an element detailed twice. | The gate fails, naming each. | A tree whose levels do not fit is a diagram nobody can draw. |
| `ARGTR-E02` | A layer in two containers or one the project does not declare, a dependency across containers with no relationship, a component with no spec, an HTTP relationship on an operation the contract lacks, a store owned twice; a code layer in no container, or an HTTP relationship naming no operation, diverge. | The gate fails or diverges, naming each. | The architecture the specs draw and the one the code has would drift apart in silence. |
| `ARGTR-E03` | A container one source declares and the other does not, or one held with other layers in `none` mode. | The gate fails, naming the container and both sides. | Two sources of one architecture that disagree leave nobody knowing which is the system. |
