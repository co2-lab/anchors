<!-- @anchors
  code: NCGNV
  layer: gate
-->

# NavigationChain — every navigation flagged with the screen it leads to, and the screens' tables confronted with it

> **Code**: `NCGNV`

## Overview

A screen spec declares its route and its navigation tables, and nothing tied its Out table
to the navigation calls of its code, nor one screen's Out to the other's In: a screen could
lead where its spec did not say, with every gate green, and the app had no navigation map.
This unit confronts the navigation flags the agent writes beside each call with the code and
with the specs:

- `nav-annotated` — every navigation call, back and reset included, carries the navigation
  flag naming the screen it leads to, or a waiver with its reason;
- `nav-matches-spec` — a screen's Out table and its code's flags name the same screens;
- `nav-symmetric` — a screen's Out leads to another exactly when that one's In comes from it;
- `nav-reachable` — every screen is reachable from the app's entry routes.

A call is read by the project's pattern — the dialect's `navigation_call`, its destination in
the group `route`; no family gives it by itself —, a screen by its spec's stem and its declared
route.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the confronted node | a code file (nav-annotated), a screen spec (the others) | any other node | this unit, which skips it |
| the navigation pattern | the dialect's `navigation_call` | a dialect with none, whatever its family | this unit: pending, naming the field |
| the entry routes | `navigation.entry` | none declared | this unit: nav-reachable pending |

## Effects

| Effect | Description |
| --- | --- |
| `NCGNV-B01` | `nav-annotated` fails naming each navigation call with no flag on its line or alone on the line above, by line and destination, and each flag whose screens do not include the one its route leads to; a waived call, a back navigation and a route no screen declares are not charged for the screen. Each failure of the chain points at `anchors guide navigation`. (`checkNavAnnotated`, `NavCall`, `navCallsOf`) |
| `NCGNV-B02` | `nav-matches-spec` fails naming each Out row no flag of the screen's code answers, each Out row that names no screen of the app, and each flag the Out table does not declare; a spec that is no screen is skipped. (`checkNavMatchesSpec`, `Screen`, `NavRow`) |
| `NCGNV-B03` | `nav-symmetric` fails naming each Out whose destination's In does not come from the screen, and each In whose origin's Out does not lead to it. (`checkNavSymmetric`) |
| `NCGNV-B04` | `nav-reachable` fails a screen no path reaches from the entry routes — through the Out tables and the code's navigation flags (`NavEdges`) —, and is pending with no entry declared. (`checkNavReachable`) |
| `NCGNV-B05` | The fixer writes the navigation flag of each unflagged call whose route names one screen of the app, and leaves a back navigation and a dynamic route to the author. (`fixNavFlags`) |
| `NCGNV-B06` | On a line ending in a JSX tag — where text after `>` is rendered — the fixer writes the flag as a block comment right after the navigation call's closing parenthesis, inside its expression, and the flag is read there; a call whose end it cannot find is left to the author. Elsewhere the flag is appended to the line. (`navCallEnd`) |
| `NCGNV-B07` | A screen navigates from its own files and from every file they reach along the dependency chain — the components it renders, transitively —, stopping at a file another screen specifies: a navigation call flagged in a component counts for each screen that renders it, in `nav-matches-spec`, `nav-reachable` and the navigation edges. (`screenFiles`) |
| `NCGNV-B08` | A dormant navigation — its flag carrying `@dormant` and a reason — annotates its call and is no edge: no screen that renders the component leads anywhere by it, in `nav-matches-spec`, `nav-reachable` and the map, until the marker is removed. |
| `NCGNV-B09` | A screen name or route several screens share — two apps of one repository, each with its Profile — names the one nearest the file that cites it, the screen sharing the longest folder with it; a screen's code in a Destination names that screen wherever it is; an entry route names every screen it fits, each app entering at its own. (`screenNamed`, `screensNamed`) |
| `NCGNV-B10` | In a file reached along the chain by imports that name their symbols (the dialect's `import_names`), only the navigation inside the declarations of those symbols counts — from where a declaration starts (`declarations`, or `definition` at the top of the file) to the line before the next —, and the chain goes on from it only through the imports those declarations use. A file imported whole — by a default it does not declare, a namespace, a dependency no import statement names — counts whole, as before. (`flaggedTargets`, `screenFiles`, `declaredSpans`) |
| `NCGNV-B11` | Each screen of a layer `navigation.entry_layers` names is a root of reachability as an entry route is — a site's page, opened by its URL, is not measured by an app's entry routes —, and the screens it leads to are reached from it. With entry layers and no entry route, `nav-reachable` measures from those alone. A name in `entry_layers` that is no layer of `layers:` makes the configuration not load. (`reachableScreens`, `validateNavigation`) |
| `NCGNV-B12` | A navigation flag in code no screen specifies — a route file, a navigator — that names the rule it realizes (`@navigates: CODE [UNIT-B04]`) is a move of the screen whose rule it is, in the app's navigation (`NavEdges`: `nav-reachable`, the product flows); one with no rule there, or a rule of no screen, is nobody's. (`ruledFlags`) |

## Errors

none — an unreadable spec or file is skipped by the index it belongs to, and a pattern that does not compile reads no call; neither is a failure of this unit.
