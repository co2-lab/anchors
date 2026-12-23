---
name: retest
description: Run again the tests a change can break and record their results in the map. Use after editing code, specs or tests.
argument-hint: "[files]"
allowed-tools: Bash(anchors affected-tests:*), Bash(anchors test:*), Bash(anchors guide:*)
---

`anchors test --changed $ARGUMENTS` is the whole round in ONE command: it finds the tests the
change can break (the impact path), runs them through the suites the project declares, and
ingests what they leave. With no files it takes what the worktree changed against HEAD.
Do not chain impact, the test runner and `anchors ingest` by hand. The plugin's MCP tool `test_changed` does the same and answers JSON.

The screen gets one line per suite and the failing tests with their message; the runner's whole output is in the log the line names (`--full` streams it live instead).

`anchors affected-tests $ARGUMENTS` only lists them, when you want to see the list first.
Without `tests:` in anchors.yaml, run the project's own command for the listed tests and ingest
its report (`anchors guide evidence`).

Report what failed with the test's name and the assertion.
