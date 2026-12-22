<!-- @anchors
  code: ACREL
  updated_at: 2026-12-22
-->
# Action: the RELEASE — publish the version

> **Code**: `ACREL`

Fires on the push of a version tag. Builds the artifacts and publishes them.

It has no branch: it publishes, or it fails. It is the end of the delivery line, and the only
trigger here that decides nothing: it carries out what the tag already decided.

## Trigger

    git push origin v<version>     (the project's release workflow)

## Results

### ACREL-O01 — PUBLISHED: the artifacts are available

### ACREL-O02 — FAILED: the release build broke

The tag exists and the release does not. The fix is to correct and tag again: deleting a published
tag would break whoever already fetched it.
