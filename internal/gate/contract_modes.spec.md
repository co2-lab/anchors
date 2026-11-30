<!-- @anchors
  code: CNMDC
  updated_at: 2026-11-30
  layer: gate
-->
# Contract modes — which side of a contract rules, and its twins in other artifacts

> **Code**: `CNMDC`

## Overview

A contract layer says which side rules it (`mode:`): `spec` — the specs compile it, and
`docs-fresh` keeps it current —, `contract` — written by hand, the default —, `code` — a command
the project declares prints it from the code (`generate:`, the file as `$1`), and the file is
committed —, or `none` — nothing generates anything, and every end is confronted with the others.
`contract-generated` confronts a `code`-mode contract with what its command prints today.

One thing is often described twice: a GraphQL type and the contract's schema of the same name, a
table and the schema stored in it. Another layer's selector says its items are twins of the
contract's of a kind (`twin: schema`, ARITR); `twins-agree` confronts each twin's fields with its
namesake's, by name, read from both files — the types are the contract tests'.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `mode` | `spec`, `contract`, `code`, `none`; `code` with `generate` | another word, `code` with no command | the configuration (CNFGO-E15) |
| the command's output | the contract, on stdout | a command that fails | this unit: pending, with what it said |

## Effects

| Effect | Description |
| --- | --- |
| `CNMDC-B01` | A contract in `code` mode passes when the file is what its `generate` command prints, trailing line breaks apart; a contract in another mode is skipped. (`checkContractGenerated`) |
| `CNMDC-B02` | A twin whose fields are its namesake's passes; a twin with no namesake in the map diverges, naming it; a file with no twin is skipped. (`checkTwinsAgree`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CNMDC-E01` | A `code`-mode contract differs from what its command prints, or the command fails. | The gate fails asking to run it and commit its output; a command that fails is pending, with what it said. | The committed file is what clients read; one the code no longer prints is a contract nobody serves. |
| `CNMDC-E02` | A twin lacks a field its namesake has, or has one it lacks. | The gate fails, naming the twin, the namesake's file, and the fields missing and extra. | Two descriptions of one thing that disagree are the drift between an API and its schema. |
