---
name: ready
description: Check whether this branch would pass its merge, with the target branch's gates. Use before opening or merging a pull request, or when asked "is this ready?".
argument-hint: "[target branch]"
allowed-tools: Bash(anchors ready:*), Bash(anchors brief:*), Bash(anchors check:*), Bash(anchors guide:*), Bash(anchors close:*)
---

Run `anchors ready $ARGUMENTS` (no argument: the branch the project's branch flow merges this one into).
It checks only what the branch changed, judged with the target's gates, and counts the findings by gate and file.

- Exit 0: say the branch is ready, with the line counts it printed.
- Otherwise, for each blocking gate it lists, run `anchors check --base <target> --as base --gate <gate>` to see the findings in full, and `anchors guide gates <gate>` for the ways out.
- `--only-blocking` hides what only informs.

Fix what the gates found. A waiver is a decision someone defends later: propose one only with a reason, in the form `anchors guide waivers` gives, and say so to the user.

Work not yet committed is not on the branch: stage it with `git add <files>` and close it first with `anchors close -m "<message>"`.
