<!-- @anchors
  code: ACMRG
  updated_at: 2026-12-22
-->
# Action: merge another branch in

> **Code**: `ACMRG`

Brings another branch's work into this one (`git merge`, or `git pull` of the target branch). The
merge is not done when git stops complaining: the files that came in moved the map, and what the
other branch changed may break what this one proved.

## Command

    git merge <branch>

## Results

### ACMRG-O01 — MERGED CLEANLY: git found no conflict

### ACMRG-O02 — CONFLICT: git stopped on files both sides changed

Resolve each file by what both sides MEANT, not by picking a side; the map and the board files
have their own merge drivers (`anchors install-hooks` sets them up).
