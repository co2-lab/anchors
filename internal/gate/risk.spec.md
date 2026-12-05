<!-- @anchors
  code: RSKIX
  updated_at: 2026-12-05
  layer: gate
-->
# Risk gates — risks, threats and vulnerabilities confronted with their numbers, owners, decisions, code and deadlines

> **Code**: `RSKIX`

## Overview

The risk module confronts a project's records of risk with what they say and with the rest of the
project. Its records are rows of tables in the project's own shape: each layer names the header
of each field it has (`columns:`), and the gates read the cell under it (DCRCD).

```yaml
layers:
  risks:
    kind: risk
    pattern: "docs/risks.md"
    code_pattern: 'R\d{2}'
    columns: { probability: "Prob.", impact: Impact, exposure: Exposure, response: Response, owner: Owner }
    respond_at: 6
    owners: [SRE, Architect]
  vulnerabilities:
    kind: vulnerability
    pattern: "docs/vulnerabilities.md"
    code_pattern: 'V-\d{2}'
    columns: { severity: Severity, status: Status }
    severities: { crítica: critical, alta: high }
    deadlines: { critical: 7d, high: 30d, medium: 90d }
```

- `risk-exposure-computed`: each risk's exposure is its probability times its impact, each a
  number or a word of the layer's `scale:`.
- `risk-owned`: each risk names its owner, one of the roles the layer's `owners:` declares.
- `risk-responded`: each open risk at or above `respond_at:` names its response — a record that
  exists, or a file it links to.
- `risk-accepted-decided`: each accepted risk or vulnerability cites the accepted decision that
  accepts it.
- `threat-controlled`: each threat whose control is implemented or tested is cited by the code or
  a test that carries it.
- `data-class-honoured`: a judgment; the judge reads each secret or confidential datum of the
  data-class table against the code, for a log or an event its row does not allow.
- `vulnerability-deadline`: no open vulnerability is past the deadline its severity gives, counted
  from its `found` column or from the commit that first wrote its code.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a node | a file of a risk, threat or vulnerability layer, with records | another | this unit: skipped |
| a field | a cell under the header the layer names | a header the table lacks | this unit: the field is empty, and a gate that needs it says so |

## Effects

| Effect | Description |
| --- | --- |
| `RSKIX-B01` | Each risk whose exposure is its probability times its impact, each read as a number or a word of the layer's scale, passes; a layer that names no probability, impact or exposure column is skipped. (`checkRiskExposureComputed`, `riskNumber`) |
| `RSKIX-B02` | Each risk naming an owner among the layer's `owners:` passes; with no `owners:`, every risk naming one is pending, the roles left to declare. (`checkRiskOwned`) |
| `RSKIX-B03` | Each open risk — so written, or with no status — at or above `respond_at:` whose response names a record of the map, or links to a file that exists, passes; a risk below it, or closed, is not asked. (`checkRiskResponded`, `responseNamed`) |
| `RSKIX-B04` | Each accepted risk or vulnerability whose row cites an accepted ADR or decision passes. (`checkRiskAcceptedDecided`) |
| `RSKIX-B05` | Each threat whose control is implemented or tested, cited by a file of code or a test, passes. (`checkThreatControlled`) |
| `RSKIX-B06` | An open vulnerability is due the days its canonical severity's deadline gives after it was found — its `found` column, else the commit that first wrote its code into the file —; none past due passes, and a severity with no deadline is not asked. (`checkVulnerabilityDeadline`, `severityOf`, `foundAt`) |
| `RSKIX-B07` | `data-class-honoured` is a judgment on the data-class layers whose question reads each datum of a secret or confidential class against the code that handles it: a log, an event, a message or a response its row does not allow fails naming where. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RSKIX-E01` | A risk's exposure is not its probability times its impact, or one of the three is neither a number nor a word of the scale. | Fails naming each risk, with the product. | An exposure computed by hand drifts when one number is revised. |
| `RSKIX-E02` | A risk names no owner, or one the layer's `owners:` does not declare. | Fails naming each. | A risk nobody owns is answered by nobody. |
| `RSKIX-E03` | An open risk at or above `respond_at:` whose response names no record that exists and links to no file. | Fails naming each and the threshold. | A response in prose alone cannot be followed nor confronted. |
| `RSKIX-E04` | An accepted risk or vulnerability whose row cites no accepted decision. | Fails naming each. | A risk accepted without a decision was accepted by nobody. |
| `RSKIX-E05` | A threat whose control is said implemented or tested, cited by no code nor test. | Diverges naming each. | A control said done that no code carries may not be done. |
| `RSKIX-E06` | An open vulnerability past its deadline; one with no date to count from. | A critical or high one fails naming each and its due date; another past due, or one with no date, is pending. | A deadline nobody confronts is no deadline. |
