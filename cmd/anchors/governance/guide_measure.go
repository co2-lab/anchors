// @anchors
//   code: GMCGD
//   ref: GVGDG

package governance

// measureGuide is the ruler for what a record measures: the target its evidence meets, the
// limit it must stay under with the headroom the project allows itself, the trigger that
// sends it to be revisited, and the value of a decision the code holds.
const measureGuide = `# Measure guide (targets, limits and their headroom, triggers, values)

## The problem

A requirement that says "50 requests a second" or "under 4 KB" is a sentence until something
measures it, and a limit summed by many small changes breaks on the one that crossed it —
each change, alone, was far from it. Anchors does not measure: the project's own tool
writes a report, and an annotation on the record says where the value is and what it must
meet. Anchors reads no syntax of the language and no format of the report beyond the path
and the field or pattern given.

## The annotations

On the record's line (a requirement, a decision — the layer says which records are
measured, ` + "`measured:`" + ` in anchors.yaml):

    | RNF-02 | 50 req/s | <!-- @measure: RNF-02 report=load/k6.json field=metrics.http_reqs.values.rate >= 50 --> |

- ` + "`report=`" + ` the report's path from the project's root, written by the project's tool;
- ` + "`field=`" + ` a dotted path into its JSON, or ` + "`pattern=`" + ` a regular expression whose first group
  is the value, over its text;
- a comparison and the target: ` + "`>=`, `<=`, `>`, `<`, `==`, `!=`" + `.

` + "`requirement-evidenced`" + ` asks each measured record to carry one, and its report to be there,
newer than the last change of the files that realize the record, and to meet the target.

## A limit and its headroom: a budget

A limit — ` + "`<=`" + ` or ` + "`<`" + ` — takes its headroom, in percent of the target:

    | RNF-07 | a function's environment under 4 KB | <!-- @measure: RNF-07 report=build/budget.json field=env.largest <= 4096 warn_at=80% fail_at=90% --> |

- past ` + "`warn_at=`" + `, the measure diverges: it informs, within the limit and close to it;
- past ` + "`fail_at=`" + `, it fails, the limit not yet reached.

The report is the project's: a step of its build reads the artifact as it will be deployed
— the synthesized template, the bundle, the image — and writes the numbers that have a
limit (the largest environment of a function, the template's size, the grants of a role).
A budget measured on what each change adds would miss the sum; measured on the artifact,
it sees the sum before it breaks. Each limit is a record of its own, with its reason.

## Triggers and values

- ` + "`@trigger: D-18 report=load/lag.json field=lag_seconds > 60`" + ` — a condition that, holding,
  sends the record to be revisited (` + "`trigger-fired`" + `); ` + "`@trigger: ADR-0003 judged`" + ` asks a
  judge instead, and ` + "`@trigger: P-01 never`" + ` says it is not to be revisited.
- ` + "`@param: D-14=100`" + ` — in the code, on the line holding a value a decision fixed (or the
  line above it): ` + "`decision-parameter`" + ` asks the value to be the record's and the line's.
`
