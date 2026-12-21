---
name: retest
description: Run again the tests a change can break and record their results in the map. Use after editing code, specs or tests.
argument-hint: "[files]"
allowed-tools: Bash(anchors affected-tests:*), Bash(anchors test:*), Bash(anchors guide:*)
---

1. `anchors affected-tests $ARGUMENTS` lists the tests the change can break (no files: what differs from the last commit).
2. `anchors test --changed <files>` runs them through the suites the project declares and ingests what they leave.
   Without `tests:` in anchors.yaml, run the project's own command for the listed tests and ingest its report (`anchors guide evidence`).

Report what failed with the test's name and the assertion.
