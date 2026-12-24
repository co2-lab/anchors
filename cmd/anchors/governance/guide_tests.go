// @anchors
//   code: GDCMA
//   ref: GVGDG

package governance

// testGuide é a régua universal do artefato TEST: a prova executável dos cenários.
// Agnóstico de framework (Jest, pytest, go test, …).
const testGuide = `# Test guide (the executable ruler)

The test is the executable proof of the feature's scenarios. It closes the
traceability chain: the same code crosses spec → feature → test. A test that passes
by mistake is worse than no test — it lies about the system's health.

## The pyramid

Organize the tests by cost and scope, from cheap to expensive:
- UNIT — pure logic, no environment. Fast, runs anywhere.
- INTEGRATION — one module with its edges (infrastructure) mocked; the domain runs
  for real.
- END-TO-END — the real flow crossing the system boundaries.
- VISUAL REGRESSION — for screens and components: each state captured and compared with
  its baseline image (see below).
Each feature scenario already arrived classified at its natural level — prove it there.

## The golden rules (what separates a real test from theatre)

- COVERS THE HAPPY PATH + AT LEAST ONE ERROR. Every tested behaviour proves the main
  path AND at least one failure case.
- TEST THE REAL PRODUCTION CODE. An inline mock that REPLICATES the logic inside
  the test is forbidden — it does not exercise the real code and produces zero coverage. Writing and
  reading through the same low-level path in the same test is forbidden — that tests the library, not
  your code.
- MOCK THE INFRASTRUCTURE AT THE EDGE, not the internal units. Let the domain execute
  for real; mock only what leaves the process (network, disk, external service). Mocking the
  whole internal unit zeroes the coverage that matters.
- ISOLATION AND CLEANUP. Test data carries an identifiable prefix; clean up at the end (and
  keep a global safety net). Never leave permanent test data.
- CENTRALIZE THE SETUP. Do not create data inside each case when there is shared
  state — centralize the seed; it avoids races and contention.
- ASYNCHRONY/EVENTUAL CONSISTENCY MADE EXPLICIT. If the system is eventually
  consistent, wait on a predicate (retry/poll), do not read right after writing.

## Proving a boundary: the instrument follows the SHAPE of the input space

A boundary rule says what may NOT come out, or what alone is accepted: "the screen
asserts no state of X", "no credential crosses", "only these fields". The rule applies to
EVERY input, and a test that checks ONE representative leaves the neighbour open. The
instrument is chosen by the shape of the input space, not by taste:

- SMALL AND CLOSED (a handful of values: the verdicts, the states, the environments) →
  EXHAUSTIVE. ` + "`it.each`" + ` over the whole set, read from the source of truth (the exported
  list, the type's members), never a copy typed in the test. A value added later is
  tested without anyone remembering to.
- LARGE BUT STRUCTURED (numbers, strings, nested objects built from a few kinds of part)
  → A TABLE OF CLASSES. One case per class that can behave differently (empty, zero,
  null, at the limit, one past it, each variant of the union), each named for the class.
- OPEN (anything a source may send, any text) → CLOSE THE OUTPUT OR THE SOURCE, never a
  list of the forbidden. Assert the exact set of keys that comes out, or read the unit's
  own code for what it cannot reach (imports, module state). A blacklist of names only
  proves the names someone remembered.

Measured, in a real project: nine surviving mutants across four units, all the same
shape — the boundary closed for one case, the neighbour left open.

## Doubles of a module: the stamp, and who refreshes it

When a test doubles a module of the project (` + "`jest.mock`" + `, ` + "`vi.mock`" + `…), the double
carries a stamp — ` + "`// @contract: <file> | <anchor line> | <lines> | <hash>`" + ` — that the
` + "`mock-stamped`" + ` gate recomputes against the real file. Write missing stamps with
` + "`anchors stamp`" + `; it never rewrites an existing one.

A double over a MEMBER of something the test imported — a spy, a replaced property — is a
double of the module that name came from. The project says how its tests write one in
` + "`derived.mock_member_detect`" + `: a ` + "`binding`" + ` group, the name doubled, and an optional
` + "`member`" + ` group. The binding is resolved through the file's imports, by the dialect's
` + "`imports`" + ` and ` + "`import_names`" + `. A global or a local is no module's double, and its
stamp covers the member it names. Capture in ` + "`binding`" + ` the imported name alone: in
` + "`spyOn(QueryClient.prototype, 'x')`" + ` it is ` + "`QueryClient`" + `, the ` + "`.prototype`" + ` outside the group — a
dotted binding is no imported name, and the double drops out.

A test layer that holds no code — a visual baseline image, a flow a device runs — has no
double for ` + "`mock-detect-covers-dialect`" + ` to ask about. Take its tag out of the gate:
` + "`exclude_tags: [vr, e2e]`" + ` on the gate in ` + "`gates:`" + ` (a single file: ` + "`no_signal: {<glob>: <why>}`" + `).
A judgment queued before stays in ` + "`anchors judge --pending`" + ` — counted apart — until a full
` + "`anchors check --all`" + ` drops it; ` + "`anchors map build`" + ` runs no gate.

WHEN YOU CHANGE A FUNCTION THAT OTHERS DOUBLE, you own the doubles too:

    anchors stamp --refresh <file you changed>

It lists every double stamped against the previous version — test, line, member, and how
the stamped block changed from HEAD — and updates those stamps. Each double listed
reproduces the OLD contract: adjust it in the same commit — after the refresh the stamp
says the double matches, and you are the one who checked it. If you skip the refresh, the
pre-commit (` + "`check --changed`" + ` of the file) fails on every stale stamp. A member you renamed or removed
is not refreshed: adjust the double, delete its stamp, and run ` + "`anchors stamp`" + `.

The refresh rewrites the tests it lists, and each one then needs its ` + "`updated_at`" + ` bumped:
` + "`anchors touch`" + ` does it for every changed file (a ` + "`@contract`" + ` stamp never covers the header,
so the order of the two does not matter).

## Doubles of a real system: what proves the boundary

A double of a database, an API or a store accepts whatever it is given: a query on an index
that does not exist, a field the API refuses. When the project declares its real systems
(` + "`external_systems:`" + ` in anchors.yaml), a file that calls one also needs a test that ran in a
suite reaching the real system (an integration or live layer) — the unit test is still right,
and still not that proof. A response recorded from the real system says where and when it came
from, on a line of its own: ` + "`@recorded: stripe 2025-09-30.dahlia 2026-10-02`" + ` — when the
project moves to another version of the API, or the recording passes its age, record it again.

A path the code SKIPS while a test runs — an early return under an end-to-end flag, a write
left out under CI — is proven by no test that skips it. When the project declares its bypasses
(` + "`test_bypass:`" + `), a file with one needs a test that ran the skipped path in a suite that
reaches it, or ` + "`@no-bypass-proof: <reason>`" + ` on the bypass saying where it is proven.

## Environment safety (when the test touches external state)

- DISCOVER THE ENVIRONMENT BY IDENTITY, NOT BY NAME. Validate that the resources belong
  to the test environment through an unambiguous mark (tag/attribute), never inferring from the
  name. Fail BEFORE writing if there is ambiguity — so it never runs against production.
- DO NOT EDIT THE ENVIRONMENT FILE BY HAND. Generate it by script, reproducibly.

## Honesty about green (a cultural rule)

Distinguish the suites that run without credentials from those that require an external environment. NEVER
claim "N/N green" without that caveat. "What could pass here passed" is an honest
sentence; "all green" when half of it did not even run is a lie that costs dearly
later. (The project's golden rule holds: absence of proof is not proof of absence.)

## When a mutant survives: three answers, and only one is a test

A surviving mutant is a change to the code the tests did not notice. It is one of three
things, and the ` + "`mutants-concluded`" + ` gate asks each survivor its answer, on its line or the
comment line right above it:

- A TEST IS MISSING — the rule of that line decides the behaviour, and no test proves it.
  Write the test, its title citing the rule; the next run no longer reports the mutant.
- THE MUTATION CHANGES NOTHING OBSERVABLE — ` + "`@equivalent: <why>`" + `.
- NO RULE DECIDES WHAT THE LINE DOES — the code chose, and nobody else did. A test here
  would pin that choice as if it were decided. The spec is to change: open
  ` + "`anchors escalate`" + `, and mark the line ` + "`@spec-gap: <issue>`" + `; the survivor waits (⏸). When the
  rule is written, remove the mark: the cascade asks the scenario, the test and the code.

Before writing the test, ask: does the rule the test will cite decide what the test asserts?
If you cannot point at the sentence that decides it, it is the third case.

### The past: survivors already killed by a test

The map keeps each file's survivors per commit (` + "`mutants_survived`" + ` in anchors.graph.yaml,
and their lines in ` + "`survived_at`" + ` from v0.2.57 on). To audit what was closed before the gate
existed:

1. Walk the map's history (` + "`git log -p -- anchors.graph.yaml`" + `) and find each file whose
   survivors dropped.
2. In the commits of the drop, read the tests that entered or changed, and whether a rule
   of the unit changed with them (the spec's ` + "`rule_revs`" + `). If the project kept its old
   mutation reports, their lines lead straight to the rule's region.
3. For each test that killed survivors with no rule changing, judge: does the rule it cites
   decide what it asserts? Yes — record it: ` + "`anchors review`" + ` with the verdict. No — it is a
   gap: ` + "`anchors escalate`" + `, and the rule is written as in the third case above.

## Visual regression (screens and components)

Every visual unit — a screen, a component — is strongly recommended to have a VISUAL
REGRESSION test for EVERY state its spec registers and EVERY message it catalogs — an error
shows on the screen as its message, the state being the same; a validation leads to a
state, and that state's capture proves it. Which units are visual is the
anchors.yaml's to say: the code layers tagged ` + "`screen`" + ` or ` + "`component`" + `. A state with no visual
value of its own — a transient loading, a state that looks like another — is exempted
where it is declared, with the reason: ` + "`@no-vr: <reason>`" + ` on its heading or its row. An assertion proves what a state shows;
only a capture proves what it LOOKS like, and a style change that breaks a state passes
every assertion. Each state is tied to its proof both ways, and all of it is part of the
unit:

- the state has a VR scenario in the feature, tagged with the project's visual regime and
  the state's code;
- the VR scenario has a VR TEST — a capture flow or a screenshot test — that names
  ` + "`{CODE}-VR-<state>`" + ` (` + "`BUTTN-VR-S01`" + `) in its file name or its text, written out — a name assembled in a
  loop (` + "`` `BUTTN-VR-${state}` ``" + `) is not read, so write one test per state —, and a BASELINE IMAGE
  beside the unit: ` + "`<Unit>.{CODE}-VR-<state>.<ext>`" + `, an optional variant after the state, in
  png, jpg, webp or svg. The name is the project's: a runner that writes
  ` + "`<Unit>-{CODE}-VR-<state>`" + ` (one turns the dot into a hyphen unless the name is handed as an
  array) declares that form in ` + "`derived.vr_baseline: \"{unit}-{code}-VR-{state}\"`" + `;
- the other way round, every VR scenario is of a state the spec registers, and every VR
  test is of a VR scenario the feature declares — a capture that outlived its state is
  removed with it.

The tool is the project's — a browser screenshot assertion, a device flow, a component
story runner; the naming is what lets the gates find it. Regenerate a state's baseline in
the same change that alters the state on purpose, and review the image as you review code:
an unreviewed baseline approves whatever it captured. Declare the baselines as a layer of
the unit (proof, like a test) so a commit made only of them is governed.

A capture's evidence goes stale — ` + "`evidence-fresh`" + ` and ` + "`anchors stale`" + ` say so, and
` + "`anchors test`" + ` runs it again — when:
- the unit's own file or one of its baselines changes;
- something the unit depends on that has NO capture of its own changes — a hook, a store,
  a service, transitively, as the spec's Dependencies and the files' ` + "`dep:`" + ` declare them —,
  because nothing smaller would catch it;
- a component the unit's Parts Used names has a capture that DIVERGED (failed) after this
  capture last ran: the component probably changed the screen's look too.
A component's change by itself stales only the component's capture, not the screens that
use it. ` + "`anchors test --changed`" + ` runs the captures the changed files reach this way.

Four gates ask the four questions: ` + "`vr-states-covered`" + ` (every state has a VR scenario),
` + "`vr-scenarios-tested`" + ` (every VR scenario has a VR test and an image),
` + "`vr-scenarios-of-states`" + ` (every VR scenario is of a state) and ` + "`vr-tests-of-scenarios`" + `
(every VR test is of a scenario). They run on the unit's main CODE file, in a layer tagged
` + "`screen`" + ` or ` + "`component`" + ` (` + "`on: [code]`" + `, ` + "`tags: [screen, component]`" + `), and read the spec, the
feature, the VR tests and the baselines from it: the test and the images need no visual tag.

## Contract tests (APIs)

Every API unit is strongly recommended to have a CONTRACT TEST: one that runs requests
against the API and validates each answer against the project's OpenAPI document — the
one ` + "`anchors docs build`" + ` compiles from the specs, so the test proves the implementation keeps
what the specs promise. Every language has the tool: Schemathesis or Dredd for any stack,
kin-openapi in Go, jest-openapi or openapi-response-validator in JavaScript, openapi-core in
Python, swagger-request-validator with RestAssured in Java. The tool is the project's.

What makes it traceable, and what ` + "`contract-tested`" + ` asks of each API unit:

- the scenario ` + "`{CODE}-CT`" + ` in the unit's feature, tagged with the project's contract regime;
- a test of the unit that names ` + "`{CODE}-CT`" + ` (its case or its file) and LOADS the OpenAPI
  document — a schema copied into the test is a second contract that drifts;
- each refusal of ` + "`Error Responses`" + ` asserted with its status, its error code and its
  message, which an OpenAPI validator does not check by itself.

A contract test's evidence goes stale when the unit's code, its spec or the OpenAPI
document changes — ` + "`evidence-fresh`" + ` says so, and ` + "`anchors test`" + ` runs it again.

## Anti-patterns (refuse them)

- A mock that replicates the target's logic → you tested the mock, not the code.
- Writing and reading through the same low-level path → you tested the library.
- Mocking the whole internal unit → zero coverage where it matters.
- Reading right after writing in an eventual system → intermittent (flaky) test.
- Inferring the environment by name → risk of running against production.
- "All green" without saying what did not run → a dishonest report.
- A boundary proven by one representative, or by a list of forbidden names → the
  neighbour case is still open.

## Project specialization

The concrete framework, the helpers, the folder structure and the PR gates belong to your
project — see the test guide in the 'guide' layer of anchors.yaml. This guide is the
universal doctrine; follow the project's dialect when it exists, and warn if it does not.
`
