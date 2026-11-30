<!-- @anchors
  code: SCBNS
  updated_at: 2026-11-30
  layer: gate
-->
# Schema bound — the code's objects and calls agree with the contract they mark

> **Code**: `SCBNS`

## Overview

The app wrote a field the backend had stopped accepting, and no one confronted the two sides
(reported from a project, at a release). The code marks the objects that are schemas of the
contract, the handlers that serve its operations and the calls that consume them (CNMRC); the
contract is a layer whose items are its schemas and operations (ARITR).

- `schema-bound` confronts each marked block: three counts agree — the declared `properties=N`,
  the `@property` marks between `@schema` and `@schema-end`, and the schema's properties in the
  contract —, and every name exists there. An object that binds a subset says `partial`, and is
  confronted on its names only.
- `operation-implemented` confronts each contract's operations with the handlers in the map —
  exactly one each — and each file's `@operationId` with the contract's operations.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the contract | the items of kind `schema` (with `fields`) and `operation` of the map's layers | no schema in the map | this unit: pending, naming the layer to declare |
| a file's marks | as CNMRC reads them | a file whose comments nobody declared | this unit: skipped |

## Effects

| Effect | Description |
| --- | --- |
| `SCBNS-B01` | An object bound between `@schema` and `@schema-end`, whose declared count, `@property` marks and the contract's properties agree, and each of whose names the contract has, passes; a loose use of a property, qualified, passes when the contract has it; a file with no mark is skipped. (`checkSchemaBound`) |
| `SCBNS-B02` | An object that says `partial` is confronted only on its names; one that binds fewer properties than the contract's without saying it fails, naming the contract's. (`checkSchemaBound`) |
| `SCBNS-B03` | Every operation of a contract has exactly one handler marked `@operationId`; one with none, or with several, fails naming them. (`checkOperationImplemented`) |
| `SCBNS-B04` | Every `@operationId` of a file of code — a handler's, or a client's with its version — names an operation of the contract. (`checkOperationImplemented`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `SCBNS-E01` | A block left unclosed, nested in another, closed under another name, with no count or a count its marks do not reach; a loose property not qualified; a schema or a property the contract lacks. | The gate fails, naming each, with its line. | Without a parser, the block's bounds and count are what tell the object's end; a name the contract lacks is the drift the gate exists for. |
