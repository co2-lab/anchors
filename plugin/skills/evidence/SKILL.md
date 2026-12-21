---
name: evidence
description: Bring stale test evidence up to date in the right order. Use when a gate says evidence is stale or a proof is missing.
allowed-tools: Bash(anchors guide:*), Bash(anchors touch:*), Bash(anchors stamp:*), Bash(anchors map build:*), Bash(anchors test:*), Bash(anchors check:*)
---

Read `anchors guide evidence` and follow its order: touch, stamp, map build, then the tests and their ingestion, then commit the map and signals with the change.
`anchors check --gate evidence-fresh --no-record` shows what is still stale and why.
An edit that proves nothing new (a comment, a marker) keeps its evidence with `anchors keep-evidence <file> --reason "…"` — say the reason to the user.
