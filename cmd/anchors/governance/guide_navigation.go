// @anchors
//   code: GNCGD
//   ref: GVGDG

package governance

// navigationGuide is the ruler for an app's navigation: the screen spec's In and Out
// tables, the flag on each navigation call, and the gates that hold the three together.
// Its examples splice the at sign (flagAt), or this file would carry them as real flags.
const navigationGuide = `# Navigation guide (the screens, where each leads, and by which rule)

## The problem

An app's navigation lives in three places that drift apart without a word: the screen's
spec says where it leads, the code calls navigate, and the screen it arrives at says where it
comes from. A screen the code stopped reaching, a back navigation nobody wrote down, a spec
promising a route the code never takes — each is invisible until someone walks the app.
Anchors ties the three with the same rule the dependency chain follows: the comment flag is
the declaration; the code is the proof.

## The screen's spec: In and Out

A screen is a spec whose header names a screen layer: the layer named 'screen', or any layer
tagged 'screen' in anchors.yaml — an app layer named after its platform is a screen layer by
its tag (mobile-screen: {tags: [code, screen]}). Every screen gate, the states required of
'screen' (required_states) and the navigation page read it so. Its Navigation section has two
tables:

    ## Navigation

    ### In

    | Origin | Action |
    | --- | --- |
    | HomeScreen | tap a goal |

    ### Out

    | Rule | Destination | Action |
    | --- | --- | --- |
    | 'GLDTG-A01' | GoalEditScreen | edit |

- Out: one row per navigation the screen makes, with the rule that triggers it — a code of
  this spec — and the screen it leads to, by name or route. Where several apps of the
  repository share a name, it names the screen of the nearest folder — this app's; the
  screen's code ('BSPRB') names one screen wherever it is.
- In: one row per screen that leads here.
- The headings and columns are read in English, Portuguese or Spanish (Entrada/Saída,
  Origem/Destino, Regra).

## The code: a flag on every call

Every navigation call carries its flag on its line, or the line before — navigate, push,
replace, goBack, reset, popToTop: a back navigation is a navigation too.

    navigation.navigate('GoalEdit') // ` + flagAt + `navigates: GLETG [GLDTG-A01]
    // ` + flagAt + `navigates: HOMEH, GOALG
    navigation.goBack()
    close() // ` + flagAt + `no-nav: closes a modal of this same screen

- '@navigates: <CODE>[, <CODE>...] [<RULE>]' — the screen (or screens, for a back navigation
  that returns to more than one) this call leads to, by its code, and the Out rule it
  answers.
- '` + flagAt + `no-nav: <reason>' — this call is no screen edge.
- '@dormant: <reason>' after a flag — a call the code keeps for a feature not turned on yet.
  It annotates the call and is no edge: no screen that renders the component inherits it,
  until the marker goes with the feature.
    navigation.navigate('Paywall') // ` + flagAt + `navigates: PAWAP [AGOCC-B03] ` + flagAt + `dormant: plan mode is off
- In code no screen specifies — a route file, a navigator that renders the screens and
  holds their calls — a flag counts for the screen whose rule it names: '<RULE>' says where
  the move leaves from. With no rule there, the call is nobody's.
    onBuy: () => navigation.navigate('payment') // ` + flagAt + `navigates: PYMNT [CARTS-B04]
- A screen's code is its own files and the files they import, transitively, up to another
  screen's: a component's call counts for every screen that renders it. From a file imported
  by name, only the calls inside the declarations of the names imported count — a hook
  imported from the app's router does not bring every route —, when the dialect says which
  names an import brings ('import_names') and where a declaration starts ('declarations',
  or 'definition' at the top of the file). Without them, the file imported counts whole.
- 'anchors check --fix' writes the flag on every call whose route names one screen; a back
  navigation, whose target the code does not say, is the author's to write.

## The gates

- 'nav-annotated' — every navigation call carries a flag or a waiver, and a flag on a call
  whose route names a screen names that screen;
- 'nav-matches-spec' — every Out row is answered by a flag in the screen's code, and every
  flag by an Out row;
- 'nav-symmetric' — every Out of one screen is an In of the other, and every In an Out;
- 'nav-reachable' — every screen is reached from an entry route along the edges.

## The project declares

    dialect:
      navigation_call: '<pattern with a (?P<route>…) group>'   # the family's when omitted
    navigation:
      entry: [Home]                                            # the roots of reachability
      entry_layers: [site-page]                                # layers whose pages open by their address

A repository with several apps has several kinds of root. An app opens on its entry routes; a
site's page opens by its URL, and no navigation of the app reaches it. Name the layer of such
pages in 'entry_layers': each of its screens is a root, and what it leads to is reached from it.
With neither declared, 'nav-reachable' is pending: there is nothing to reach from.

## Seeing it

- 'anchors map nav [screen]' prints every edge, or one screen's.
- '{{ with navigation }}' in a template under 'doct/' draws the map as a Mermaid flowchart —
  an entry as a stadium, a screen no entry reaches dashed, each edge labelled with its rule;
  'anchors docs init' seeds 'navigation.md.tmpl' when the project has screens.
`
