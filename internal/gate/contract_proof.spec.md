<!-- @anchors
  code: CNPRC
  updated_at: 2026-11-30
  layer: gate
-->
# Contract proof — every promised version tested, every API workflow a declared scenario

> **Code**: `CNPRC`

## Overview

A contract promises, for each operation, its current version and the older ones it still serves
(`x-anchors-serves`, CNVRC). The client is tested against the version it declares and the
backend against each it serves: a test that calls the operation at a version marks it
(`@operationId: id@1.1.0`, CNMRC), and `version-tested` asks one test per promised version.

An Arazzo workflow tagged with a scenario (`x-anchors-scenario: CODE-B03`, read as its item's
code through the layer's selector) is the API-level twin of a feature scenario.
`workflow-of-scenario` asks that the scenario it names is one a spec declares.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a test's call | a mark in a file of kind `test` | a call marked in a file of code | this unit: it proves no version |
| a workflow | an item of kind `workflow` whose code is a scenario | one with no code | this unit: not confronted |

## Effects

| Effect | Description |
| --- | --- |
| `CNPRC-B01` | Every version an operation promises — its own and those it still serves — that a test calls at that version passes. (`checkVersionTested`) |
| `CNPRC-B02` | An API workflow tagged with a scenario the spec of its unit declares passes. (`checkWorkflowOfScenario`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CNPRC-E01` | A promised version no test calls; a call outside a test counts for none. | The gate fails, naming each `<id>@<version>` untested. | A version the backend keeps serving with no test is a promise nothing holds. |
| `CNPRC-E02` | A workflow names a scenario no spec declares. | The gate fails, naming the workflow and the code. | A workflow proving a scenario nobody declared proves nothing the specs ask. |
