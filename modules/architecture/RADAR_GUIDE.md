# Radar method — the default guide of the architecture module

This guide says how an ADR's radar is filled: what a score means, how a weight is chosen, and when an
option is vetoed. It is the method `matrix-honours-guide` judges a radar against when the project
declares no guide of its own (`modules.architecture.method`). A project may replace it. Its own guide
must keep the four sections below, which `matrix-guide-shape` checks, but their content is the
project's to change.

Anchors checks the floor on every radar, whatever the guide says:

- at least 3 criteria and 2 options;
- every criterion has a weight;
- every score is inside the scale and carries its evidence;
- the result is the weighted mean, computed, never typed;
- a vetoed option does not win;
- a choice other than the winner records the adjustment that explains it.

## Scale

A score goes from 1 to 5, and it comes from facts. Each criterion asks 4 yes-or-no questions, and the
score is 1 plus the number of "yes" answers. The evidence of a score says which questions were answered
"yes", and what shows it.

| Score | "Yes" answers | Meaning |
|---:|---:|---|
| 1 | 0, or a veto | Critical |
| 2 | 1 | Weak |
| 3 | 2 | Adequate |
| 4 | 3 | Good |
| 5 | 4 | Excellent |

A higher score is always better, on every criterion: name a cost criterion for what is saved, such as
"Economy", so that 5 is the cheapest option. A score compares the option with what this system needs,
not with the product in general.

## Criteria

Pick the criteria of the catalog that apply to the decision, at least 3. A decision may add a criterion
of its own, with its 4 questions and its veto, and say why the catalog did not have it.

| Criterion | Questions | Veto |
|---|---|---|
| Business alignment | Does it meet a business constraint or capability? Does it deliver value early? Is it compatible with the stack and the rules the business already follows? Does it support the expected evolution? | It contradicts a business constraint |
| Security | Is access controlled by identity? Does it add no exposure? Is it easy to audit? Does isolation not depend on discipline in the code alone? | It exposes one tenant's data to another |
| Performance | Does it meet the latency targets? Does it add no network call to the critical path? Is the latency stable? Is the consumption low? | It misses the latency target |
| Scalability | Does it meet ten times the expected load without changing the architecture? Does it scale without manual coordination? Does it create no new bottleneck? Does the effort grow slower than the load? | It does not meet the expected load |
| Reliability | Does a failure stay isolated? Do common failures lose no confirmed data? Does it recover on its own? Is there no single point of failure, and is retrying safe? | A common failure loses confirmed data |
| Economy | Does it add no paid component? Is the added fixed cost small for this system? Does the cost grow slower than the load? Is building and keeping it cheap in people's time? | Its cost is out of the budget the business set |
| Simplicity | Does it add no component? Does it need no concept the team does not know? Does it need little code? Is it easy to test locally? | None |
| Operability | Is it managed? Does it update without downtime? Does it offer standard telemetry? Does the team already master it? | It needs a dedicated specialist the team does not have |
| Portability | Does it work the same locally and in the cloud? Can the vendor be changed? Does it use an open standard? Does it keep data out of a proprietary format? | None |
| Fit to the problem | Does it fit the shape of the data? Does it offer the guarantees natively? Does it avoid compensating logic? Was it made for this volume? | It lacks a guarantee the system requires |

## Weights

Choose the weights before scoring the options. A weight chosen after seeing the scores tunes the result
to an answer someone already preferred.

| Weight | Rule |
|---:|---|
| 4 | Business alignment, in every decision |
| 3 | The decision directly touches a business constraint through this criterion |
| 2 | Relevant to this decision |
| 1 | Secondary |

Security weighs at least 2 in every decision where it is a criterion, and 3 when the decision touches
the isolation between tenants or a regulator's requirements. Name the decisive criterion (`decisive:`).
The recalculation then shows whether the winner holds without it.

## Vetoes

A veto eliminates an option, whatever its mean. An option is vetoed when it meets the veto condition of
a criterion. The radar then names that criterion as the option's veto (`veto: <criterion>`). A vetoed
option is still shown, so that the reader sees it was considered, but it cannot be chosen.

The result supports the decision but does not replace it. The architect decides. A choice other than the
computed winner, or a score changed after the evaluation, is recorded with its reason: an adjustment
for the choice, and a revision row for the change of an accepted decision.
