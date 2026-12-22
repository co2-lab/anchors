---
title: "Traceability & Identity Codes"
description: "How identity codes like LGNOI-B01 connect specs, features, tests, and code into an unbroken chain of custody."
---

How do you prove that line 142 of `invoice_service.go` exists to satisfy Requirement 3.2 of the billing specification?

In traditional software development, this connection exists only in git commit messages, PR descriptions, or developers' heads. Over time, as code is refactored, the link vanishes.

Anchors establishes **deterministic traceability** through **Identity Codes**.

---

## 1. The Anatomy of an Identity Code

Every unit gets a short code, and every rule, scenario and revision of the unit is numbered from it:

```
            LGNOI  -  B  01
              │       │   │
              │       │   └── the rule's number: two digits up to 99, three from 100 (01 … 999)
              │       └────── the rule's letter: its category (B behaviour, E error, I invariant…)
              └────────────── the unit's code: what `anchors code Login` gives for the unit's name
```

- **The unit's code** has the length the project declares (`code_lengths`, 5 by default) and is the one the generator gives for the unit's name: `anchors code <name>`. A code chosen by hand says why in its header, `@code-chosen: <why>`. The suggestion is reserved for 7 days, in every worktree of the repository, so two agents asking at once get different codes; `--dry-run` suggests without reserving, and `anchors code release <CODE>` drops a reservation that will not be used.
- **The letter** is the rule's category, from the vocabulary the project declares (`rule_types`); with none, the canonical letters are `S R V A X B N M D E I Q W G P F J`. The [`rule-types`](/docs/gates/rule-types/) gate refuses a letter outside it.
- **The number** is two digits up to 99 and three from 100: `LGNOI-B01` … `LGNOI-B999`. `LGNOI-B1` and `LGNOI-B001` are no codes, and no gate would read them.
- **A scenario** of a rule is `LGNOI-B01`, or `LGNOI-B01#02` when the rule has several. **A revision** is `LGNOI-R0001`.

The [`code-conforms`](/docs/gates/code-conforms/) gate confronts every code with these rules, and bars by default. `anchors code fix --dry` lists every code off them with the one that replaces it; without `--dry` it rewrites them across the project.

---

## 2. Connecting the Four Pieces with Identity Codes

The same code follows the rule through every piece of the unit:

```
1. IN THE SPEC (login.spec.md) — the rule is defined under its own unit's code
   | `LGNOI-B01` | three wrong passwords in a row lock the account |

2. IN THE FEATURE (login.feature) — the scenario's tag
   @LGNOI-B01
   Scenario: Three wrong passwords lock the account

3. IN THE TEST (login_test.go) — the test's title
   t.Run("LGNOI-B01: three wrong passwords lock the account", func(t *testing.T) { … })

4. IN THE CODE (login.go) — optionally, the region that realizes it
   // #region LGNOI-B01
   …
   // #endregion LGNOI-B01
```

Rename `login.go` or move the test to another folder, and the chain holds: the gates follow the code, not the path.

---

## 3. How Gates Verify Traceability

- [`spec-feature-match`](/docs/gates/spec-feature-match/): every rule the spec defines has a scenario in the feature.
- [`feature-test-match`](/docs/gates/feature-test-match/): every scenario of the feature is implemented by a test whose title carries its code.
- [`scenario-coverage`](/docs/gates/scenario-coverage/): every rule is proven by an execution that was ingested.
- [`code-conforms`](/docs/gates/code-conforms/): every code follows the rules above.

If someone deletes the test or changes the rule without updating the other pieces, the gates say which piece is missing.

---

## 4. Related Concepts

- [The Unit](/docs/concepts/unit/): The bundle united by identity codes.
- [Gates & Verdicts](/docs/concepts/gates-and-verdicts/): How gates validate codes automatically.
