---
name: msg
description: Write or check a commit message the commit-msg hook accepts, waivers included. Use before committing.
argument-hint: "[message]"
allowed-tools: Bash(anchors commit-msg:*), Bash(anchors guide:*), Bash(anchors code list:*)
---

Check the message with `anchors commit-msg -m "<message>"` before committing: it runs in a second, the gates do not.
With no message given, write one for the staged change and check it.

- The subject: `type(scope): what changed`, in the project's format.
- A waiver: `[skip-<gate>@<CODE>: reason]`, the reason mandatory (`anchors guide waivers`).
- A spec rule changed to match the code on purpose: `[spec-follows-code@<CODE>: why]`. A turn that fixes what a check said: `[fix-turn: what it said]`.
- Fix every problem it names, then commit with that same message.
