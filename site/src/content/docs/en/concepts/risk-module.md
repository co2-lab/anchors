---
title: "Risk Module"
description: "How Anchors confronts a project's risks, threats and vulnerabilities with their own numbers, owners, decisions, code and deadlines."
---

The **risk** module confronts a project's records of risk with what they say and with the rest
of the project. Anchors computes, compares and reports. The project keeps its tables in its own
shape and language.

```sh
anchors module show risk    # its gates, and the block that adopts it
```

## Tables in the project's shape

Risks, threats and vulnerabilities are records: rows of a table whose first cell is a code in the
project's scheme (`R01`, `T-3`, `V-07`). Each layer names the header of each field it has
(`columns:`), and the gates read the cell under it. Anchors proposes no table shape.

```yaml
layers:
  risks:
    kind: risk
    pattern: "docs/risks.md"
    code_pattern: 'R\d{2}'
    columns: { probability: "Prob.", impact: Impact, exposure: Exposure, response: Response, owner: Owner }
    scale: { low: 1, medium: 2, high: 3 }   # when the table grades in words
    respond_at: 6                           # the exposure from which an open risk must respond
    owners: [SRE, Architect, Security]
  vulnerabilities:
    kind: vulnerability
    pattern: "docs/vulnerabilities.md"
    code_pattern: 'V-\d{2}'
    columns: { severity: Severity, status: Status, found: Found }
    statuses: { planned: open, partial: open }
    severities: { crítica: critical, alta: high }
    deadlines: { critical: 7d, high: 30d, medium: 90d }
  data:
    kind: data-class
    pattern: "docs/data-classes.md"
```

A risk is `open`, `mitigated`, `accepted` or `closed`. A risk with no status is open. A threat's
control is `planned`, `implemented`, `tested` or `accepted`. A vulnerability is `open`, `fixed` or
`accepted`. A layer maps the project's words to these with `statuses:`.

## Gates

| Gate | What it confronts |
| --- | --- |
| `risk-exposure-computed` | Each risk's exposure is its probability times its impact, in numbers or words of the scale |
| `risk-owned` | Each risk names its owner, one of the roles `owners:` declares. With no roles declared it is pending |
| `risk-responded` | Each open risk at or above `respond_at` names its response: a record that exists, or a file it links to |
| `risk-accepted-decided` | Each accepted risk or vulnerability cites the accepted decision (ADR or decision log) that accepts it |
| `threat-controlled` | Each threat whose control is implemented or tested is cited by the code or a test that carries it (divergence) |
| `vulnerability-deadline` | No open vulnerability is past the deadline its severity gives. A critical or high one fails, another is pending |
| `data-class-honoured` | Judgment: no secret or confidential datum reaches a log or an event its row does not allow |

A vulnerability's deadline is counted from its `found` column, or, without one, from the commit
that first wrote its code into the file. It is the one gate whose verdict changes with the date.

The module reuses the record gates of the [architecture module](/docs/concepts/architecture-module/):
`record-code-unique`, `record-shape` and `record-history-kept` read risks, threats and
vulnerabilities too. A risk's revisit condition is a [trigger](/docs/concepts/architecture-module/#measures-triggers-and-values)
(`@trigger: R04 report=… field=connections_used_pct > 80`).

## Adopting it

```yaml
modules:
  risk:
    severity: { fail: inform, pending: inform }
```

Declare the layers, paste the gates `anchors module show risk` lists, and remove the severity
once they are green.
