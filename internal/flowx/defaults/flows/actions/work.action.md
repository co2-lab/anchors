<!-- @anchors
  code: ACWRK
  updated_at: 2026-12-22
-->
# Action: `anchors work` — compose the step's procedure

> **Code**: `ACWRK`

Gives WHOEVER WORKS what to read, in which order, where the pieces are born, what is out of scope,
and the gates that will charge. Composed from `anchors.yaml`: nothing is invented here.

## Command

    anchors work <step> --for <target>       step: spec|code|feature|test|review

## Results

### ACWRK-O01 — PROCEDURE COMPOSED: whoever works knows what to do

Writing the artifact is the reader's work: Anchors generates no content.

### ACWRK-O02 — TARGET OUTSIDE THE STRUCTURE: the procedure comes out generic

Measured: `work spec --for /tmp/missing.go` composes a procedure for a file that does not exist
and matches no layer. The text comes out, but with no layer resolved it loses what is most useful:
that layer's guides, the paths of the pieces, the gates that will charge.

A generic procedure looks like a procedure. It is a result to treat, not to ignore.
