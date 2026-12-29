<!-- anchors:generated from doct/behavior.md.tmpl — inputs:0b9d310f5bea7492 — DO NOT EDIT: run `anchors docs build` -->


# Behavior

Every scenario of the system. Each one leads to the unit that defines it.

A scenario describes what the system does in a situation — it comes from the feature, and it
is what the test proves.

## apoio

- [A card needs every configured label and the asked state](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B01`

- [The owner is the last ownership comment](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B02`

- [An escalated card goes only to whoever decides the product](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B03`

- [The agent resumes its own work under way](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B04`

- [A unit's card is found by the code in its title](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B05`

- [An open Anchors card is returned by number](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B06`

- [Board queries do not name the repository, other calls do](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B07`

- [Asking for work dispatches the claim pipeline](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B08`

- [Empty labels are refused](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E01`

- [A repository that is not owner/name is refused](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E02`

- [An empty code is refused](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E03`

- [A code no title holds is refused](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E04`

- [An ambiguous code is refused naming every card](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E05`

- [A closed card or a non-Anchors issue is refused by number](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E06`

- [An empty comment is refused](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-E07`

- [An agent may ask for a card, and the pipeline still decides](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B09`

- [A strict ask never becomes a plain claim](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B10`

- [A strict claim's refusal is read from its log](layers/apoio.md#brcrb--boardcards--reading-the-repositorys-board-where-the-work-queue-lives-in-github-mode) `BRCRB-B11`

- [Another agent's pending run does not count](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B01`

- [No dispatch while the agent's run is pending](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B02`

- [An older finished run is not the answer](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B03`

- [The card is returned as soon as it arrives](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B04`

- [A finished run ends the wait after one more look](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B05`

- [A cancelled run is asked again, bounded](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B06`

- [The wait is bounded and does not dispatch twice](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-B07`

- [An unreadable run list fails before dispatching](layers/apoio.md#clwtc--claimwait--asking-the-claim-pipeline-for-a-card-and-waiting-bounded-for-the-answer) `CLWTC-E01`

- [gh gets no input](layers/apoio.md#ghrng--ghrunner--running-gh-for-the-board-so-that-a-failure-names-its-cause-and-never-waits-for-input) `GHRNG-B01`

- [Exit code 4 is explained as not authenticated](layers/apoio.md#ghrng--ghrunner--running-gh-for-the-board-so-that-a-failure-names-its-cause-and-never-waits-for-input) `GHRNG-B02`

- [Other failures get no authentication hint](layers/apoio.md#ghrng--ghrunner--running-gh-for-the-board-so-that-a-failure-names-its-cause-and-never-waits-for-input) `GHRNG-B03`

- [The markers a message writes](layers/apoio.md#dclra--declare--what-the-agent-declares-because-nothing-can-deduce-it) `DCLRA-B01`

- [Markers that would not do what they say](layers/apoio.md#dclra--declare--what-the-agent-declares-because-nothing-can-deduce-it) `DCLRA-B02`

- [A message declares a unit's spec follows its code](layers/apoio.md#dclra--declare--what-the-agent-declares-because-nothing-can-deduce-it) `DCLRA-B03`

- [Marks, one file each, the newest is the state](layers/apoio.md#dclra--declare--what-the-agent-declares-because-nothing-can-deduce-it) `DCLRA-B04`

- [A mark file that does not read fails](layers/apoio.md#dclra--declare--what-the-agent-declares-because-nothing-can-deduce-it) `DCLRA-E01`

- [A heading's anchor follows the GitHub convention and keeps accents](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B01`

- [A rule's link points at the rule on a small layer and at its unit on a big one](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B02`

- [A scenario's link falls back to the unit, then to the bare page, on a big layer](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B03`

- [A selection's size counts units, rules, lines and scenarios, and is remembered per selection](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B04`

- [A selection that matches no spec has size zero and is not big](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B05`

- [Arrows between layers aggregate dependency edges between specs and carry their count](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B06`

- [The arrows are ordered by source layer then target layer](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B07`

- [A diagram node identifier has only ASCII letters, digits and underscores](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B08`

- [Every generated link resolves on a small layer and on a big one](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-I01`

- [The bigness asked by a template has no threshold of its own](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-X01`

- [A layer's page is in the folder of its template, or the project language's folder](layers/apoio.md#dclnd--doclinks--the-anchors-links-sizes-and-layer-arrows-the-documentation-templates-are-given) `DCLND-B09`

- [A container carries the specs of the layers it declares, in layer then code order](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-B01`

- [An external container gets no level 3](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-B02`

- [A layer no container declares is named as orphan](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-B03`

- [No configuration means no containers and no orphans](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-B04`

- [Every spec layer is held by a container or named orphan](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-I01`

- [The containers are only the declared ones](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-X01`

- [In spec mode the containers come from the architecture specs, and the Structurizr DSL is drawn from them](layers/apoio.md#c4cnc--c4containers--the-declared-containers-each-with-the-units-that-run-in-it-for-the-architecture-page) `C4CNC-B05`

- [The spec's content enters the compiled page](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B01`

- [The compiled page opens with the generated marker, its template path and a stamp](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B02`

- [A handwritten page is never overwritten](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B03`

- [A dry run writes nothing](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B04`

- [A template in a subfolder is compiled](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B05`

- [The layer comes from the spec's header](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B06`

- [Only layers that have specs are offered](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B07`

- [A section runs to the next heading of its own level](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B08`

- [A spec is split into its separate rules](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B09`

- [A rule's title drops the HTML comment on its heading](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B10`

- [A missing page or a page with a different stamp is stale](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B11`

- [Editing the template makes its page stale](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B12`

- [The header's date is not part of the stamp](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B13`

- [A handwritten page is never reported stale](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B14`

- [The specs no template reaches are uncovered](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B15`

- [Generated and handwritten markers are recognised](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B16`

- [A page with the unhashed marker is stale only when its body differs](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B17`

- [Right after a build nothing is stale](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-I01`

- [Asking for stale pages writes nothing](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-X01`

- [A spec file the map does not list is not loaded](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-X02`

- [A wrong selection filter fails with a message that helps fix it](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-E01`

- [A failing selection fails the build without writing the page](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-E02`

- [A broken template fails the build](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-E03`

- [A spec in the map but not on disk fails the compiler](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-E04`

- [A project without templates fails the build and has nothing stale or uncovered](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-E05`

- [Asking one spec by an unknown code fails](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-E06`

- [A layer with files and no spec is said, not an error](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B18`

- [The compiler reads through its source](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B19`

- [A compiler with a source compiles the templates it holds](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B20`

- [The pages out of date, compiled without writing](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B21`

- [A section asked by its title in one language is found under another](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B22`

- [The rules are read in the three catalogued forms, the spec's own codes at their first definition](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B23`

- [A page whose template is gone goes with it](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B24`

- [A compiled page whose @anchors header opens it is still compiled, and keeps its header](layers/apoio.md#dtcdc--doctemplatecompiler--compiles-documentation-pages-from-templates-that-reference-the-specs-content) `DTCDC-B25`

- [Every known kind has a title, items to cover and a trap](layers/apoio.md#dcknd--dockinds--what-each-kind-of-project-documentation-must-answer-told-to-the-agent-that-writes-it) `DCKND-B01`

- [The kind is found ignoring case and surrounding spaces](layers/apoio.md#dcknd--dockinds--what-each-kind-of-project-documentation-must-answer-told-to-the-agent-that-writes-it) `DCKND-B02`

- [An unknown kind gets a minimal instruction titled by the kind or the path](layers/apoio.md#dcknd--dockinds--what-each-kind-of-project-documentation-must-answer-told-to-the-agent-that-writes-it) `DCKND-B03`

- [The duty text lists title and path, why, items and trap in order](layers/apoio.md#dcknd--dockinds--what-each-kind-of-project-documentation-must-answer-told-to-the-agent-that-writes-it) `DCKND-B04`

- [The known kinds and the instructions are the same set](layers/apoio.md#dcknd--dockinds--what-each-kind-of-project-documentation-must-answer-told-to-the-agent-that-writes-it) `DCKND-I01`

- [No documentation kind is refused](layers/apoio.md#dcknd--dockinds--what-each-kind-of-project-documentation-must-answer-told-to-the-agent-that-writes-it) `DCKND-X01`

- [Either measure passing its cut-off makes the selection big](layers/apoio.md#dcoxx--doclayout--the-one-decision-of-whether-a-documentation-page-shows-everything-or-summarizes) `DCOXX-B01`

- [The default cut-off is 20 units or 2000 lines](layers/apoio.md#dcoxx--doclayout--the-one-decision-of-whether-a-documentation-page-shows-everything-or-summarizes) `DCOXX-B02`

- [The summary sentence exists only for a big selection and names its numbers](layers/apoio.md#dcoxx--doclayout--the-one-decision-of-whether-a-documentation-page-shows-everything-or-summarizes) `DCOXX-B03`

- [A selection exactly at the limit is not big](layers/apoio.md#dcoxx--doclayout--the-one-decision-of-whether-a-documentation-page-shows-everything-or-summarizes) `DCOXX-I01`

- [The layout never splits a layer into pages](layers/apoio.md#dcoxx--doclayout--the-one-decision-of-whether-a-documentation-page-shows-everything-or-summarizes) `DCOXX-X01`

- [The three fixed templates each have a name, a body and what they answer](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B01`

- [A layer's page template is named after the layer](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B02`

- [Init writes the fixed templates and one page per layer, each opening with its purpose](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B03`

- [An edited template is kept unless forced](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B04`

- [The small layer page carries each scenario under its own heading, and the index links it](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B10`

- [The big layer page summarizes each unit without scenario steps](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B06`

- [The architecture page follows the C4 model](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B07`

- [No container declared is said on the architecture page](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B08`

- [The skeleton init writes compiles](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-I01`

- [Init writes no compiled page](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-X01`

- [A templates folder that cannot be created stops init with the error](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-E01`

- [The templates are named and written in the project's language](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B09`

- [A project with API units gets the OpenAPI template](layers/apoio.md#dcscd--docscaffolds--the-starting-templates-anchors-docs-init-proposes-one-page-per-question-and-per-layer) `DCSCD-B05`

- [Scenarios and outlines open in any dialect, and an examples table does not](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-B01`

- [The first code-shaped tag is the code and the others are tags](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-B02`

- [The body is the scenario's non-blank lines until the next scenario](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-B03`

- [A Background heading after a scenario does not leak into it](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-B04`

- [The feature is found by the map edge, in either direction, not by name](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-B05`

- [The scenarios of a selection follow the spec selection and its errors](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-B06`

- [Every scenario read carries its spec's code](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-I01`

- [The body is kept verbatim](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-X01`

- [A linked feature missing on disk contributes no scenario and no error](layers/apoio.md#gsrgh--gherkinscenarioreader--the-scenarios-of-a-units-feature-with-their-steps-for-the-documentation) `GSRGH-E01`

- [The three house styles say the same thing](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-B01`

- [The operand loses one layer of quotes](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-B02`

- [The absent and present cases compare against nothing, in any language](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-B03`

- [The longest operator wins](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-B04`

- [Only absent and present need no operand](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-B05`

- [Service-dependent operators and prose are refused](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-X01`

- [An empty condition is refused](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-E01`

- [An operator without an operand is refused](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-E02`

- [A loose word is refused with the accepted forms](layers/apoio.md#flgrf--flaggrammar--the-fixed-grammar-of-a-feature-flag-scenarios-condition) `FLGRF-E03`

- [The G rows of the table are the scenarios](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B01`

- [The flag's code and name](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B02`

- [Each scenario records its line](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B03`

- [A refused condition becomes a finding](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B04`

- [The flag says whether it declares the absent case](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B05`

- [Flags load in a stable order, and none without a folder](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B06`

- [Scenarios are indexed by code](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-B07`

- [A flags folder or flag file that cannot be read is an error](layers/apoio.md#flprf--flagparse--reading-a-projects-flag-files-and-the-scenarios-their-values-open) `FLPRF-E02`

- [Actions then flows are read in a stable order, and no flows give no graph](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B01`

- [Every coded heading is a state of its file](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B02`

- [Exits belong to the state above them](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B03`

- [A line with two codes routes a result](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B04`

- [Terminal is declared, not inferred](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B05`

- [The piece a step fits is read in any language](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B06`

- [A suggested reaction is recorded as a suggestion](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B07`

- [A routed result keeps the prose around its two codes as its condition](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B08`

- [A flows folder, actions folder or flow file that cannot be read is an error](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-E01`

- [The project's flows replace Anchors' by code and add to them](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B09`

- [A step's slot is read from its section](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B10`

- [The project's flows before the plan fill the slot in order](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B11`

- [The flows the binary carries have no dangling link, unreachable step or end leading nowhere](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B12`

- [The process flows at the old place are listed and moved to process/](layers/apoio.md#flblf--flowbuild--assembling-the-work-flow-graph-from-the-projects-flow-and-action-files) `FLBLF-B13`

- [The document names its protocol, fingerprint and process](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B01`

- [Flows and actions carry where they came from](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B02`

- [A step says what it fits and where each exit goes](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B03`

- [A command maps to the steps that fit its action](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B04`

- [The document of one step says when it is stuck](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B05`

- [The fingerprint follows the definition](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B06`

- [The schema in protocols names every field the document writes](layers/apoio.md#fldcf--flowdocument--the-flows-as-a-contract-anchorsprocessv1) `FLDCF-B07`

- [From a state, only its declared exits](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B01`

- [A state is found by its code](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B02`

- [A result is a code whose letter is O](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B05`

- [States keep the file's order and flows are listed once](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B03`

- [The entry is the first declared step, never a result](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B04`

- [An action's title is its file name](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B06`

- [A step nobody arrives at is unreachable](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B07`

- [A result no flow routes is unhandled](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B08`

- [An exit to a state that does not exist is dangling](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B09`

- [A project without flows answers nothing to every question](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-X01`

- [A code names a flow when a flow file's steps carry it](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B10`

- [A step fitting a flow must lead each of the flow's ends onward](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B11`

- [A slot code that names no flow is unknown](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B12`

- [The end of a fitted flow returns where it was fitted](layers/apoio.md#flmdf--flowmodel--the-questions-a-work-flow-graph-answers-what-comes-next-and-what-is-broken) `FLMDF-B13`

- [The supported languages and the default](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B01`

- [An empty language is the default](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B02`

- [Messages come out in the current language with their arguments](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B03`

- [A key missing in the current language falls back to English](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B04`

- [A key missing everywhere resolves to itself](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B05`

- [A key's values across languages come back once each](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B06`

- [A key resolves in a given language without changing the current one](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B07`

- [A written title gives back its key and language](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-B08`

- [Every language has a catalog with the same keys](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-I01`

- [An unsupported language is refused with the options](layers/apoio.md#incta--i18ncatalog--every-message-a-person-reads-in-the-projects-language-with-a-fallback-that-never-goes-blank) `INCTA-E01`

- [The journal lives in git's common folder, or in the user's cache](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B01`

- [A run is opened with its command, session and parent](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B02`

- [Findings sum per gate, waivers are kept by name](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B03`

- [Ending a run writes it with its result](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B04`

- [The journal keeps the newest runs and none too old](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B05`

- [Reading after a cursor](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B06`

- [Opening keeps only the project's files and the command's steps](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B07`

- [The schemas name every field written](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-B08`

- [A journal that cannot be written costs the command nothing](layers/apoio.md#jrnla--journal--one-event-for-each-command-run-kept-outside-the-tree) `JRNLA-E01`

- [Without a declared log path nothing is scanned](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B01`

- [The format does not matter](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B02`

- [Look-alikes of a code are not captured](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B03`

- [An undeclared failure is reported apart](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B04`

- [The delimiter removes the ambiguity](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B05`

- [The alias only serves lines that carry no code](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B06`

- [Each occurrence records its time window](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B07`

- [Occurrences are sorted by rule](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B08`

- [A spec's failure rules are listed in every form](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-B09`

- [An invalid alias or timestamp pattern fails the scan](layers/apoio.md#lgscl--logscan--finding-the-occurrences-of-declared-failures-in-the-projects-logs) `LGSCL-E01`

- [An argument resolves to a file, a rule, a unit or nothing](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B01`

- [A unit holds its pieces, rules, citers and open findings](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B02`

- [A rule's places are its spec line, tagged scenarios and tests](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B03`

- [A rule's proof says how it stands](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B04`

- [A rule is answered with its citers](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B05`

- [A citation is a whole word](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B06`

- [A name is defined once and used elsewhere, outside comments](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B07`

- [An unreadable file is left out](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-E01`

- [The rules and judge views give each rule alone, cut short or with its tests' bodies](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B08`

- [A unit shows the reasons kept on its files, stale when the file changed since](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B09`

- [A unit's rules are read without who cites them](layers/apoio.md#lkpou--lookup--where-a-code-lives-who-uses-a-name-what-a-unit-holds) `LKPOU-B10`

- [The renames of the steps crossed](layers/apoio.md#lttrs--codeletters--rewriting-the-letter-of-the-codes-of-one-kind-of-unit) `LTTRS-B01`

- [A phase, a step and a result get their new letters](layers/apoio.md#lttrs--codeletters--rewriting-the-letter-of-the-codes-of-one-kind-of-unit) `LTTRS-B02`

- [Every other code stays](layers/apoio.md#lttrs--codeletters--rewriting-the-letter-of-the-codes-of-one-kind-of-unit) `LTTRS-B03`

- [The rewrite says what it replaced](layers/apoio.md#lttrs--codeletters--rewriting-the-letter-of-the-codes-of-one-kind-of-unit) `LTTRS-B04`

- [Rewriting twice changes nothing more](layers/apoio.md#lttrs--codeletters--rewriting-the-letter-of-the-codes-of-one-kind-of-unit) `LTTRS-B05`

- [The format is the top-level version line, and its absence means format 1](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B01`

- [A file already at the target is left untouched](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B02`

- [Old map keys are renamed where they are keys and keep their values](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B03`

- [Each rename applies only to its own file](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B04`

- [A value is renamed only under its key and when it matches whole](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B05`

- [Steps are applied in order, each on the result of the previous](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B06`

- [The version is raised even when nothing else changes](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B07`

- [A map or a configuration without a version gets one after its comment header](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B08`

- [The result counts each rename by its old form](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B09`

- [A dry run reports without writing](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B10`

- [A version line with a trailing comment is read and raised keeping the comment](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B11`

- [Migrating twice changes nothing the second time](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-I01`

- [A file the YAML parser would refuse is still migrated](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-X01`

- [A missing file is an error and nothing is written](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-E01`

- [A version that is not a number is an error and nothing is written](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-E02`

- [A hole in the chain leaves the file untouched](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-E03`

- [A CRLF file is read and migrated as it is](layers/apoio.md#mgflm--migratefile--takes-one-project-file-from-its-declared-format-to-the-current-one-renaming-only-what-is-a-key) `MGFLM-B12`

- [Format 2 renames the Portuguese keys in their own files](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-B01`

- [Format 2 renames the Portuguese gate names wherever they are stored](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-B02`

- [Format 3 renames the eight remaining gate names in the configuration](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-B03`

- [Format 5 renames code letters, not keys](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-B05`

- [Format 4 renames the four keys that lied about what they hold](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-B04`

- [The chain from format 1 to the current format has no hole](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-I01`

- [A key renamed by two formats ends under its latest name](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-I02`

- [Format 3 leaves the map's gate and the configuration's id alone](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-X01`

- [Format 4 renames nothing in the map](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-X02`

- [Format 6 renames the triad to the unit](layers/apoio.md#mgstm--migrationsteps--the-registered-steps-one-per-format-take-any-project-from-format-1-to-the-current-format) `MGSTM-B06`

- [Steps registered out of order are kept sorted](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-B01`

- [The steps between two formats come in ascending order](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-B02`

- [A file already at the target needs no step](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-B03`

- [A step may rename code letters by kind](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-B05`

- [A key some step renames is reported as renamed](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-B04`

- [The listed steps are a copy of the registry](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-I01`

- [Only the steps inside the interval are returned](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-X01`

- [A hole in the chain is an error naming the missing format](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-E01`

- [A target beyond the last step is an error naming the first missing format](layers/apoio.md#mscmg--migrationstepchain--one-step-per-format-version-chained-in-order-and-a-hole-in-the-chain-is-an-error) `MSCMG-E02`

- [Each family has an example of the lexicon, never applied by itself](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B01`

- [The family name is matched ignoring case](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B02`

- [An unknown family has no example, and the known ones are listed in order](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B03`

- [Every family's example carries the two naming conventions](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B04`

- [The set-promise verb is recognised after a provider prefix and never inside a word](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B05`

- [The set-slice convention is a query verb opening the name, followed by a slice word](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B06`

- [Every pattern a family or a naming default brings compiles](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-I01`

- [No family brings a collection query, which is the project's to declare](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-X01`

- [The Go family recognises both shapes of error handling](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B07`

- [The Go and TS families say how a test is written](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B08`

- [The TS family recognises catch with or without its binding](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B09`

- [The families say what an assertion is, and a project may declare only its own](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B10`

- [The families say how code defines a name](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B11`

- [The Go family sees an error in a field and a sentinel error](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B12`

- [Each family reads environment variables its own way](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B13`

- [A family knows its fallible patterns and does not impose them on a project that declared none](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B14`

- [The OCaml family reads OCaml](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B15`

- [A family's fallible patterns say when a call propagates](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B16`

- [The ts family has an example of the test handle patterns, never applied by itself](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B17`

- [The chain patterns are the dialect's, and a family gives none by itself](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B18`

- [The families have an example of the chain patterns](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B19`

- [The families' examples of the mock shapes and the route pattern](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B20`

- [The exposed patterns read a handle whose head is the caller's](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B21`

- [The generic file names are the project's](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B22`

- [The ts example reads a types-only import written any of three ways](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B23`

- [The ts family has an example of a navigation call](layers/apoio.md#ldlxc--oldlexicon--what-the-binary-before-format-8-knew-of-each-language) `LDLXC-B24`

- [A path reads the project's file, and a URL the external file](layers/apoio.md#ptrfs--pathref--the-file-a-path-of-anchorsyaml-names-in-the-project-or-at-a-url) `PTRFS-B01`

- [{{branch}} reads the current branch's mirror, and the default when the mirror does not exist](layers/apoio.md#ptrfs--pathref--the-file-a-path-of-anchorsyaml-names-in-the-project-or-at-a-url) `PTRFS-B02`

- [With the server unreachable, the last copy kept answers](layers/apoio.md#ptrfs--pathref--the-file-a-path-of-anchorsyaml-names-in-the-project-or-at-a-url) `PTRFS-B03`

- [A URL that answers nothing, with or without the default, or unreachable with no copy, fails naming what was tried](layers/apoio.md#ptrfs--pathref--the-file-a-path-of-anchorsyaml-names-in-the-project-or-at-a-url) `PTRFS-E01`

- [Files fall into their units, or outside the map](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B01`

- [The map is behind on a file that changed](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B02`

- [What the last check said of a unit](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B03`

- [A spec committed after its code](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B04`

- [The step of the newest run on the files](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B05`

- [The schema names every field a position writes](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B06`

- [A missing map or missing commit dates leave their part out](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-E01`

- [Where the work in a worktree was](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B07`

- [Where a result takes the work](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B08`

- [Marks, and a spec after its code declared](layers/apoio.md#pstna--position--where-the-work-on-some-files-stands-now-computed) `PSTNA-B09`

- [Every known role presents itself](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B01`

- [Only the product owner and the architect decide the product](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B02`

- [The structure is the architect's](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B03`

- [QA, reviewers and dev execute and do not decide](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B04`

- [Each reviewing role has its own lens](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B05`

- [Typed roles are recognised by name and abbreviation](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B06`

- [A role lists its capabilities in alphabetical order](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-B07`

- [An unknown role can do nothing](layers/apoio.md#agrlg--agentroles--who-is-who-in-a-project-and-the-capabilities-each-role-carries) `AGRLG-X01`

- [The settings live in the local state folder](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B01`

- [A missing settings file is not an error](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B02`

- [The legacy field has three states](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B03`

- [The legacy yes grants only the product decision](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B04`

- [A declared role wins over the legacy field](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B05`

- [What is saved is what is loaded](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B06`

- [The saved file explains itself](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B07`

- [Typed answers are read in both languages](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B08`

- [The description names the role or asks for one](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-B09`

- [A settings file that is not YAML fails naming it](layers/apoio.md#ussts--usersettings--the-agents-local-settings-the-declared-role-kept-out-of-git) `USSTS-E01`

- [Every form someone would try turns telemetry off](layers/apoio.md#tlcnt--telemetryconfig--the-opt-out-is-easy-to-find-easy-to-get-right-and-the-environment-overrides-the-file) `TLCNT-B01`

- [With nothing declared telemetry is on](layers/apoio.md#tlcnt--telemetryconfig--the-opt-out-is-easy-to-find-easy-to-get-right-and-the-environment-overrides-the-file) `TLCNT-B02`

- [The environment overrides the file in both directions](layers/apoio.md#tlcnt--telemetryconfig--the-opt-out-is-easy-to-find-easy-to-get-right-and-the-environment-overrides-the-file) `TLCNT-B03`

- [Without the environment the file decides](layers/apoio.md#tlcnt--telemetryconfig--the-opt-out-is-easy-to-find-easy-to-get-right-and-the-environment-overrides-the-file) `TLCNT-B04`

- [A value means the same in the environment and in the file](layers/apoio.md#tlcnt--telemetryconfig--the-opt-out-is-easy-to-find-easy-to-get-right-and-the-environment-overrides-the-file) `TLCNT-I01`

- [A word outside the closed list keeps telemetry on](layers/apoio.md#tlcnt--telemetryconfig--the-opt-out-is-easy-to-find-easy-to-get-right-and-the-environment-overrides-the-file) `TLCNT-X01`

- [A new event keeps its name and attributes](layers/apoio.md#tlevt--telemetryevent--a-decision-event-has-a-name-from-a-closed-vocabulary-a-caller-stamped-instant-and-attributes) `TLEVT-B01`

- [An event without attributes carries an empty set](layers/apoio.md#tlevt--telemetryevent--a-decision-event-has-a-name-from-a-closed-vocabulary-a-caller-stamped-instant-and-attributes) `TLEVT-B02`

- [The instant comes from the caller's clock](layers/apoio.md#tlevt--telemetryevent--a-decision-event-has-a-name-from-a-closed-vocabulary-a-caller-stamped-instant-and-attributes) `TLEVT-B03`

- [The vocabulary is the five declared names](layers/apoio.md#tlevt--telemetryevent--a-decision-event-has-a-name-from-a-closed-vocabulary-a-caller-stamped-instant-and-attributes) `TLEVT-I01`

- [The system clock is never read](layers/apoio.md#tlevt--telemetryevent--a-decision-event-has-a-name-from-a-closed-vocabulary-a-caller-stamped-instant-and-attributes) `TLEVT-X01`

- [The notice is shown once per project root](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-B01`

- [The text says what is sent, what is not, and how to turn it off](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-B02`

- [The marker is written under the project's unversioned anchors directory](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-B03`

- [The notice is written in the project's language](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-B04`

- [After the notice is written it counts as already shown](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-I01`

- [The notice does not consult the opt-out itself](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-X01`

- [An unwritable marker never blocks and the notice shows again](layers/apoio.md#tlntt--telemetrynotice--the-telemetry-notice-reaches-whoever-did-not-ask-for-it-once-and-says-how-to-turn-it-off) `TLNTT-E01`

- [A disabled configuration yields no emitter that still accepts calls](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B01`

- [A blank endpoint means Honeycomb's logs endpoint](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B02`

- [An event is sent as one log record whose body is the event name](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B03`

- [Emitting to a dead collector neither blocks nor fails](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B04`

- [Flushing waits for the send in flight](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B05`

- [Flushing has its own deadline independent of the HTTP client](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B06`

- [Each request is a JSON POST carrying the configured headers](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B07`

- [With NoCodes a unit or rule code never leaves in an attribute](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-B08`

- [A value that is not vocabulary becomes its type description](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-I01`

- [The resource carries only the product name and version](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-X01`

- [An error status from the collector is discarded](layers/apoio.md#tlemt--telemetryemitter--decision-events-leave-as-otlp-logs-never-block-the-work-and-never-carry-who-uses-the-product) `TLEMT-E02`

## cli

- [The queue shows each class, who holds it and who waits](layers/cli.md#mcqum-b01--the-queue-shows-each-class-who-holds-it-and-who-waits) `MCQUM-B01`

- [A class's rule is set and cleared](layers/cli.md#mcqum-b02--a-classs-rule-is-set-and-cleared) `MCQUM-B02`

- [A machine file that does not read fails the command](layers/cli.md#mcqum-e02--a-machine-file-that-does-not-read-fails-the-command) `MCQUM-E02`

## comando

- [Without an agent name, a workflow or the tracker client there are no cards](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B01`

- [The tracker is asked for the open cards of the repository owned by this agent](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B02`

- [A card line becomes a card whose state loses the anchors prefix](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B03`

- [Malformed card lines are skipped](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B04`

- [A card with no state kept as the last line](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B05`

- [The issue title keeps the first line of the reason](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B06`

- [A long title is cut to 70 with an ellipsis](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B07`

- [The issue number is read from the last segment of the URL](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B08`

- [The card of a pull request is the first closing keyword at a line start](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B09`

- [The pull request reference is normalised before asking the tracker](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-B10`

- [Every returned card has a number and a state without prefix](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-I01`

- [Ownership is selected by the question sent to the tracker](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-X01`

- [A failing tracker client gives no cards](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-E01`

- [A failing tracker client gives no pull request card](layers/comando.md#agcrg--agentcards--the-cards-this-agent-owns-and-the-card-a-pull-request-declares-read-from-the-tracker) `AGCRG-E02`

- [The not-governed error names the path](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B01`

- [The not-governed exit code is 3](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B02`

- [A root-relative path is kept, cleaned](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B03`

- [A path absent under the root is resolved from the working directory](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B04`

- [A node exists only by its exact identifier](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B05`

- [A task slug drops only the last extension](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B06`

- [An unstamped build says it is a development build](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B07`

- [Root-relative and absolute names of one file resolve to one node](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-I01`

- [A path that cannot be related to the root is kept as given](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-E01`

- [A list of files is read the same way by every command](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B08`

- [An exit code is an error carrying the code](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B09`

- [A configuration that does not load is an error, an absent one is not](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B10`

- [A folder argument is replaced by the map's files inside it](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B11`

- [A command that takes files reads them from a list too](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B12`

- [--changed alone takes what the worktree changed](layers/comando.md#cmclc--commoncli--the-contract-every-command-shares-how-a-path-becomes-a-node-how-not-governed-is-signalled-what-the-binary-says-it-is) `CMCLC-B13`

- [A value passed under the old name reaches the current flag](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-B01`

- [The alias of a switch flag is a switch](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-B02`

- [The old name is hidden and deprecated](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-B03`

- [The current name wins when both are passed](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-B04`

- [A pair naming flags the command does not have is ignored](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-B05`

- [Nothing is copied before the aliases are resolved](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-X01`

- [A value the current flag cannot hold names the old flag](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-E01`

- [An alias of a flag the command does not have stops the program](layers/comando.md#flalf--flagaliases--a-renamed-command-flag-keeps-answering-to-its-old-name) `FLALF-E02`

- [The agent identity falls back from the session to the user to default](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B01`

- [The role list shows every known role](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B02`

- [Showing a role says whether it decides the product and shows its lens](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B03`

- [An unrecognised answer is echoed back and the question is asked again](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B04`

- [Three unrecognised answers give up](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B05`

- [A pipe or the null device is not an interactive terminal](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B06`

- [Only a role that handles escalated cards decides the product](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B07`

- [The role list is the settings catalogue, not a copy](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-X01`

- [A closed input while asking is an error](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-E01`

- [An unreadable settings file does not unlock the product decision](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-E02`

- [The session is the Anchors one, else the hosting one](layers/comando.md#arcgn--agentrolecli--who-this-agent-is-and-the-role-it-declared-as-the-commands-show-and-ask-it) `ARCGN-B08`

- [The header code is read in any comment style](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B01`

- [A code of the wrong length or case is not read](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B02`

- [The exact map node answers with its code](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B03`

- [A node of the same stem answers when the exact node has no code](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B04`

- [Without a map a unit has no code](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B05`

- [The codes of a file are the unit's own, once each, in order](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B06`

- [No listed code belongs to another unit or repeats](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-I01`

- [A file that cannot be read is an error](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-E01`

- [A data state written bare is the unit's own code](layers/comando.md#uncdn--unitcodes--the-identity-code-of-a-unit-read-from-a-header-from-the-map-or-from-the-codes-a-file-names) `UNCDN-B07`

- [The project opt-out is read from the project root](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B01`

- [The environment opt-out builds nothing](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B02`

- [The notice is shown once, then telemetry runs quietly](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B03`

- [The authentication header comes only from the environment](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B04`

- [The project root is the explicit root or the nearest configured directory above](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B05`

- [Waiting at exit with no emitter returns at once](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B06`

- [A declared opt-out holds when the configuration does not load](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B07`

- [Outside a project there is no notice, no emitter and no mark](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-B08`

- [No emitter without the notice](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-I01`

- [Starting telemetry sends nothing](layers/comando.md#tlstt--telemetrysetup--every-command-starts-telemetry-the-same-way-the-opt-outs-first-then-the-notice-then-the-emitter) `TLSTT-X01`

- [backfill-labels in local mode is refused](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B01`

- [The open decisions are read in one listing](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B02`

- [Every decision under an origin card holds it](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B03`

- [The provenance is recovered from a cited pull request that declares a card](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B04`

- [Only an open origin card receives the block](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B05`

- [Precedence between decisions is not inferred](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B06`

- [A blocked-by label already present is not written again](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B07`

- [A label is created before the card is edited with it](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B08`

- [The dry run names what it would do and touches nothing](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B09`

- [The output counts what was recovered, written and skipped](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-B10`

- [A decision under itself is never blocked by itself](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-I01`

- [Nothing is removed and nothing unsupported is written](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-X01`

- [A failed listing fails the command](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-E01`

- [An unreadable listing fails the command](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-E02`

- [A failed edit is reported and skipped](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-E03`

- [An origin card whose state cannot be read is skipped](layers/comando.md#bclbb--backfilllabels--write-into-open-cards-the-blocking-and-provenance-links-the-board-already-implies) `BCLBB-E04`

- [The driver merges the state card by card](layers/comando.md#brmrb--boardstatemerge--the-merge-driver-of-anchorsboardyaml) `BRMRB-B01`

- [A broken side fails the merge](layers/comando.md#brmrb--boardstatemerge--the-merge-driver-of-anchorsboardyaml) `BRMRB-E01`

- [A move the flow allows is written and recorded](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B01`

- [A move the flow refuses changes nothing](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B02`

- [An answer lets the card go on](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B03`

- [A card of the queue enters the state where the queue puts it](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B04`

- [The queue's claim and close follow the flow](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B05`

- [An escalation outside github mode is a card of the state](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B06`

- [A card nobody can find, or a bad argument, is refused](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-E01`

- [A hook that fails does not undo the move](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-E02`

- [A progress task is moved by the progress](layers/comando.md#crdsa--cardcommands--anchors-move-anchors-answer-and-the-queues-steps-in-the-boards-state) `CRDSA-B07`

- [An issue's column comes from its labels](layers/comando.md#crgtc--cardsongithub--the-flow-in-github-mode-moves-by-labels-and-the-guard) `CRGTC-B01`

- [A move changes the issue's labels](layers/comando.md#crgtc--cardsongithub--the-flow-in-github-mode-moves-by-labels-and-the-guard) `CRGTC-B02`

- [A refused move changes nothing](layers/comando.md#crgtc--cardsongithub--the-flow-in-github-mode-moves-by-labels-and-the-guard) `CRGTC-B03`

- [The guard undoes a column label the flow has no move to](layers/comando.md#crgtc--cardsongithub--the-flow-in-github-mode-moves-by-labels-and-the-guard) `CRGTC-B04`

- [An issue that cannot be read fails the command](layers/comando.md#crgtc--cardsongithub--the-flow-in-github-mode-moves-by-labels-and-the-guard) `CRGTC-E01`

- [decided without a card is refused](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B01`

- [decided without a resolution is refused and says why](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B02`

- [decided in local mode is refused](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B03`

- [decided refuses while an unblock card is open](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B04`

- [The release removes needs-user and every blocked-by label at once](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B05`

- [The comment keeps the resolution and who blocked the card](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B06`

- [The decisions under the card are labelled manual and closed](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B07`

- [The output counts the decisions closed](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-B08`

- [Blockers are read first and the card is released before its decisions close](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-I01`

- [Only the decisions under this card are closed](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-X01`

- [An unblock lookup that fails or is unreadable refuses](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-E01`

- [A failed release fails the command](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-E02`

- [An unreadable decision list closes nothing](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-E03`

- [Unreadable labels report no blocker](layers/comando.md#dcdde--decided--release-the-card-an-escalation-stopped-for-a-person-once-the-decision-became-a-rule) `DCDDE-E04`

- [A delivery missing its required parts is refused](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B01`

- [The first delivery of a unit is accepted by its spec](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B02`

- [Prose with commas is one decision, and files split on commas](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B03`

- [Local mode writes the record under changes](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B04`

- [Github mode records on the card given](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B05`

- [Github mode finds the card by the unit's code](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B06`

- [A vendored pipeline in github mode records nothing](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B07`

- [The next step is the review of the unit](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B08`

- [The watcher hint appears only when the watcher is not running](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B09`

- [The zero-decisions note appears only when nothing was declared](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-B10`

- [A refused delivery records nothing](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-I01`

- [Github mode never falls back to changes](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-X01`

- [Github mode without a code for the unit fails with the way out](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-E01`

- [Github mode with no open card for the code fails with the way out](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-E02`

- [A closed card given with --card is refused](layers/comando.md#dlvre--deliver--record-what-a-stage-delivered-where-the-reviewer-reads-it-and-send-the-author-to-the-review) `DLVRE-E03`

- [The confrontation never blocks the delivery](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B01`

- [Without git the output says the confrontation did not happen](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B02`

- [A committed and untouched declared file is accused](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B03`

- [Modified files and files in a new directory are not accused](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B04`

- [A renamed file and a file under a subdirectory root are not accused](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B08`

- [A tested unit without a mutation signal is warned](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B05`

- [A failing informative gate is listed by its first sentence](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B06`

- [Without gates, map or delivered node no gate is listed](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-B07`

- [Not looking and finding nothing are different answers](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-I01`

- [The confrontation writes nothing](layers/comando.md#dlcnd--deliveryconfront--confront-what-a-delivery-declares-against-the-disk-at-the-moment-it-is-declared) `DLCND-X01`

- [Discard without any card argument is refused](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B01`

- [Discard with a blank reason is refused](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B02`

- [Discard in local mode is refused](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B03`

- [The discard label is created before any card is touched, and an existing label does not stop it](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B04`

- [A card is labelled, then commented, then closed](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B05`

- [The comment carries the reason and the way back](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B06`

- [The leading hash is stripped and a blank argument is skipped](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B07`

- [A card that is already closed is still discarded](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B08`

- [Each discarded card is reported on standard output](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-B09`

- [A card is never closed before its label and reason are recorded](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-I01`

- [Discarding never deletes the issue](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-X01`

- [A card whose label fails is named in the error while the others are discarded](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-E01`

- [A card whose reason cannot be recorded is not closed](layers/comando.md#dscrd--discard--take-off-the-board-a-card-that-no-longer-makes-sense-without-deleting-it) `DSCRD-E02`

- [escalate without a reason is refused](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B01`

- [Contradictory exits are refused before any call](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B02`

- [escalate outside github mode is a card of the board's state](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B03`

- [The card of the reviewed pull request is the origin](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B04`

- [The one card in hand is the origin, and two are ambiguous](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B05`

- [A finding with no origin is created and warned](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B06`

- [The title is the exit's prefix and the reason's first line](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B07`

- [The labels follow the exit](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B08`

- [A card written with its hash is the same card](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B17`

- [The origin card and the reviewed pull request are both labels](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B09`

- [The body says why and how to go on for each exit](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B10`

- [A target with open cards is warned about, three at most](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B11`

- [The output names the kind and the address](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B12`

- [A decision stops the origin card and prints the way back](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B13`

- [A blocking bug holds the card by blocked-by alone](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B14`

- [An ordinary card and a non-blocking bug let the origin card go on](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B15`

- [The new card's number is read only from an all-digit address tail](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B16`

- [Without an origin card no other card is touched](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-I01`

- [A bug never carries needs-user](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-X01`

- [A card the platform refuses to create fails the command](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-E01`

- [A card that cannot be stopped is warned about](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-E02`

- [A bug in Anchors is reported to Anchors, once per title](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B18`

- [In local mode the bug goes to Anchors alone](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-B19`

- [The report to Anchors carries nothing of the project](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-X02`

- [A refused report to Anchors leaves a link to file it](layers/comando.md#sclte--escalate--open-the-right-card-for-a-change-the-plan-the-spec-or-the-tool-needs-and-stop-the-work-only-when-it-must) `SCLTE-E03`

- [Without a target or a label the board is not asked](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-B01`

- [The board is searched for open cards with the label and the target](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-B02`

- [A hit counts when the exact target is in its title or its body](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-B03`

- [Each card found carries its number and its title](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-B04`

- [A card about a file that merely contains the target's name is not reported](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-I01`

- [The lookup only reads the board](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-X01`

- [A failed or unreadable lookup yields nothing](layers/comando.md#esdps--escalateduplicate--find-the-open-cards-that-already-deal-with-the-target-of-an-escalation) `ESDPS-E01`

- [The monitor reads once, or until every run ended](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B01`

- [The timing comes from the defaults, the block and the flags](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B02`

- [A wrapped command's run is recorded with its output and its exit](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B03`

- [Before a command, the hook records the agent's long ones](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B04`

- [After a command, the hook records its output file](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B05`

- [Anchors' long commands record their own run](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B06`

- [The monitor says the progress summary when it changes, when asked](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B07`

- [At the action level the monitor says only what calls for a reaction](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B08`

- [A task in progress with no activity from its holder is said](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B09`

- [A holder's activity in another worktree of the repository counts](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B11`

- [The agent's hook records a subagent as a run](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B10`

- [A holder's quiet tasks are said in one line, and a file they changed is activity](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-B12`

- [The agent's hook never blocks the agent](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-I01`

- [A timing flag that does not read fails naming it](layers/comando.md#mncmd--monitorcommand--anchors-monitor-anchors-monitor-run-and-the-agents-hook-watching-the-projects-long-processes-and-recording-them) `MNCMD-E01`

- [The report lists what runs, what ended lately and the latest end of each kind](layers/comando.md#mnrnm--monitorruns--the-long-runs-going-now-and-those-ended-lately-in-one-read) `MNRNM-B01`

- [Each run carries its record and the stall its command gets](layers/comando.md#mnrnm--monitorruns--the-long-runs-going-now-and-those-ended-lately-in-one-read) `MNRNM-B02`

- [The state is closed and the outcome normalized](layers/comando.md#mnrnm--monitorruns--the-long-runs-going-now-and-those-ended-lately-in-one-read) `MNRNM-B03`

- [A run recorded with no process is looked for before its state is said](layers/comando.md#mnrnm--monitorruns--the-long-runs-going-now-and-those-ended-lately-in-one-read) `MNRNM-B04`

- [monitor runs --json writes the report alone](layers/comando.md#mnrnm--monitorruns--the-long-runs-going-now-and-those-ended-lately-in-one-read) `MNRNM-B05`

- [A --since that is not a duration is refused](layers/comando.md#mnrnm--monitorruns--the-long-runs-going-now-and-those-ended-lately-in-one-read) `MNRNM-E01`

- [Local mode reads notifications.md at the project root](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-B01`

- [A file with only comments or nothing prints nothing](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-B02`

- [Github mode reads the file raw from the integration branch](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-B03`

- [A file missing on the platform is silence](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-B04`

- [The block names the file and its source and indents the message](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-B05`

- [The explanatory comment is never printed](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-I01`

- [Github mode does not read the agent's checkout](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-X01`

- [A failed read is reported as one line](layers/comando.md#ntfct--notifications--a-message-to-every-agent-read-from-one-file-and-printed-on-top-of-next) `NTFCT-E01`

- [pr-body in local mode is refused](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B01`

- [The link syntax links and never closes](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B02`

- [The requested cards accept the forms a person writes](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B03`

- [Without requested cards the agent's own card is linked](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B04`

- [pr-body with no card from either source is refused](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B05`

- [Each root drags the open findings born under it](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B06`

- [The lines come out in numeric order](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B07`

- [The only-under switch leaves the roots out](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-B08`

- [A card that is both a root and a finding is linked once](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-I01`

- [pr-body writes nothing to the platform](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-X01`

- [A failed findings lookup contributes nothing and the root is still linked](layers/comando.md#prbdp--prbody--write-the-lines-that-link-a-pull-request-to-its-cards-in-the-platforms-syntax) `PRBDP-E01`

- [The merge driver refuses any count other than three arguments](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-B01`

- [The union is written into our side](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-B02`

- [A missing base does not stop the merge](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-B03`

- [The report counts the done items and what the other side added](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-B04`

- [An item done on our side stays done](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-I01`

- [The driver applies the progress reader's union](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-X01`

- [An unreadable our side is named](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-E01`

- [An unreadable other side is named and our side is untouched](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-E02`

- [A result that cannot be written fails the merge](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-E03`

- [The project's progress file is merged by id](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-B05`

- [A side of the codes writes the codes](layers/comando.md#prmrp--progressmerge--the-git-merge-driver-of-a-plans-progress-file-unite-both-sides-done-beats-pending) `PRMRP-B06`

- [Demands, stages and tasks are added](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B01`

- [Tasks move by command](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B02`

- [The summary shows demands and stages](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B03`

- [Show prints the tasks](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B04`

- [The unit is the project's](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B05`

- [A stage is renamed by command](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B06`

- [Unplanned work is marked and shown](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B07`

- [Found work moves into the stage it arose in](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B08`

- [A refused change writes nothing](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-E01`

- [The summary leaves a frozen plan out of the total](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B09`

- [A settled demand is one line](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B10`

- [replan points a demand at another plan file](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B11`

- [A demand born by mistake is dropped, and a loose one is warned](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B12`

- [Groups are managed by command](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B13`

- [An old id still works](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B14`

- [progress --json answers anchors.progress/v1](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B15`

- [done --spent and spent record the effort, and the summary shows it](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B16`

- [progress.require refuses a change that lacks what it asks, and missing lists the older items](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B17`

- [A group ships in a release roadmap.releases declares](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B18`

- [weigh --from-file weighs many tasks at once, or none](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B19`

- [Flags are managed by command](layers/comando.md#ldcml--ledgercommand--anchors-progress-the-only-writer-of-the-projects-progress-file) `LDCML-B20`

- [queue lists the live tasks with the hygiene hints](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B01`

- [next claims the next task in local mode](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B02`

- [A cold start seeds a plan that still has work](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B03`

- [A cited spec exists by path or by a unique name](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B04`

- [The seed count is recomputed when printed](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B05`

- [done closes by id and in batch](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B06`

- [drop deletes a task without archiving it](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B07`

- [reclaim respects a live worker unless forced](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B08`

- [The default worker is pid at host](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B09`

- [The board is not claimed without a session](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B10`

- [The board identity falls back to the OS user, and says so](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B11`

- [The agent's own card is resumed before asking the pipeline](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B12`

- [A claim without a card names the run to follow](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B13`

- [The claimed card is printed with its state and owner](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B14`

- [The deliverable follows the card's title](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B15`

- [The documentation duties follow the unit](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B16`

- [Only an agent that does not decide the product is told to escalate](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B17`

- [A card under review asks for a verdict](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B18`

- [Other cards end naming the pull request body command](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B19`

- [The role is asked at most once, and never without a terminal](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B20`

- [A cold start seeds one plan](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-I01`

- [queue claims nothing](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-X01`

- [The board is not claimed without a repository](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-X02`

- [A failed claim run is an error](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-E01`

- [A card on a frozen target carries the warning](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B21`

- [The task of a frozen part waits in the queue](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B22`

- [next --prefer claims the task asked for when it can](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B23`

- [A judgment or a triage claimed writes no card](layers/comando.md#wrquw--workqueue--list-pull-close-and-discard-the-work-from-the-local-queue-or-from-the-board) `WRQUW-B24`

- [The root holds exactly the twenty flow commands after registration](layers/comando.md#flrgf--flowregister--attach-the-flow-domains-commands-to-the-root-command-once-each) `FLRGF-B01`

- [The watcher's controls live under watch](layers/comando.md#flrgf--flowregister--attach-the-flow-domains-commands-to-the-root-command-once-each) `FLRGF-B02`

- [No flow command is attached twice](layers/comando.md#flrgf--flowregister--attach-the-flow-domains-commands-to-the-root-command-once-each) `FLRGF-I01`

- [In the local queue the holder releases the task it names](layers/comando.md#rlsea--releaseandactions--the-boards-actions-answered-in-the-protocol-anchorsboardv1) `RLSEA-B01`

- [In github mode the agent releases the card it holds](layers/comando.md#rlsea--releaseandactions--the-boards-actions-answered-in-the-protocol-anchorsboardv1) `RLSEA-B02`

- [next --json answers the claim](layers/comando.md#rlsea--releaseandactions--the-boards-actions-answered-in-the-protocol-anchorsboardv1) `RLSEA-B03`

- [deliver --json answers where the delivery was recorded](layers/comando.md#rlsea--releaseandactions--the-boards-actions-answered-in-the-protocol-anchorsboardv1) `RLSEA-B04`

- [release with no reason is refused](layers/comando.md#rlsea--releaseandactions--the-boards-actions-answered-in-the-protocol-anchorsboardv1) `RLSEA-E01`

- [next --only claims the work asked for or nothing](layers/comando.md#rlsea--releaseandactions--the-boards-actions-answered-in-the-protocol-anchorsboardv1) `RLSEA-B05`

- [The report has the bug form's sections](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B01`

- [An open issue with the same title is told it was seen again](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B02`

- [A new bug becomes an issue at co2-lab/anchors](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B03`

- [A dry run prints the issue and sends nothing](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B04`

- [The minimal case comes from a file or from standard input](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B05`

- [It works without an anchors.yaml](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B06`

- [An escalation whose reason names the project is not sent upstream](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-B07`

- [A report that names the project is refused](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-X01`

- [Without what should happen the report is refused](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-E01`

- [A refused report leaves the link to file it](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-E02`

- [An unreadable minimal case is refused](layers/comando.md#rpbgr--reportbug--report-a-bug-in-anchors-itself-where-it-is-fixed-for-every-project) `RPBGR-E03`

- [The working tree is read from the root](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B01`

- [A card given by number carries its state, and a closed card reads closed](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B02`

- [Without a number the agent's own card is found on the board](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B03`

- [The decisions waiting on a person are listed](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B04`

- [Running checks are running, not failed](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B05`

- [Only the lock's own reversal counts, reduced to a clean first line](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B06`

- [The command prints the report](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B07`

- [The turn-ended event carries numbers and vocabulary only](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-B08`

- [The check classes add up to the total](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-I01`

- [Every lookup names the configured repository and the root's branch](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-X01`

- [Local mode looks up no card](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-X02`

- [Failed and unreadable lookups leave the part absent](layers/comando.md#tsstt--taskstatus--discover-what-the-machine-knows-about-the-task-at-hand-so-the-agents-report-does-not-have-to) `TSSTT-E01`

- [The sections come in the order that decides](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B01`

- [The card line drops the code and translates the state](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B02`

- [A reversion appears before the verdict, with the way to authorise it](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B03`

- [The pull request line never hides missing or mixed checks](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B04`

- [The working-tree line says what is not yet shared](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B05`

- [The decisions waiting on a person have their own section](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B06`

- [The two gaps are always explicit](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B07`

- [Uncommitted and unpushed work come first](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B08`

- [Without a pull request the step depends on where the card is](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B09`

- [The check classes are printed in the user's language](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B12`

- [With an open pull request the step follows the checks](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B10`

- [A closed card and an idle state have their steps](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-B11`

- [A running check never reads as passed](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-I01`

- [Rendering looks nothing up](layers/comando.md#tsrts--taskstatusreport--the-format-of-the-rounds-report-where-the-task-is-the-verdict-what-is-missing-and-what-comes-next) `TSRTS-X01`

- [Unblock with no card or with two cards is refused](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B01`

- [Unblock with a blank reason is refused](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B02`

- [Unblock in local mode is refused](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B03`

- [The link label is created on demand, and an existing one does not stop the command](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B04`

- [The new card carries the unblock title and the three labels](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B05`

- [The body says what to do, where it came from and how the blocked card returns](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B06`

- [The blocked card is told which card it waits for](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B07`

- [The output gives the new card and the state of the blocked one](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B08`

- [The leading hash of the card is stripped](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-B09`

- [The blocked card keeps its needs-user label](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-I01`

- [The temporary body file does not survive the command](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-X01`

- [A card the platform refuses to create fails the command](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-E01`

- [A failed comment on the blocked card is a warning](layers/comando.md#nblck--unblock--open-the-work-card-a-decision-demanded-linked-to-the-card-stuck-waiting-for-a-person) `NBLCK-E02`

- [status tells stopped, running with its metadata, and paused](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B01`

- [A second start is refused](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B02`

- [pause needs a running watcher, and resume undoes it](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B03`

- [stop terminates the watcher once](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B04`

- [logs prints the log as is](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B05`

- [run names the configuration or the map it could not load](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B06`

- [Files created after the start become tasks until the signal](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B07`

- [The tree is watched without ignored folders, and new folders are swept](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B08`

- [A governed change queues the next missing piece](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B09`

- [A waived piece is skipped](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B10`

- [What is not work is not queued](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B11`

- [A delivery record triggers the review when the unit closes](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B12`

- [A waived test, a Go test, and a record with no unit do not hold the review](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B13`

- [Any markdown directly under changes is a delivery record](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B14`

- [The task id is stable and path-safe](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B15`

- [A task in the queue is not queued twice](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-I01`

- [A change pending at the signal is handled before the loop returns, and none after](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-I02`

- [Handling a change writes nothing outside the queue](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-X01`

- [A file the watcher sees for the first time enters the map](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B16`

- [A changed file moves to its revision with its evidence when nothing it proves changed](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B17`

- [What Anchors writes on its own is never queued](layers/comando.md#wtcha--watch--the-background-watcher-that-turns-a-file-changed-into-there-is-work-in-the-queue) `WTCHA-B18`

- [On unix a detached child leads its own process group](layers/comando.md#wtdmw--watchdaemon--the-watcher-started-in-the-background-survives-the-terminal-that-started-it) `WTDMW-B01`

- [On Windows a detached child is created in a new process group](layers/comando.md#wtdmw--watchdaemon--the-watcher-started-in-the-background-survives-the-terminal-that-started-it) `WTDMW-B02`

- [Exactly one detachment implementation builds per platform](layers/comando.md#wtdmw--watchdaemon--the-watcher-started-in-the-background-survives-the-terminal-that-started-it) `WTDMW-I01`

- [Detaching does not start the child](layers/comando.md#wtdmw--watchdaemon--the-watcher-started-in-the-background-survives-the-terminal-that-started-it) `WTDMW-X01`

- [The command refuses what it cannot compose](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B01`

- [A derived piece is redirected to its unit](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B02`

- [A waived piece stops the prompt](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B03`

- [A declarative layer has no unit piece](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B04`

- [The heading and the role follow the stage](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B05`

- [The target section names the layer, or says it is unclassified](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B06`

- [The guides to read are the artifact's and the layer's, each once and sorted](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B07`

- [The pieces are listed where the project derives them](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B08`

- [Feature and test stages list the regime tags](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B09`

- [Each stage says what is not its scope](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B10`

- [The procedure follows the stage and the layer](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B11`

- [The gates' demands are listed once, for the stage](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B12`

- [A review confronts the unit's delivery records](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B13`

- [The findings already recorded for the unit are listed](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B14`

- [Tests and unit reviews explain the execution signals](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B15`

- [Producing stages record the delivery, reviews close with a verdict](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B16`

- [The verification runs over the stage's own piece](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B17`

- [The waivers are listed for the stage](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B18`

- [When the ruler does not decide, the open-decisions section is named](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B19`

- [Rule marking follows the project's policy](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B20`

- [No prompt both records a delivery and closes a review](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-I01`

- [Composing writes nothing](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-X01`

- [The prompt cites one open-decisions title and value and the current names](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-X02`

- [A frozen target is said before the work](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B21`

- [The prompt says how to record unplanned work](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B22`

- [The pieces of a spec's unit are those of the layer its header declares](layers/comando.md#wrprw--workprompt--compose-the-work-prompt-of-one-stage-over-one-target-from-what-the-project-declares) `WRPRW-B23`

- [A file the map does not know is refused](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B01`

- [Without impact the dossier covers the file alone](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B02`

- [With impact the dossier covers the unit on the impact path](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B03`

- [A gate result shows by verdict with the first line of its detail](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B04`

- [A doctor finding shows by severity when it cites a node in scope](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B05`

- [Only a failing gate and a warning finding count as actionable](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B06`

- [A scope with nothing pending says so](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B07`

- [The target prints first and the impact nodes after it](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B08`

- [The impact nodes print sorted by path, the same on every run](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B09`

- [Nothing outside the audited scope reaches the dossier](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-I01`

- [A project without configuration fails loading it](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-E01`

- [A project without a map fails pointing at the map build](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-E02`

- [The dossier leaves out the gates of the whole project and the slow ones](layers/comando.md#dtaui--audit--the-dossier-of-everything-pending-on-one-file-for-fixing-it-in-one-pass) `DTAUI-B10`

- [Each duty is reported under the norm that originates it](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B01`

- [Each duty is marked by how many of its subjects comply](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B02`

- [A duty that no subject complies with and no debt explains warns of a disconnected target](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B03`

- [Verbose lists the missing nodes and the plain report only hints at them](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B04`

- [A project without duties says so](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B05`

- [The embedded packs the project did not adopt are listed](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B06`

- [The total counts node-duty pairs, and each hint names where its target is declared](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-B07`

- [Every duty in force has its line even when no node is subject](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-I01`

- [A pack missing a required value fails naming it](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-E01`

- [A project without configuration fails loading it](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-E02`

- [A project without a map fails pointing at the map build](layers/comando.md#cmpln--compliance--the-state-of-each-regulatory-duty-grouped-by-the-norm-that-imposes-it) `CMPLN-E03`

- [Bare guide prints the operating playbook](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B01`

- [guide --help lists every subcommand](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B14`

- [Each guide subcommand prints its own guide](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B02`

- [The review and work guides append the autonomy section of the root they are given](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B03`

- [Register adds exactly the four governance commands](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B04`

- [The review guide teaches who counts and which verdict wins](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B05`

- [The review guide says the reviewer does not move the card](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B06`

- [The review guide carries continuous conformance points anchored in its prose](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B07`

- [The work guide teaches the claim as the first step](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B08`

- [The work guide makes the agent wait for the CI verdict](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B09`

- [The work guide forbids closing the card by hand](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B10`

- [The work guide sends a finding through escalate and reads the decision queue first](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B11`

- [The project guide covers the discover phase and the playbook points to it before planning](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B12`

- [The test guide names the instrument per input shape and teaches the stamp refresh](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B13`

- [Every command a guide cites exists in the command tree](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-I01`

- [The work guide uses the real label names](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-I02`

- [The verdict line the review guide teaches is the one the pipeline parses](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-I03`

- [Only the review, work and gates guides depend on the project](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-X01`

- [The guides tell a fix from a bug and ask for the marker](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B15`

- [The changelog guide tells the technical changelog from the product one](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B16`

- [The spec guide asks for four passes and a review](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B17`

- [The report-bug guide says how to tell, report and go on](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B18`

- [The guides recommend visual regression for every state of a visual unit](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B19`

- [The test guide recommends a contract test against the compiled OpenAPI](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B20`

- [The guides tie validations to states and errors to messages](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B21`

- [The spec guide asks the environment variables to be declared](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B22`

- [The spec guide asks a unit that loads data for its four states and the failure of its load](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B23`

- [The header guide names the flags beside the code, and the navigation guide shows the screen's In and Out and the flag on every call](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B24`

- [The spec guide says a spec declares no dependency](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B25`

- [The guides teach the freeze](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B26`

- [A rejection registers each item as a finding](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B27`

- [The guidance guide says what the working agreement must say](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B28`

- [The plan guide says how to record unplanned work](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B29`

- [The gates guide says how a CI gate publishes its status](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B50`

- [The workflow guide explains the state, the moves and the events](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B49`

- [The workflow guide explains the board's flow](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B48`

- [The plan guide says how a plan writes its dates](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B47`

- [The Anchors guides are handed to the gates by name](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B46`

- [The guide guide says a changed guide asks its targets again](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B45`

- [The spec guide asks budgets in Limits and cites the risk records](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B44`

- [The plan guide says how a plan answers the declared concerns](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B43`

- [The gates guide explains the project's gates](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B30`

- [The gates guide says a gate runs undeclared, or is switched off](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B33`

- [The spec guide teaches how codes are written and what each side of an interaction says](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B34`

- [The header guide teaches the generator's code, @code-chosen and code fix](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B35`

- [The test guide teaches what a surviving mutant takes, and how to audit the past](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B36`

- [The journey guide teaches how a journey is written and what its gates ask](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B37`

- [The header and product guides teach the copy and the shared data](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B38`

- [The measure guide teaches targets, a limit's headroom, triggers and values](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B39`

- [The spec guide explains the sections a layer calls for](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B31`

- [The review guide teaches the review the push carries](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B32`

- [The spec guide teaches how a failure that happened is concluded](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B40`

- [The work guide teaches what to do when propagation refuses](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B41`

- [The gates guide teaches how a costly gate runs only where it is needed](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B42`

- [The operation guides answer what agents rediscovered on every branch](layers/comando.md#gvgdg--governanceguides--the-guides-an-agent-reads-to-operate-anchors-and-the-contracts-other-code-relies-on) `GVGDG-B51`

- [The board ranks each guide by how many files it governs](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-B01`

- [A map without governance has an empty board](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-B02`

- [The detail of a guide groups the files it governs by kind](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-B03`

- [A file that governs nobody is answered, not refused](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-B04`

- [The guide argument is resolved against the root and the map can be given](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-B05`

- [Only governs edges count as governance](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-I01`

- [A missing map fails pointing at the map build](layers/comando.md#gvrns--governs--who-each-guide-governs-and-how-many-read-from-the-map) `GVRNS-E01`

- [A role that decides the product is told to record its decisions](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B01`

- [A declared role that does not decide is told who decides](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B02`

- [With no role declared the guide is the closed one](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B03`

- [Every profile reads that preparing the environment asks no authorization](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B04`

- [A role with a lens reads it](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B05`

- [Whoever does not decide is told not to ask, to move on and what not to escalate](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B06`

- [The old user_issues flag with no role is named as such, never as an empty role](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B07`

- [An unreadable declaration reads as no role](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-I01`

- [A role that decides the product is not forbidden to ask](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-X01`

- [An unreadable settings file is named, and the guide stays closed](layers/comando.md#atgdt--autonomyguide--what-an-agent-does-with-what-it-does-not-know-by-the-role-declared-locally) `ATGDT-B08`

- [An empty example code defaults to LOGI](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B01`

- [The guide shows the three rule forms and a complete example](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B02`

- [The section titles come from the catalogue the generator uses](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B03`

- [The rule letters are the project's when declared and the canonical ones otherwise](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B04`

- [The code length is stated only when the project declares it](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B05`

- [The guide starts from the command that generates the skeleton](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B06`

- [A project that declares its rule types is not offered the canonical letters](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-X01`

- [The project guide asks for the four passes before the spec is handed over](layers/comando.md#spgds--specguide--the-projects-own-spec-guide-instantiated-with-its-dialect-and-a-complete-example) `SPGDS-B07`

- [A failing command prints its error once and exits 1](layers/comando.md#clmnc--climain--the-entry-point-that-stamps-the-build-identity-prints-a-failure-once-and-turns-it-into-the-exit-code-the-hooks-read) `CLMNC-B01`

- [A file the project does not govern exits with the not-governed code](layers/comando.md#clmnc--climain--the-entry-point-that-stamps-the-build-identity-prints-a-failure-once-and-turns-it-into-the-exit-code-the-hooks-read) `CLMNC-B02`

- [The build version reaches the reported version and the map's generator](layers/comando.md#clmnc--climain--the-entry-point-that-stamps-the-build-identity-prints-a-failure-once-and-turns-it-into-the-exit-code-the-hooks-read) `CLMNC-B03`

- [A renamed key in an older config points at migrate](layers/comando.md#clmnc--climain--the-entry-point-that-stamps-the-build-identity-prints-a-failure-once-and-turns-it-into-the-exit-code-the-hooks-read) `CLMNC-B04`

- [The exit code is the command's own, and the run's record ends with it](layers/comando.md#clmnc--climain--the-entry-point-that-stamps-the-build-identity-prints-a-failure-once-and-turns-it-into-the-exit-code-the-hooks-read) `CLMNC-B05`

- [A command measures what it spends when asked, on the project where it is slow](layers/comando.md#clmnc--climain--the-entry-point-that-stamps-the-build-identity-prints-a-failure-once-and-turns-it-into-the-exit-code-the-hooks-read) `CLMNC-B06`

- [The direct dependencies show, and --propagate goes further with the path of each item](layers/comando.md#dpnds--dependencies--everything-a-file-depends-on-the-other-way-of-impact) `DPNDS-B01`

- [The files and json formats print the dependencies](layers/comando.md#dpnds--dependencies--everything-a-file-depends-on-the-other-way-of-impact) `DPNDS-B02`

- [The dependencies query leaves the map unchanged](layers/comando.md#dpnds--dependencies--everything-a-file-depends-on-the-other-way-of-impact) `DPNDS-X01`

- [Only the ingested failures whose rule carries no conclusion are listed, with the spec that declares them](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-B01`

- [The open failures are listed from the most frequent to the least](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-B02`

- [With all the concluded failures are listed too, with their conclusion](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-B03`

- [An occurrence measured against another version of the spec is flagged](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-B04`

- [With nothing open the review says so instead of printing an empty list](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-B05`

- [What the log ingestion binds to a spec is what the failures review lists](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-I01`

- [The failures review leaves the map and the specs unchanged](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-X01`

- [Without a map the failures review fails](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-E01`

- [A spec whose file can no longer be read is skipped by the review](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-E02`

- [A failure concluded by a found cause leaves the open list](layers/comando.md#flrsa--failures--the-observed-failures-that-the-spec-has-not-explained-yet) `FLRSA-B06`

- [A project with no flows of its own follows Anchors' flows](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B01`

- [Building the flow writes it into the map and keeps the map nodes](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B02`

- [A result no flow routes is named as a warning and the build still succeeds](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B03`

- [The next command lists the valid exits of a step with the suggestion of each result](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B04`

- [A step that fits an action no file declares is flagged](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B05`

- [A terminal step says the work ends and a step with no exit and no terminal mark says it is stuck](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B06`

- [The text drawing keeps the file order, hides the results and sorts each step exits](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B07`

- [The mermaid drawing emits valid identifiers, native line breaks, the stadium shape for terminals and highlights the entry and the ends](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B08`

- [An unknown mermaid direction falls back to top-down](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B09`

- [Show and next read the flows at the moment, without a build](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-I01`

- [Showing and navigating the flow leave the map unchanged](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-X01`

- [Building a flow without a map is refused and no map is created](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-E01`

- [Asking the exits of a step that is not in the flow graph fails](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-E02`

- [Showing a flow no name matches fails listing the available flows](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-E03`

- [A flow before the plan no flow declares is warned by the build](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-E04`

- [A step that fits a flow names it, and its ends return there](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B10`

- [show --json and next --json print anchors.process/v1](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B11`

- [A step of a card is marked](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B12`

- [The marks are listed](layers/comando.md#flwox--flow--build-draw-and-navigate-the-work-flows-kept-in-the-map) `FLWOX-B13`

- [A change to a spec propagates down to the code and the test it specifies](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B01`

- [A change to the code is validated up against its spec and its guide](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B02`

- [An empty direction is said explicitly instead of printed as an empty list](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B03`

- [A root-relative, native-separator or absolute argument resolves to the same node id](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B04`

- [A relative argument that does not exist under the root is resolved from the working directory](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B05`

- [The resolved node id always uses forward slashes](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-I01`

- [The impact query leaves the map unchanged](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-X01`

- [When none of the files is a node of the map the query is refused](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-E01`

- [A file outside the map is set aside with a warning and the others are answered](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B10`

- [Without a map the impact query fails and asks for the map build](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-E02`

- [A frozen part the change reaches is listed apart](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B06`

- [Without --propagate only the direct dependents show; indirect and cascade climb with the path of each item](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B07`

- [The tests to run again are grouped by layer, and the files and json formats print them for a runner and an agent](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B08`

- [More than one file is asked about at once](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B09`

- [An unknown --propagate, --format or --stop-at is refused](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-E03`

- [impact with no file answers for what the worktree changed](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B11`

- [What a guide governs is judged again, not run](layers/comando.md#mpcti--impact--who-depends-on-a-file-the-tests-to-run-again-and-what-it-is-confronted-with) `MPCTI-B12`

- [The three reports in one pass reach the test, spec and code nodes](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B01`

- [A JUnit report that matches no test node warns](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B02`

- [A project's declared code length governs how JUnit case names are read](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B03`

- [Manual ingestion warns and proceeds by default](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B04`

- [Ingestion run by anchors test never complains](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B05`

- [A project with no declared suite or no config is not asked to use anchors test](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B06`

- [The suite key is the report path from the root, or the file name for a report outside the repository](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B07`

- [A full run of a suite inside the repository drops the suites ingested from outside it](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B08`

- [A full run of a declared suite drops what reports no suite declares measured again](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B31`

- [A partial run or another external report drops no external suite](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B09`

- [When two report paths name the same node the path equal to the node id wins](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B10`

- [An lcov entry for a file edited after the report was written is marked as predating it](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B11`

- [Log occurrences are bound to the spec that declares the failure, stamped with its revision](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B12`

- [Failure codes no spec declares are reported after the log ingestion](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B13`

- [Ingesting the same logs again replaces the earlier occurrences instead of adding to them](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-I01`

- [A failure code no spec declares is bound to no spec](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-X01`

- [Ingest with no report flag refuses with the usage](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E01`

- [Manual ingestion is refused when the project declares manual ingestion blocks](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E02`

- [Log ingestion without declared log paths is refused](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E03`

- [A missing or malformed report fails naming the report's format](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E04`

- [Ingesting a report without a map fails and asks for the map build](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E05`

- [A test file's run time is the sum of its cases](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B14`

- [A spec created after the map build keeps its first proof](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B17`

- [A run's proofs are stamped with the tree's revs](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B16`

- [A report's signals are kept under its path from the root](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B15`

- [A suite's whole coverage run marks the files it left out](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B18`

- [A JUnit case with no file finds its test by its class's folder and the one file defining its test](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B19`

- [A targeted file that gave no mutant is measured with nothing to mutate](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B20`

- [A full run keeps the external proof of the scenarios it does not name](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B21`

- [With no layer named, a report a suite declares takes the suite's layer](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B22`

- [Each of several JUnit reports is ingested as a suite of its own](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B23`

- [Reports from another working copy are kept apart by their path in it](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B24`

- [One suite name for several reports is refused](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E06`

- [A report of an earlier run is stamped as that run found the files](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B32`

- [A code renamed since the run is read through an alias](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B25`

- [A report merged from runs of different times dates each suite by its own run](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B27`

- [A late run that cannot be placed or read is refused](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-E07`

- [A partial run's coverage is taken for the files of its impact path only, the others left as they were](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B26`

- [A report timestamp with no zone is read as the report file's time allows](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B28`

- [A mutation path is cut at src/ only when it names no node](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B29`

- [A JUnit case is bound to its test by the name the lister gives](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B30`

- [A rule cited only in a sentence is not declared, and the features' scenarios reach the map](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B33`

- [A rule a feature tags is declared whatever the form of its line](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B34`

- [A partial lcov ingested by hand is taken only for the files its run's tests measured whole](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B35`

- [A suite's lcov ingested by hand is whole only when its JUnit ran the whole suite](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B36`

- [A report proves a doctrine's flow legs and journey rows](layers/comando.md#ngsti--ingest--binds-the-test-and-log-signals-the-project-produced-to-the-nodes-of-the-map) `NGSTI-B37`

- [The legacy spelling of the waiver is a waiver all the way to the stamp](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B01`

- [A reason is required for fail and waived, not for pass](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B02`

- [Only the exact name of a declared judgment gate is accepted](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B03`

- [A fail and then a pass stamp the guide edge issue and then ok](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B04`

- [The review verdict stamps every edge of the target](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B05`

- [A target not in the map is recorded on its unit's spec](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B06`

- [A judgment is recorded with its ruler, and a changed guide asks again](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B13`

- [A test target not in the map is recorded on its unit's spec, for a Go unit as for a TypeScript one](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B12`

- [A fail opens an issue, a repeated report changes nothing, a new report reopens it](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B07`

- [A pass resolves the open issue and a waiver resolves it as a waiver](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B08`

- [Manual mode stamps the map and prints the report without writing an issue](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B09`

- [A fail with a patch opens an applicable fix suggestion](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B10`

- [The verdict closes its judge task and the pending list shrinks](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B11`

- [A waiver is never stamped ok](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-I01`

- [A waiver is never announced as a pass](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-X01`

- [A judge with no target is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E01`

- [A judge with no gate is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E02`

- [A verdict outside the three is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E03`

- [A gate that is not a judgment gate is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E05`

- [A project with no map is refused pointing at the build](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E06`

- [A target whose unit has no piece in the map is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E07`

- [A map with no configuration beside it is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E08`

- [An unreadable patch file is refused](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E09`

- [A queued judgment its gate no longer confronts is counted apart](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B14`

- [A file of verdicts is recorded at once](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B15`

- [A file with an invalid verdict records none](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-E10`

- [With no issue written, the reason stays in the map until a pass](layers/comando.md#jdgue--judge--records-an-ais-verdict-on-a-judgment-gate-with-the-same-bookkeeping-as-a-deterministic-gate) `JDGUE-B16`

- [A rebuild keeps the judgment recorded on the guide edge](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B01`

- [A rebuild keeps the flow graph](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B02`

- [A lost judgment stamp is reported per gate](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B03`

- [The edge summary shows every type, the unit's first](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B04`

- [The layer ambiguity warning is grouped by pair of layers](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B05`

- [A declared priority silences the layer ambiguity warning](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B11`

- [Showing the login code lists what governs it and marks it a leaf](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B06`

- [The orphans are the nodes with no edge](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B07`

- [The statistics count nodes by kind and edges by type](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B08`

- [The worklist puts rulers and specs before the code they govern](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B09`

- [The pending worklist lists only nodes with a failing gate](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B10`

- [A judgment survives a rebuild of the map](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-I01`

- [The warnings do not fail the build](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-X01`

- [Building with no configuration points at init](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-E01`

- [Showing with no map points at the build](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-E02`

- [Showing a file that is not in the map is refused](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-E03`

- [Showing with no selector is refused](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-E04`

- [The pending worklist with no configuration is refused](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-E05`

- [The map's old contents are read as the commit has them, and else as the index does](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B12`

- [A rebuild over a map in an older format fails, naming the migration](layers/comando.md#mpcmm--mapcommand--builds-the-dependency-map-from-the-project-and-answers-questions-about-it) `MPCMM-B13`

- [The tree goes down what a file uses, and up who uses it, a cycle marked once](layers/comando.md#mdcmp--mapdeps--the-dependency-tree-of-a-file) `MDCMP-B01`

- [A file is named by its own code, its unit's code or its path](layers/comando.md#mdcmp--mapdeps--the-dependency-tree-of-a-file) `MDCMP-B02`

- [The resources of a kind and the files that reach them](layers/comando.md#mdcmp--mapdeps--the-dependency-tree-of-a-file) `MDCMP-B03`

- [--flat prints the closure as sorted paths, one per line](layers/comando.md#mdcmp--mapdeps--the-dependency-tree-of-a-file) `MDCMP-B04`

- [The merged map is written onto our side's file](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B01`

- [A node created only on the other branch reaches the merged map](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B02`

- [A node both sides have keeps our side's revision](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B03`

- [An edge created only on the other branch arrives with its judgment](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B04`

- [A side with no judgment on a shared edge does not erase the other side's](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B05`

- [The driver reports on the error stream what it kept and what came from the other side](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B06`

- [Judgments of different gates on a shared edge are joined, and one gate judged on both sides keeps the latest](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B07`

- [The other side's flow states and transitions and the failures of a shared node reach the merged map](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B08`

- [Nothing of either side is missing from the merged map](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-I01`

- [The base version is never read](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-X01`

- [An unreadable side fails the merge naming the side](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-E01`

- [A call with two paths is refused](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-E02`

- [The map merges alone, and the signals file by its own driver](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B09`

- [compact-signals folds the deltas into the base and says how to commit them](layers/comando.md#mpmrm--mapmerge--the-git-merge-driver-that-unites-two-versions-of-the-map-instead-of-merging-text) `MPMRM-B10`

- [The navigation is printed screen by screen, each with where it leads, sorted](layers/comando.md#mncmp--mapnav--the-apps-navigation-screen-by-screen) `MNCMP-B01`

- [One screen shows where it comes from and where it leads; a name that is no screen is refused](layers/comando.md#mncmp--mapnav--the-apps-navigation-screen-by-screen) `MNCMP-B02`

- [An anchors.yaml that does not load fails the command](layers/comando.md#mncmp--mapnav--the-apps-navigation-screen-by-screen) `MNCMP-E02`

- [A spec edited after the map build is named as stale](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-B01`

- [A file removed after the map build is not named](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-B02`

- [Staleness follows the content, not the modification time](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-B03`

- [A node with an empty recorded revision is not named](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-B04`

- [No map names nothing](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-B05`

- [A freshly rebuilt map is never stale](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-I01`

- [Asking about staleness leaves the map as it was](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-X01`

- [A root that cannot be walked names nothing and raises nothing](layers/comando.md#mpstm--mapstaleness--names-the-files-of-the-map-whose-content-changed-after-the-map-was-built) `MPSTM-E01`

- [Codes typed in lower case are renamed in upper case](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B01`

- [The plan counts each file's occurrences by kind](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B02`

- [A recode without the apply switch writes nothing](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B03`

- [Applying rewrites the header and the scenario codes of the spec and the test](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B04`

- [Applying rebuilds the map from the headers](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B05`

- [Applying keeps the judgments, stamps and flow of the previous map](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B06`

- [The plan reports the testIDs and the file renames of the project's dialect](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B07`

- [The plan warns when the files carry testIDs with a prefix other than the dialect's](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B08`

- [A write failure before any file changed fails without saying the project is half converted](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B09`

- [After applying, neither the spec nor the map carries the old code](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-I01`

- [The map is rebuilt from the files, not edited as text](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-X01`

- [A project with no configuration is refused naming the configuration file](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-E01`

- [Recoding a code no file carries is refused](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-E02`

- [A write failure after some files changed says the project is half converted](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-E03`

- [A recode with a single code is refused](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-E04`

- [An applied recode keeps the proofs and the evidence](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B10`

- [The code to rename is named by a file of its unit](layers/comando.md#rcdeo--recode--renames-an-identity-code-and-carries-the-change-to-every-textual-surface-of-the-project) `RCDEO-B11`

- [Registering the map domain makes each of its commands reachable from the root](layers/comando.md#mprgm--mapregister--hangs-the-map-domains-commands-on-the-root-command) `MPRGM-B01`

- [Registering the map domain adds no command outside it](layers/comando.md#mprgm--mapregister--hangs-the-map-domains-commands-on-the-root-command) `MPRGM-X01`

- [The default base is the remote integration branch, else the local one](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B01`

- [Specs changed but not committed, and untracked specs, are examined](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B02`

- [Only the branch's colliding revision moves to the next free number](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B03`

- [Citations move only on the lines the branch added](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B04`

- [A changed binary file is not rewritten](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B05`

- [The dry run writes nothing](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B06`

- [No collision says there is nothing to renumber](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B07`

- [A rewritten file keeps its permission bits](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B08`

- [With files given, only those specs are examined](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-B09`

- [The base's revisions keep their meaning after a renumber](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-I01`

- [The rewrite is left unstaged for review](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-X01`

- [A project with no configuration is refused](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-E01`

- [A base with no merge base is refused naming it](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-E02`

- [An unreadable spec given by hand is refused naming it](layers/comando.md#rnmbr--renumber--moves-the-revisions-a-branch-added-when-the-base-already-took-their-number) `RNMBR-E03`

- [Pending lists what is to review with its question](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-B01`

- [A review with no findings records who looked and opens no issue](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-B02`

- [A review with findings records them and opens the issue](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-B03`

- [In manual mode the findings write no issue unless asked](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-B04`

- [A review record always names who reviewed](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-I01`

- [There is no waived](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-X01`

- [A wrong target, gate or no reviewer refuses the record](layers/comando.md#rvcmr--reviewcommand--record-a-review-with-who-looked-and-what-they-found-or-list-what-is-to-review) `RVCMR-E01`

- [Outside a project the guard gives no answer](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B01`

- [The session starts with the brief and where the answers are](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B02`

- [A commit whose message the commit-msg hook would refuse is denied before the gates](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B03`

- [A push that would time out is refused, and a stash is told of the tree it leaves](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B04`

- [After a merge the map build is recalled](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B05`

- [The shell line is read loosely, and text in quotes is not a command](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B06`

- [A command is judged in the project of the folder it runs in](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B08`

- [Input that is not the hook's JSON gets no answer](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-E01`

- [A session with no Anchors identity gets one of its own](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B07`

- [An edit keeps its header's date](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B09`

- [A read of a file Anchors writes is pointed to the command](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B10`

- [A read of a file another tool keeps is pointed to its command](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B11`

- [A command that discards uncommitted work runs after a copy of it is kept](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B12`

- [A discard whose copy cannot be kept is refused, with the ways out](layers/comando.md#aggrg--agentguard--an-agent-harnesss-hook-answered-before-the-gates-spend-minutes) `AGGRG-B13`

- [In local or manual mode the board holds the local work, the plans and the progress](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-B01`

- [In github mode the board holds the repository's cards](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-B02`

- [A configuration that does not load, or a GitHub board that cannot be read, is an error](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-E01`

- [--from reads the board the collection already wrote](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-B03`

- [board serve serves the protocol beside the page](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-B04`

- [The phases, the demands and the cards that work a phase carry their progress groups](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-B05`

- [The progress file's tasks are on the board](layers/comando.md#brjsb--boardjson--anchors-board---json-the-board-in-the-protocol-anchorsboardv1) `BRJSB-B06`

- [The live payload says it is live and stamps the read time](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B01`

- [A read inside the floor does not call the host](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B02`

- [Past the floor the board sweeps only when something newer exists](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B03`

- [A failed sweep after a good read serves the good read](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B04`

- [The full sweep stitches pages, drops pull requests and keeps the owner](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B05`

- [The comments of open cards follow the cursor and failures yield none](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B06`

- [The repository comes from the clone and the banner says what is served](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B07`

- [The server hands out the published page and the live JSON](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-B08`

- [The incremental baseline is the newest update of the served board](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-I01`

- [The page is the pipeline's own board page](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-X01`

- [A refused sweep carries the host's message](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-E01`

- [With nothing to serve the data route answers 502](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-E02`

- [Without a repository the command points at --repo](layers/comando.md#brsrb--boardserve--the-board-page-served-locally-with-live-state-read-from-the-host-only-when-something-changed) `BRSRB-E03`

- [The state is laid over the tickets](layers/comando.md#brstb--boardstate--the-boards-state-laid-over-the-tickets-and-the-sle) `BRSTB-B01`

- [A card waiting for a person stays in its column, marked](layers/comando.md#brstb--boardstate--the-boards-state-laid-over-the-tickets-and-the-sle) `BRSTB-B02`

- [The SLE from the events](layers/comando.md#brstb--boardstate--the-boards-state-laid-over-the-tickets-and-the-sle) `BRSTB-B03`

- [A broken state file does not take the board away](layers/comando.md#brstb--boardstate--the-boards-state-laid-over-the-tickets-and-the-sle) `BRSTB-E01`

- [A pull request is allowed when the flow allows its head into its base, and refused naming what the base takes](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-B01`

- [A push to a guarded branch is allowed only as the merge of a pull request the flow allows](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-B02`

- [A commit on a protected branch is refused; another branch, or a detached HEAD, commits](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-B03`

- [A check with a side missing fails naming what is missing](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-E01`

- [A push that cannot be confronted fails](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-E02`

- [A configuration that does not load fails the check and the guard](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-E03`

- [A merge GitHub does not associate with its commit is found among the closed pull requests](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-B04`

- [A pull request's head meets what the stages of its base ask of the version and of the branches it contains, same_as_passed left to the stage](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-B05`

- [A stage of the base whose when: the pull request's changes leave out is skipped, and confronted when they touch it](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-B06`

- [A stage that confronts the head with no head commit given refuses the check](layers/comando.md#brnch--branch--confront-merges-and-commits-with-the-projects-branch-flow) `BRNCH-E04`

- [The flow's report holds the flow as declared](layers/comando.md#brjss--branchjson--the-branch-flow-and-a-pairs-verdict-as-versioned-contracts) `BRJSS-B01`

- [Each known branch is placed in the flow](layers/comando.md#brjss--branchjson--the-branch-flow-and-a-pairs-verdict-as-versioned-contracts) `BRJSS-B02`

- [A pair's verdict names the rule and the label](layers/comando.md#brjss--branchjson--the-branch-flow-and-a-pairs-verdict-as-versioned-contracts) `BRJSS-B03`

- [branch check --json answers a refused pair with exit 0](layers/comando.md#brjss--branchjson--the-branch-flow-and-a-pairs-verdict-as-versioned-contracts) `BRJSS-B04`

- [The flow's contract carries what each propagation still lacks](layers/comando.md#brjss--branchjson--the-branch-flow-and-a-pairs-verdict-as-versioned-contracts) `BRJSS-B05`

- [The latest release by default](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B01`

- [From a tag, or every release](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B02`

- [What is not released yet](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B03`

- [Writing the incremental file](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B04`

- [One file per release](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B05`

- [The project's template and language](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B06`

- [No anchors.yaml](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B07`

- [Nothing to list](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B08`

- [An unknown start tag](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-E01`

- [A template that cannot be read](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-E02`

- [A broken anchors.yaml](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-E03`

- [With versioning, the releases lie between the product's tags, ordered by its scheme and headed by the version](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B09`

- [A branch that releases lists its releases, another the candidate under the version its strategy computes](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B10`

- [--write writes every output of the product, and only on a branch the changelog is written on](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B11`

- [--from that is no tag of the product, or a template of an output that cannot be read, fails naming it](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-E04`

- [An output whose source is intents renders the intents waiting as the candidate, and a release from those archived under released/<version>/](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B12`

- [A prerelease tag splits no release: the release lists what came since the release before](layers/comando.md#chnga--anchors-changelog--the-technical-changelog-printed-or-written) `CHNGA-B13`

- [A message the hook would refuse stops the close first](layers/comando.md#clspc--close--anchors-close-what-is-staged-closed-in-one-command) `CLSPC-B01`

- [The steps follow the suites and the hooks](layers/comando.md#clspc--close--anchors-close-what-is-staged-closed-in-one-command) `CLSPC-B02`

- [The first failing step stops the close](layers/comando.md#clspc--close--anchors-close-what-is-staged-closed-in-one-command) `CLSPC-B03`

- [A dry run lists the steps](layers/comando.md#clspc--close--anchors-close-what-is-staged-closed-in-one-command) `CLSPC-B04`

- [The message is given once](layers/comando.md#clspc--close--anchors-close-what-is-staged-closed-in-one-command) `CLSPC-E01`

- [Nothing staged, nothing closed](layers/comando.md#clspc--close--anchors-close-what-is-staged-closed-in-one-command) `CLSPC-E02`

- [A free canonical code is the suggestion](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B01`

- [A taken canonical is adjusted to a free code naming its owner](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B02`

- [A path in a layer with a code prefix gets the module prefix](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B03`

- [A generic basename takes its identity from the parent directory](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B04`

- [Check answers whether a code is free, ignoring case, and names the owners](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B05`

- [The list prints one sorted code per line with its folder, the summary kept off stdout](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B06`

- [The list filters by path prefix and names a filter that matched nothing](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B07`

- [The JSON list carries each code's folder, file, kind, title and work order fields](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B08`

- [The title drops the text before the dash](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B09`

- [The length check accuses only declared codes and proposes the canonical code](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B10`

- [The unit name drops what the layers add to it](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B11`

- [An empty map says no node has an identity](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B12`

- [The codes come from the map's identity field](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-X01`

- [Without a name or a map the command fails and says what to do](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-E01`

- [The list refuses a project without config or without map](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-E02`

- [A second check in the same process judges only its own map](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B13`

- [The length check points each divergence to anchors recode, and there is no --fix](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B14`

- [A name shaped like a code also gets that code's status](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B15`

- [A file's own code is taken](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B16`

- [A suggested code is reserved](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B17`

- [A dry run suggests without reserving](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B18`

- [A reservation is released](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B19`

- [A demand's code is taken](layers/comando.md#cdcmc--codecommand--a-new-unit-gets-an-identity-code-that-no-other-unit-in-the-map-already-owns-and-the-codes-in-use-are-listed-from-the-map) `CDCMC-B20`

- [The subject is the first line that is neither blank nor a comment](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B01`

- [Messages git generates pass](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B02`

- [A conventional subject passes, with an optional scope and break mark](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B03`

- [A type with an uppercase letter or outside the closed list is refused](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B04`

- [An empty scope is refused](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B05`

- [A subject over the limit is refused and the diagnosis points to the body](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B06`

- [A subject ending in a period is refused](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B07`

- [Each defect gets its own diagnosis](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B08`

- [A capital letter at the start of the subject is allowed](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B09`

- [The rejection names the subject, teaches the format and lists the types](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B10`

- [An empty or comment-only message passes](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B11`

- [Checks run in order and only the first defect is reported](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B12`

- [A type with nothing after the colon is refused](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B13`

- [The subject limit counts characters, not bytes](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B14`

- [A subject with no space after the colon is refused](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B15`

- [The command only accepts or refuses](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-X01`

- [A message file that cannot be read fails naming the read](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-E01`

- [The Bug footer marks a fix of a defect that shipped](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B16`

- [The message is read from a file, from the standard input with -, or from --message](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B17`

- [The waivers are confronted with what the check will read: the marker's form, the gate, the code](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B18`

- [The declaration markers are confronted with the map and refuse a malformed one](layers/comando.md#cmmsc--commitmsg--the-commit-subject-is-confronted-with-the-format-the-changelog-will-read-before-the-commit-exists) `CMMSC-B19`

- [Build compiles from the tree, even what the map on disk does not know](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B01`

- [No-map-rebuild compiles against the map on disk and warns](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B02`

- [A dry run compiles without writing](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B03`

- [A hand-written page is skipped, kept and named](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B04`

- [Build with no template says there is nothing to compile](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B05`

- [Init writes the skeleton once and needs a map](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B06`

- [Duties answers for the project, a layer or a unit](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B07`

- [Duties without a declaration teaches the known kinds](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-B08`

- [Build never writes the map](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-X01`

- [Build without a config points at init](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-E01`

- [Duties without a config fails](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-E02`

- [No-map-rebuild without a map says so](layers/comando.md#dccmd--docscommand--the-documentation-is-compiled-from-the-specs-through-templates-against-a-map-rebuilt-from-the-tree) `DCCMD-E03`

- [A blank reason is refused](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B01`

- [The freeze writes two quoted lines on top and the file still loads](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B02`

- [The freeze is committed and pushed past refusing hooks](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B03`

- [No-push leaves the frozen file as a local change](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B04`

- [In github mode the freeze creates the rule and opens the issue](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B05`

- [No-ruleset skips the ruleset and still opens the issue](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B06`

- [Freezing twice changes nothing and shows the reason](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B07`

- [Each failing layer is a warning and the local brake holds](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B08`

- [The thaw undoes the three layers](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B09`

- [Thawing a project that is not frozen is a no-op](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B10`

- [With nothing on the remote the thaw removes nothing](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B11`

- [The deprecated Portuguese flag names still work](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B12`

- [A config that already declares enabled is frozen with a single key and still loads](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B13`

- [Freeze and thaw give back the file byte for byte](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-I01`

- [The configuration is never reserialized](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-X01`

- [Freeze and thaw refuse a project without config](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-E01`

- [A freeze with a scope is recorded in the doctrine and marks every place](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B14`

- [Without a doctrine the marks carry the reason, and what cannot be frozen is refused](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B15`

- [A recorded freeze gains a scope by its code](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B16`

- [Thawing a freeze removes its marks and its record, and nothing else](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B17`

- [The freezes are listed, each with its reason and places](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B18`

- [Before an edit, the agent is told a file is frozen, and the edit goes on](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B19`

- [A folder is frozen by a glob written to anchors.yaml](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B20`

- [A new file in a frozen folder is told before the edit](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B21`

- [The freezes section follows the project's language](layers/comando.md#frzex--freeze--the-project-is-stopped-in-three-layers-with-a-written-reason-and-thawed-by-undoing-exactly-those-layers) `FRZEX-B22`

- [The patterns match the map, the compiled docs and plan progress files only](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-B01`

- [The default output is one pattern per line](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-B02`

- [The re format is one valid alternation](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-B03`

- [The dot of a path matches only a literal dot](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-B04`

- [Both forms carry the same patterns](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-I01`

- [The command only names the derived files](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-X01`

- [A directory without anchors.yaml is refused](layers/comando.md#gnptg--generatedpaths--the-product-names-the-files-it-derives-so-a-conflict-in-them-is-rebuilt-not-merged) `GNPTG-E01`

- [Without answers the command only asks](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B01`

- [The given answers reach the configuration](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B02`

- [A false flag is a deliberate no](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B03`

- [The github workflow carries the repository and labels](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B04`

- [One invalid answer refuses the whole set](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B05`

- [Defaults writes when asked to](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B06`

- [Layers prunes the other code layers](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B08`

- [The success document names the file and the next step](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B09`

- [Either the whole set is written or nothing is](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-I01`

- [The non-interactive mode never prompts](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-X01`

- [A malformed governs rule is refused with the expected form](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-E01`

- [The governs rules reach the configuration, one rule per tag](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B10`

- [CONTRIBUTING.md is seeded when absent, and an existing one is left as it is](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B11`

- [Seeding the gates tells to write gate steps in the project's language](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B12`

- [The agents' entry files are seeded beside the contributing guide](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B13`

- [What init writes passes its own gates](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B14`

- [--watch writes what to watch, or not](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B15`

- [Defaults does not answer the decisions only the user makes](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B16`

- [The configuration is born in the current format, its floor the release that wrote it](layers/comando.md#inint--initnoninteractive--the-init-that-an-agent-answers-with-flags-it-asks-in-json-and-writes-only-a-complete-valid-set-of-answers) `ININT-B17`

- [An existing config is kept when the overwrite is not confirmed](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B01`

- [A ready repository makes the git step silent](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B02`

- [Without git the step warns and the init goes on](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B03`

- [Declining git names what stays off](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B04`

- [Accepting git leaves a repository with HEAD](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B05`

- [An existing gitignore is kept](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B06`

- [A failed git initialization is reported and names the fix](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B07`

- [The findings report only what exists on disk](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B08`

- [The DISCOVER step is silent when the phase already happened](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B09`

- [An AI operator gets the DISCOVER work order](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B10`

- [A person without a known AI gets the prompt to paste](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B11`

- [A detected AI is opened in the root with the prompt, or declined for the step-by-step](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B12`

- [Non-interactive routes to the JSON mode](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B14`

- [The header guide is seeded in guides/ when the project has no guide directory](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B16`

- [The default gates are offered only when the chosen artifacts have any, and accepted ones are written](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B17`

- [A project with no code, spec, feature or test is announced as new](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B18`

- [The code-layer question is asked only when there are code layers, and a new project is told to declare them later](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B19`

- [Each guide found is asked which tag it governs](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B20`

- [A prompt that cannot run makes the init write nothing](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-I01`

- [Git is never initialized nor committed without a yes](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-X01`

- [The no-terminal error offers the non-interactive mode](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-E01`

- [End of input in line mode is refused, not taken as the defaults](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-E02`

- [--preset is refused with the reason, and nothing is written](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B21`

- [The code-layer question is preceded by the note on layers](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B22`

- [CONTRIBUTING.md is seeded when absent, and an existing one is shown, not touched](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B23`

- [The family's coverage hint is printed](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B24`

- [Accepting the gates tells to write gate steps in the project's language](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B25`

- [The wizard writes what to watch when asked](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B26`

- [The wizard writes the starting concerns when asked](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B27`

- [The wizard asks the work mode, how much the gates bar and up to which level, and writes the three](layers/comando.md#inwzn--initwizard--the-interactive-init-walks-a-person-from-an-unconfigured-directory-to-a-reviewed-anchorsyaml-and-writes-nothing-on-answers-nobody-gave) `INWZN-B28`

- [The hooks go where git looks for them](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B01`

- [A fresh install writes the four managed hooks, executable](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B02`

- [Foreign hooks are respected unless forced](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B03`

- [The hooks anchors wrote, old or new, are updated on reinstall](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B04`

- [The pre-commit refuses a commit while the remote is frozen](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B05`

- [A staged set with nothing governed passes the pre-commit](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B06`

- [A gate failure is deferred to the commit-msg, which blocks it](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B07`

- [The pre-push refuses a push while the remote is frozen](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B08`

- [The commit-msg refuses a subject the message check refuses](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B09`

- [The pre-push refuses a binary older than the remote's minimum version](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B10`

- [The merge drivers are registered in git config and .gitattributes](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B11`

- [Reinstalling never duplicates an attribute line nor damages the user's lines](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-I01`

- [A hook the user wrote is never replaced without --force](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-X01`

- [A directory without anchors.yaml gets no hook](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-E01`

- [Outside a repository the error explains what needs git](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-E02`

- [The pre-push warns when the remote map was written by another version](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B12`

- [The installed hooks run on a real commit, on every system](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B13`

- [The agent's hook goes into the project's Claude Code settings](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B14`

- [The agent's hook goes into the user's own settings](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B15`

- [The hooks speak the project's language](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B16`

- [The installed hooks refuse a commit, and a merge commit, on a branch the flow protects](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B17`

- [The pre-push confronts the push's review](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B18`

- [In a worktree the pre-commit defers to the commit-msg](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B19`

- [The Anchors plugin is recommended in the project's settings](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B20`

- [The native tools that write are denied for the MCP files tools](layers/comando.md#inhkn--installhooks--the-git-hooks-that-confront-every-commit-and-push-with-the-gates-and-the-freeze-installed-without-taking-a-hook-the-user-wrote) `INHKN-B21`

- [The latest runs in text](layers/comando.md#jrnle--journalcommand--anchors-journal-the-runs-of-anchors-commands-here) `JRNLE-B01`

- [The runs after a cursor as anchors.journal/v1](layers/comando.md#jrnle--journalcommand--anchors-journal-the-runs-of-anchors-commands-here) `JRNLE-B02`

- [The journal's folder](layers/comando.md#jrnle--journalcommand--anchors-journal-the-runs-of-anchors-commands-here) `JRNLE-B03`

- [A run file that cannot be read fails the listing](layers/comando.md#jrnle--journalcommand--anchors-journal-the-runs-of-anchors-commands-here) `JRNLE-E01`

- [anchors load shows the capacity, what is in use, the runs holding the machine and the runs waiting, and which waited past their limit](layers/comando.md#ldcms--loadcommand--what-the-machine-lends-its-runs-and-who-holds-it) `LDCMS-B01`

- [The load as JSON, for another machine to read](layers/comando.md#ldcms--loadcommand--what-the-machine-lends-its-runs-and-who-holds-it) `LDCMS-B02`

- [The disk the project holds, measured and said](layers/comando.md#ldcms--loadcommand--what-the-machine-lends-its-runs-and-who-holds-it) `LDCMS-B03`

- [The disk is cleared, dry first](layers/comando.md#ldcms--loadcommand--what-the-machine-lends-its-runs-and-who-holds-it) `LDCMS-B04`

- [The project's processes and the machine, with their limits](layers/comando.md#ldcms--loadcommand--what-the-machine-lends-its-runs-and-who-holds-it) `LDCMS-B05`

- [A place reached through a link is in use when a process works in it](layers/comando.md#ldcms--loadcommand--what-the-machine-lends-its-runs-and-who-holds-it) `LDCMS-B06`

- [initialize answers the server and its instructions](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B01`

- [The tools are listed with their schemas](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B02`

- [A call runs the command and answers its output](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B03`

- [--list prints the tools](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B04`

- [Bad messages are answered and the server goes on](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-E01`

- [A missing argument runs nothing](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-E02`

- [The project offers its groups of tools](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B05`

- [The guides are resources](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B06`

- [A long tool reports progress and stops when cancelled](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B07`

- [Many verdicts in one judge call](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B08`

- [The files tools run read, write and edit, and pass their result on as it is](layers/comando.md#mcspm--mcpserver--anchors-mcp-anchors-as-mcp-tools-over-stdio) `MCSPM-B09`

- [Both the map and the config reach the current format](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B01`

- [A missing file is reported and the other still migrates](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B02`

- [A file already current is reported as such](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B03`

- [The renamed keys are listed in alphabetical order with their counts](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B04`

- [A dry run reports without writing](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B05`

- [A real migration asks for the commit](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B06`

- [A second run changes nothing](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-I01`

- [The keys renamed are the migration package's](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-X01`

- [The command reminds of the commit and does not make it](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-X02`

- [Crossing format 5 rewrites the letters of plans, flows and actions](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B07`

- [Crossing format 7 widens the four-character codes and renames the files named by them](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B08`

- [Crossing format 7 gives every governed file a code of its own](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B09`

- [Crossing format 7 carries what each file was measured at to its new revision](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B10`

- [Crossing format 7 records each renamed code in anchors.renames.yaml](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B11`

- [Crossing format 7 turns a file carrying its spec's code into a ref with a code of its own](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B12`

- [Crossing format 7, a file that cannot be written fails the command, and a second run finishes it](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-E02`

- [Crossing format 7 refreshes the stamps a widened code broke](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B13`

- [Crossing format 7 dates every file it rewrote](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B14`

- [Crossing format 7 rewrites the rule codes cited in files the project does not govern](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B15`

- [Crossing format 7 rewrites a code only where it is cited as one, and lists the bare words it left](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B16`

- [The migration takes the dependencies out of the specs](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B17`

- [Taking the table out keeps what each spec proved](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B18`

- [The per-plan progress files are moved into anchors.progress.md](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B19`

- [Crossing format 8 writes the families' examples before the file codes](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B20`

- [Crossing format 9 moves the map's evidence to its signals file and names its nodes by key](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B21`

- [A progress file of format v1 is converted](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B22`

- [The migration moves the process flows to their new place](layers/comando.md#mgcmm--migratecommand--the-command-the-format-error-promises-bringing-the-map-and-the-config-up-to-this-binarys-format) `MGCMM-B23`

- [The modules Anchors has](layers/comando.md#mdlou--module--the-conformance-modules-their-gates-and-the-block-that-adopts-one) `MDLOU-B01`

- [The block that adopts a module](layers/comando.md#mdlou--module--the-conformance-modules-their-gates-and-the-block-that-adopts-one) `MDLOU-B02`

- [A module Anchors does not have](layers/comando.md#mdlou--module--the-conformance-modules-their-gates-and-the-block-that-adopts-one) `MDLOU-E01`

- [An unknown kind is refused](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B01`

- [The name and the output path are required](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B02`

- [A spec is born with a code no unit uses](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B03`

- [A feature or test takes its identity from the sibling spec, or warns it is orphaned](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B04`

- [Code pins the identity](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B05`

- [With and without are validated against the kind's sections](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B06`

- [A preset fixes the sections and their order, and extra sections follow](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B07`

- [A spec for a declarative layer is refused](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B08`

- [Section titles and bodies follow the project lexicon, then its language](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B09`

- [Features follow the project's Gherkin language, and a test body knows no language](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B10`

- [The unit regime tag comes from the project, or a visible placeholder](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B11`

- [The artifact is written where out says and never overwritten](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B12`

- [A plan is born tracked as a demand](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B13`

- [List-sections prints the menu, with presets only for specs](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B14`

- [The target layer is the one of the unit the artifact describes](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B15`

- [A refused new leaves nothing behind](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-I01`

- [A feature references the spec's identity instead of owning one](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-X01`

- [The help and the unknown-kind refusal name every kind, and --out is mandatory](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B16`

- [The new artifact enters the map at once](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B17`

- [A new artifact that refs its unit is born with a code of its own](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B18`

- [A rule section takes the title its letter lists alone, not one every letter shares](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B19`

- [The screen preset writes the four states of a unit that loads data and the failure of its load, under the titles of States and Errors](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B20`

- [Two sections of one letter never define the same code, and a section of the rules' letter with no title of its own goes inside the rules section the layer names](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B21`

- [No spec template writes a Dependencies section](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B22`

- [Any spec may write its budget in Limits](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B24`

- [A plan is born asking each declared concern](layers/comando.md#nwarn--newartifact--a-new-artifact-is-born-beside-its-unit-with-a-resolved-identity-and-the-sections-of-the-projects-ruler) `NWARN-B23`

- [The catalog holds seven kinds and each is born by new](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B01`

- [A markdown header is an HTML comment with the identity and placeholders](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B02`

- [A feature header opens with the Gherkin language line](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B03`

- [A test header uses the line comment of the output file](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B04`

- [Every section realizes only canonical rule letters](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B05`

- [The test body is an instruction, in no language's syntax](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B06`

- [Every test body carries the first scenario code of the unit](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B07`

- [Each spec preset is an ordered set of catalog sections](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B09`

- [Product doctrine has its own sections and no layer](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B10`

- [The catalog ties rules to what they use](layers/comando.md#nwtmn--newtemplates--the-catalog-of-artifact-skeletons-which-kinds-exist-their-headers-their-sections-and-the-presets-that-pick-them) `NWTMN-B12`

- [can-run passes a stage on its branch when every requirement holds, naming each, and refuses it otherwise](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B01`

- [passed: asks whether the head the sha was merged from passed that stage; from: whether it came from that head](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B02`

- [record runs verify: and records the stage's outcome on the sha as a commit status](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B03`

- [run confronts the stage, runs its run: and its verify:, and records the outcome](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B04`

- [A stage the configuration does not declare does not run](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-E01`

- [A stage with no branch or sha, by flag or environment, does not run](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-E02`

- [A requirement GitHub cannot answer refuses the stage; a stage with no verify: is not recorded](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-E03`

- [passed: holds when the sha itself carries the stage's success, before asking the head it was merged from](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B05`

- [can-run answers version: and contains: on the stage's sha, same_as_passed against the commit that passed the stage](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B06`

- [record of a stage that releases writes its release once the stage passed](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B07`

- [A list inside any: is a path that holds when all of its requirements do, and a refusal names why each path failed](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B08`

- [A stage whose when: the merge leaves out is skipped, and one it touches is confronted](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B09`

- [A stage's outcome, passed or failed, goes where the project routes it](layers/comando.md#pplni--pipeline--ask-whether-a-stage-may-run-and-record-that-it-passed) `PPLNI-B10`

- [radar writes each ADR's table between its markers, says the one with none, and writes nothing twice](layers/comando.md#rdrax--radar--write-each-adrs-radar-table-from-its-data) `RDRAX-B01`

- [A map that cannot be read fails the command](layers/comando.md#rdrax--radar--write-each-adrs-radar-table-from-its-data) `RDRAX-E01`

- [radar writes the chart a radar names](layers/comando.md#rdrax--radar--write-each-adrs-radar-table-from-its-data) `RDRAX-B02`

- [--recalc says the decisions to revisit and writes nothing](layers/comando.md#rdrax--radar--write-each-adrs-radar-table-from-its-data) `RDRAX-B03`

- [The root receives the operation commands](layers/comando.md#oprgp--opsregister--the-operation-commands-reach-the-cli-through-one-registration-point) `OPRGP-B01`

- [Each operation command is registered exactly once](layers/comando.md#oprgp--opsregister--the-operation-commands-reach-the-cli-through-one-registration-point) `OPRGP-I01`

- [The registration adds commands and nothing else](layers/comando.md#oprgp--opsregister--the-operation-commands-reach-the-cli-through-one-registration-point) `OPRGP-X01`

- [A stage that releases writes, when it passes, its product's tag on the sha and the tag's Release with the changelog since the release before](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-B01`

- [A tag already on the sha is a rerun: only a missing Release is written](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-B02`

- [A tag on another sha, a version the sha cannot give, or GitHub not answering fails the record, recorded as failure](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-E01`

- [A tag or a Release GitHub does not write, a ref it answers unread, a release it does not say, or no gh, fail the record naming the step](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-E02`

- [A tag of the product the scheme cannot read stops the release body](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-E03`

- [A stage on a branch that labels its tag releases the next prerelease GitHub does not hold, and a rerun the one already on its sha](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-B03`

- [A changelog longer than GitHub keeps is cut at the last whole line that fits, saying how many lines were left out](layers/comando.md#rltgr--releasetag--the-tag-and-the-github-release-a-stage-that-releases-writes) `RLTGR-B04`

- [remote list says each machine, its role, and its Anchors version](layers/comando.md#rmteo--remote--run-a-projects-command-on-another-machine-you-keep-and-bring-its-reports-back) `RMTEO-B01`

- [remote run brings back the declared reports the run changed, each with the command that ingests it at the commit sent](layers/comando.md#rmteo--remote--run-a-projects-command-on-another-machine-you-keep-and-bring-its-reports-back) `RMTEO-B02`

- [A machine not declared is refused naming the declared ones](layers/comando.md#rmteo--remote--run-a-projects-command-on-another-machine-you-keep-and-bring-its-reports-back) `RMTEO-E01`

- [remote run says what the run left there](layers/comando.md#rmteo--remote--run-a-projects-command-on-another-machine-you-keep-and-bring-its-reports-back) `RMTEO-B03`

- [The roadmap as a person reads it](layers/comando.md#rdcmr--roadmapcommand--anchors-roadmap) `RDCMR-B01`

- [The roadmap as JSON](layers/comando.md#rdcmr--roadmapcommand--anchors-roadmap) `RDCMR-B02`

- [The help explains the dates](layers/comando.md#rdcmr--roadmapcommand--anchors-roadmap) `RDCMR-B03`

- [With no map the roadmap says how to build it](layers/comando.md#rdcmr--roadmapcommand--anchors-roadmap) `RDCMR-E01`

- [A decision without a date is refused](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B01`

- [An unknown role or answer is refused naming it](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B02`

- [Declaring a role records it with the agent and the date](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B03`

- [The escalated-cards answer is recorded with the agent and the date](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B04`

- [The role is asked on the terminal when not given](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B05`

- [An unclear reply is asked again and never assumed](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B06`

- [Show lists the role's capabilities](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B07`

- [Show without a role teaches how to declare one](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-B08`

- [A role declaration leaves one source for the escalated-cards question](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-I01`

- [The decisions go to the local settings file](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-X01`

- [A closed input fails instead of assuming no](layers/comando.md#stcms--settingscommand--one-agents-local-decisions-declared-with-a-date-and-kept-out-of-the-projects-configuration) `STCMS-E01`

- [List shows the ids of a state and points pending ones at show](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-B01`

- [Show prints the reason and the diff, or says it was not found](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-B02`

- [A dry run only checks the patch](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-B03`

- [Apply patches the file and then approves with a default reason](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-B04`

- [Rejecting needs a reason and keeps the record](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-B05`

- [A failed apply leaves the file and the state as they were](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-I01`

- [The command decides only suggestions others proposed](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-X01`

- [A stale patch fails before touching anything](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-E01`

- [Outside git the failure names the suggestion patch](layers/comando.md#sgcms--suggestcommand--the-proposed-fixes-are-listed-shown-applied-or-rejected-and-every-decision-keeps-its-record) `SGCMS-E02`

- [Only github mode is accepted and the first PR is required](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B01`

- [A leading # on a PR number is dropped](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B02`

- [The card cites both PRs and cards and asks for the best of each](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B03`

- [A one-sided card says the other side is missing and where to look](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B04`

- [The card is labelled for the board and under each origin card](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B05`

- [Each PR is commented and closed and each origin card is pointed at the new card](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B06`

- [Each failed link is a warning and the command succeeds](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B07`

- [The closing line names only the PRs actually closed](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B08`

- [A dry run shows the card and changes nothing](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B09`

- [The card follows the project language](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-B10`

- [No PR is closed unless the synthesis card exists](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-I01`

- [The card never picks a side](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-X01`

- [A card that cannot be opened fails with the host's message](layers/comando.md#sycms--synthesizecommand--two-pull-requests-in-content-conflict-become-one-card-that-asks-for-the-best-of-each-and-every-end-points-at-it) `SYCMS-E01`

- [The command shows the sources, the release, the branch's rule and the next version](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B01`

- [The latest release is the highest version of the product, not the last name](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B02`

- [JSON prints the state with the commits classified](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B03`

- [Bump writes the strategy's version into every source, and only the version](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B04`

- [Bump raises a part, or writes the version given](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B05`

- [Bump to the version the sources hold writes nothing](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B06`

- [A single product needs no name, and the current branch decides](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B07`

- [No block, an unknown product, or several products without a name](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-E01`

- [A detached HEAD needs a branch named](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-E02`

- [Sources that disagree or a tag the scheme cannot read stop the command](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-E03`

- [Bump refuses a version that does not move forward, and writes nothing](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-E04`

- [A branch's range shows with its rule, and bump refuses a version outside it](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B08`

- [With the intents strategy, the next version is the latest release raised by the largest bump of the product's intents](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B09`

- [promote takes the version the branch carries at its head, or its release with no source, and fails naming a branch it cannot read](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B10`

- [script prints the version, reading the product's state on its stdin; a script that fails or prints nothing decides nothing](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B11`

- [A labelled branch shows its next prerelease, one above the tags; bump writes it where the label goes; a prerelease is not the latest release](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B12`

- [after_bump runs in the root once every source was written, with the product and the version; when it fails the command says the sources were written](layers/comando.md#vrsni--versioncommand--a-products-version-its-latest-release-and-the-next-version-its-branch-asks-for) `VRSNI-B13`

- [release_pr pushes anchors/release/<product> with the bump, the release's blocks and the intents consumed, and opens its pull request into the branch](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-B01`

- [A rerun updates the open pull request, and once the release is on the branch there is nothing to propose](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-B02`

- [Nothing to release opens nothing](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-B03`

- [commit confirms the sources hold the version the branch asks for, and refuses otherwise](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-B04`

- [build writes the version into the workspace's sources, commits nothing, and prints version and tag, into $GITHUB_OUTPUT too](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-B05`

- [A per_version output gets the release's file, named by format.file, in place of the unreleased one, and intents consumed by delete are gone](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-B06`

- [release_pr of a product with no source, a branch that never versions, or no gh fails naming why](layers/comando.md#vrapv--versionapply--the-version-the-branch-asks-for-brought-into-the-repository) `VRAPV-E01`

- [fresh holds for a version above every release — the tags and what released: lists — and refuses one released or below](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B01`

- [listed holds when the file at the sha has an entry for the version matching where, and names the listing when it has not](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B02`

- [same_as_passed holds when the sha carries the version the commit that passed the stage carried](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B03`

- [expected holds when the version is the one the branch's strategy computes; manual asks it be fresh, none refuses](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B04`

- [A branch's range bounds the version whatever is asked: from_base keeps the release the branch was cut from](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B05`

- [contains holds when the head of the branch on the remote is an ancestor of the sha, and names the commits missing when it is not](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B06`

- [The version is read at the sha, not in the working tree](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B07`

- [A branch the remote does not have, or a version the sha cannot give, fails the requirement naming it](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-E01`

- [expected takes a prerelease of the computed version on a branch whose label goes into the sources](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B08`

- [A key of released: that is not a version stops fresh pointing to skip:, and skipped it is no release](layers/comando.md#vrrqv--versionrequirement--what-a-stage-asks-of-the-version-its-sha-carries-and-of-the-fixes-it-contains) `VRRQV-B09`

- [The flows as a person reads them](layers/comando.md#wrcma--workflowcommand--anchors-workflow) `WRCMA-B01`

- [The flows as JSON](layers/comando.md#wrcma--workflowcommand--anchors-workflow) `WRCMA-B02`

- [The flows as the block to paste](layers/comando.md#wrcma--workflowcommand--anchors-workflow) `WRCMA-B03`

- [A configuration that does not load is refused](layers/comando.md#wrcma--workflowcommand--anchors-workflow) `WRCMA-E01`

- [Each part is the document its command writes, and a part with none is in errors](layers/comando.md#clpnc--clipanel--what-a-projects-panel-reads-written-in-one-process-each-part-in-its-own-commands-protocol) `CLPNC-B01`

- [The parts are chosen](layers/comando.md#clpnc--clipanel--what-a-projects-panel-reads-written-in-one-process-each-part-in-its-own-commands-protocol) `CLPNC-B02`

- [A part runs as a part of the panel](layers/comando.md#clpnc--clipanel--what-a-projects-panel-reads-written-in-one-process-each-part-in-its-own-commands-protocol) `CLPNC-B03`

- [A changed rule reaches its tests](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B01`

- [A changed region reaches its tests, and a change outside reaches the closure](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B02`

- [A changed test runs whole, and a frozen file reaches nothing](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B03`

- [The tests are printed for the runner](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B04`

- [With no tests source, the test files are printed](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B05`

- [An unknown format is refused](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-E01`

- [A named file with no change since the last commit is read whole](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B06`

- [A test file reached whole whose titles cannot be read is still listed](layers/comando.md#aftsf--affectedtests--which-tests-to-run-for-what-changed-by-rule-and-region-where-the-project-declares-them) `AFTSF-B07`

- [The brief says the branch and how many gates run there](layers/comando.md#brfie--brief--where-a-session-stands-in-a-few-lines) `BRFIE-B01`

- [The brief names where the branch merges and how to check it as the merge will](layers/comando.md#brfie--brief--where-a-session-stands-in-a-few-lines) `BRFIE-B02`

- [The brief says the versions and warns when they differ](layers/comando.md#brfie--brief--where-a-session-stands-in-a-few-lines) `BRFIE-B03`

- [The brief asks to name the session](layers/comando.md#brfie--brief--where-a-session-stands-in-a-few-lines) `BRFIE-B04`

- [The brief in JSON](layers/comando.md#brfie--brief--where-a-session-stands-in-a-few-lines) `BRFIE-B05`

- [The brief says where the work was](layers/comando.md#brfie--brief--where-a-session-stands-in-a-few-lines) `BRFIE-B06`

- [The plan is the timed files fastest first, then the untimed](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B01`

- [Batches take what fits and then the untimed one by one](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B02`

- [A batch still running at the deadline is stopped with its group](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B03`

- [A budget runs batches fastest first and reports what ran and what was left](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B04`

- [A mutation budget runs one file per batch and records its time](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B05`

- [A failed batch does not stop the budget](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B06`

- [What the budget cannot run is refused before anything runs](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B07`

- [The plan holds only the suite's own files](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B08`

- [A budget without a map is refused saying to build it](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-E02`

- [A budget batch's coverage is taken for no code file, the whole measurements left as they were](layers/comando.md#bdgtu--budgetrun--run-a-suites-files-fastest-first-until-a-time-budget-is-spent) `BDGTU-B09`

- [The full sweep confronts every node of the map](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B01`

- [The incremental check confronts only the impact path of the change](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B02`

- [The tests that stamp a changed module enter its impact path](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B03`

- [The pieces of the changed file's unit enter its impact path, for a Go unit as for a TypeScript one](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B70`

- [Changed paths are normalised to the map's form](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B04`

- [Files the project does not govern are recognised as not governed](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B05`

- [An ungoverned file does not taint a batch](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B06`

- [A plan's progress companion is not governed](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B67`

- [Phase and category select the gates charged](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B07`

- [A gate without skip_on runs in both perspectives](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B08`

- [A gate that skips the change perspective runs only on the full sweep](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B09`

- [A gate that skips the full sweep runs only on changed files](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B10`

- [A gate that skips both perspectives is switched off](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B11`

- [A commit message marker with a reason waives a gate](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B12`

- [A waiver in the environment drops the gate and says why](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B13`

- [The deterministic mode drops the judgment gates](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B14`

- [The issue policy follows the workflow mode](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B15`

- [The confronted edges are stamped at the current revisions](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B16`

- [The no-record mode leaves the map untouched](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B17`

- [A blocking failure is filed only when issues are on](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B18`

- [Passes resolve, decisions and debts open in their folders](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B19`

- [The full check closes the violations it did not reproduce](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B20`

- [A record that fails is warned about and the check still reports](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B72`

- [When the check writes no issue it says why](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B75`

- [In github mode the issues go to the board, never to the local folders](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B76`

- [The record summary counts what the record did](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B77`

- [A pending judgment becomes one task in the local queue](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B21`

- [A judge task suggests the review stage, a verb the work command composes](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B69`

- [A queued judgment bars the incremental check only](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B22`

- [The check says how many judgments it queued, and nothing when it queued none](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B73`

- [Stale judge tasks leave the queue](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B23`

- [An incremental check keeps the judgments it did not look at](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B24`

- [A judge task is read back as the gate that queued it even when another gate's name prefixes it](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B68`

- [In github mode the brief is printed without recording and nothing is queued](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B25`

- [The judgment brief names every target](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B26`

- [The judgment brief carries the question and the guide](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B27`

- [The judgment brief groups the targets by gate](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B28`

- [The judgment brief says who judges](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B29`

- [The judgment brief lists ten targets per gate and counts the rest](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B30`

- [With nothing awaiting judgment there is no judgment brief](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B71`

- [Governed files missing from the map make a stale-map warning](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B31`

- [Nodes edited after the map build are warned about on the incremental check](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B32`

- [A map written by another version is warned about](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B33`

- [A map with no writer version raises no warning](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B34`

- [A declared gate with nothing to measure is named](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B35`

- [The local backlog is printed on the full local sweep only](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B36`

- [Governance tips appear on the full sweep only](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B37`

- [With no governance tip the full sweep prints neither a tip nor the pointer to the doctor](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B74`

- [The report is mirrored to a file](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B38`

- [A blocking failure exits 1 with the mirror complete](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B39`

- [The name column fits the longest name](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B40`

- [Each counter column has its own width](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B41`

- [The always-present columns are at least one wide](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B42`

- [Without drift the drift column does not exist](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B43`

- [The indeterminate counter is the skipped and pending less the drift](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B78`

- [An empty drift cell is measured in terminal columns](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B44`

- [A clean gate has nothing pending of any kind](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B45`

- [The default table shows the clean gates](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B46`

- [Only-issues omits the clean gates and counts them](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B47`

- [Show-drift lists every drift item](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B48`

- [Show-drift is not cut by the size of the scan](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B49`

- [Without show-drift only the counter appears](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B50`

- [A small scan lists the reason of each skip](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B51`

- [A large scan does not list the skip reasons](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B52`

- [The legend explains only the symbols used](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B53`

- [A repeated drift reason is written once with its targets](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B54`

- [Distinct drift reasons stay target by target](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B55`

- [The drift heading counts items and gates](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B56`

- [The findings heading counts every kind](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B57`

- [The findings heading adds the pending items that bar to the listed count](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B57`

- [Each failure is listed with its detail, and no finding means no findings heading](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B82`

- [The verdict line says what is still open](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B58`

- [A clean informative gate is named as ready to become blocking](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B83`

- [Occurrences of a detail are printed one per line](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B59`

- [Two occurrences already break](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B60`

- [A single occurrence stays whole](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B61`

- [A glued semicolon does not break](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B62`

- [A long list of items breaks one per line](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B63`

- [A short sentence with commas stays whole](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B64`

- [Long prose with commas stays whole](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B65`

- [A list of paths still breaks](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B66`

- [The time table counts each gate's targets and aligns its columns](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B79`

- [The slowest targets are listed slowest first, and only when a time was recorded](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B80`

- [Times are rounded to what a decision needs](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B81`

- [Declaring a perspective does not change the cost axis](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-I01`

- [The version warning compares names by equality](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-I02`

- [The skip column does not move with or without drift](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-I03`

- [The stale-map warning does not bar the check](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-X01`

- [The check without configuration fails](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E01`

- [A project with no gate has no pipeline](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E02`

- [The check without a map points at the map build](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E03`

- [A waiver without a reason is refused](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E04`

- [The check with no scope is refused](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E05`

- [A governed file outside the map bars the check](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E06`

- [A path on neither disk nor map is an error](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E07`

- [A judgment gate's guide URL that answers nothing fails the check](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E08`

- [An argument that names no file is refused, naming it](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E09`

- [The check's stamps do not erase what another process wrote meanwhile](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B84`

- [The index flag reads what the commit records](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B85`

- [--index with no scope judges the staged files](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B86`

- [Under --index the date is judged by what the commit records, in every staging state](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B87`

- [Under --index a file the index does not have is not judged](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B88`

- [A check with no phase leaves out a gate declared for manual alone](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B89`

- [The check says how many targets of its scope are to review](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B90`

- [A full sweep names the catalog gates missing over the declared layers](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B91`

- [A gate this run leaves out is still declared](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B92`

- [The catalog line leaves out a gate that would only wait for its premise](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B93`

- [The files check --fix repaired keep their evidence, the line-level signals only when no line moved](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B94`

- [Anchors' own files in a change have nothing to confront](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B95`

- [The findings point to the gate's guide](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B96`

- [--show-skips lists every indeterminate by gate and reason](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B97`

- [A partial scan does not say a gate with targets in the map has nothing to measure](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B98`

- [A spec whose header names its unit's layer brings the pieces that layer's override names](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B99`

- [Awaited decisions show in their own column and list, with who decides, apart from the divergences](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B100`

- [The files after the flags join --changed](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B101`

- [The check says the waivers that spared nothing](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B102`

- [The check takes the override of the branch it confronts and says it](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B103`

- [A changed file whose evidence held brings its dependents and climbs no further](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B104`

- [A folder after the flags names the governed files it holds](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B105`

- [--base auto takes the base the branch left](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B106`

- [--base auto takes the base the pull request names](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B107`

- [A branch the flow sends nowhere is judged by its last commit](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B108`

- [--base with another scope, or a base the clone lacks, is refused](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E10`

- [With fail-fast, the gates run cheapest group first and stop at the first group that blocks](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B109`

- [The check says the resources past a declared limit](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B110`

- [Each gate's outcome is published as a commit status](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B114`

- [The CI's result read back as the last check](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B115`

- [A changed guide's judgments are queued a batch at a time](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B113`

- [The last check is kept and read without running the gates](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B112`

- [An incremental check is barred only by its own targets' judgments](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B111`

- [The scope of many changed files shares one selection](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B116`

- [A CI note keeps the check's whole result, its findings capped per gate and the rest counted](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B117`

- [--last --ci reads the CI's note of the commit first, findings included](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B118`

- [With a ledger, the note goes to it and is read from it, and origin holds none](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B119`

- [--as judges with another branch's gates, and --as base with the base's](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B120`

- [--as base without --base is refused](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E12`

- [--gate runs only the gates named, and lists their findings](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B121`

- [--gate naming no gate of the run is refused](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-E11`

- [--summary counts the findings by gate and by file instead of listing each](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B122`

- [--only-blocking lists only what bars](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B123`

- [--branch-waivers reads the waivers of every commit of the branch, not only the top one's](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B124`

- [ready judges what the branch changed with its target's gates, counted](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B125`

- [A check names where its result takes the work](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B126`

- [Only a blocking gate's pending judgment bars the commit](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B127`

- [A check with another branch's gates reports and stamps nothing](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B128`

- [check --changed alone checks what the worktree changed](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B129`

- [The check shows what bars and counts the rest](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B130`

- [The map and its signals among the files are skipped, even when only the index holds them](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B131`

- [Only the judgments the change made pending bar it](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B132`

- [The CI's result read is kept by commit, and given offline or when the forge does not answer, with when it was read](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B133`

- [A judgment per edge queues the places to read](layers/comando.md#cgpch--checkgatepipeline--confronts-the-maps-nodes-against-the-declared-gates-records-the-verdicts-and-reports-the-profile) `CGPCH-B134`

- [The scenarios of one spec are listed as proven or not](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B01`

- [A code another unit owns, cited in prose, is not a declared scenario](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B02`

- [The requirements counted are the ones scenario-coverage reads](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B03`

- [A spec changed since ingestion flags its signal as stale](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B04`

- [A spec with no scenario code has nothing to cover](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B05`

- [The panorama answers by scenario, by line and by mutation](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B06`

- [Every measured file above the threshold is said with the count, survivors included](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B07`

- [Each panorama section shows at most fifteen entries and counts the rest](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B08`

- [The changed lines are crossed with the coverage report](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B09`

- [A diff with no instrumented line has nothing to cover](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B10`

- [Changed lines covered below the threshold fail the diff coverage](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B11`

- [The delta with no drop says so and counts the improvements](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B12`

- [A file that lost line coverage fails the delta](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B13`

- [The diff coverage lists the changed files in path order, and resolves a path matching several coverage entries always to the same one](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B14`

- [Nothing measured is never reported as nothing below the threshold](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-I01`

- [The diff coverage needs no map](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-X01`

- [The coverage command without a map points at the map build](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-E01`

- [A spec outside the map is refused](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-E02`

- [The diff coverage without a coverage report is refused](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-E03`

- [A coverage report that cannot be read fails the diff coverage](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-E04`

- [A git diff outside a repository explains why and offers the diff file](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-E05`

- [A diff file that cannot be read fails the diff coverage](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-E06`

- [The report counts a rule proven by all its variants](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B15`

- [The coverage leaves frozen parts out](layers/comando.md#cvcmc--coveragecommand--answers-the-confidence-questions-from-the-ingested-signals-by-scenario-by-line-of-the-diff-and-the-delta) `CVCMC-B16`

- [A page left out of date is compiled and staged](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-B01`

- [With the tree ahead, the page goes straight into the index](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-B02`

- [Nothing to compile, nothing staged](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-B03`

- [A page written by hand, or one git ignores, is never touched](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-X01`

- [Nothing outside docs is written or staged](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-X02`

- [After the sync the gate finds the pages up to date](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-I01`

- [A template that does not compile comes back as an error](layers/comando.md#dcsyn--docssyncforcommit--the-commit-carries-the-pages-its-specs-produce) `DCSYN-E01`

- [The diagnosis is printed grouped by the check that found it](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B01`

- [A group with any warning is marked as a warning](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B02`

- [A report with no finding says the ecosystem is sound](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B03`

- [The fix outside the github mode does nothing](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B04`

- [The fix in github mode seeds the workflow pipelines](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B05`

- [The fix protects the declared branches and skips one that does not exist](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B06`

- [The fix disables an approval requirement the author cannot satisfy](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B07`

- [The fix ensures the state labels and says the board is optional](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B08`

- [The protection body carries every required field and the approvals](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B09`

- [The pipelines check in local mode has nothing to check](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B10`

- [Missing pipelines are named and CI continues by default](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B11`

- [A project that declared stale pipelines as blocking fails the check](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B12`

- [The pipelines check reads the project named by the root flag](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-B13`

- [The diagnosis never fails the doctor](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-I01`

- [Running the fix twice changes nothing the second time](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-I02`

- [The fix never creates a board](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-X01`

- [The orphan local queue and delivery records are warned about and kept](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-X02`

- [The doctor without configuration fails](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-E01`

- [The doctor without a map fails](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-E02`

- [The fix without gh refuses before seeding anything](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-E03`

- [The fix with gh not logged in refuses before seeding anything](layers/comando.md#dctra--doctorcommand--the-global-health-x-ray-and-the-repair-of-the-github-mode-environment) `DCTRA-E04`

- [A target judged against an older ruler is drift](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B01`

- [A judgment recorded with no ruler is listed as unrecorded](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B02`

- [A spec realizing a changed doctrine is drift](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B03`

- [A closed plan silent on a declared concern is drift](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B04`

- [A subject narrows the drift](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B05`

- [The drift as the phases of a revision plan](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B06`

- [The drift says nothing drifted, or lists each group with the way forward](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-B07`

- [With no map the drift says how to build it](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-E01`

- [An unreadable plan is skipped and the rest is listed](layers/comando.md#drftc--drift--the-work-done-under-a-directive-that-changed-since) `DRFTC-E03`

- [read prints the hashes, then the lines numbered](layers/comando.md#flpcs--fileopscommands--anchors-read-write-and-edit-a-projects-files-read-and-written-with-a-hash-in-between) `FLPCS-B01`

- [--json prints the result as the MCP tool gives it](layers/comando.md#flpcs--fileopscommands--anchors-read-write-and-edit-a-projects-files-read-and-written-with-a-hash-in-between) `FLPCS-B05`

- [write takes its content from a file or the flag, creating or overwriting](layers/comando.md#flpcs--fileopscommands--anchors-read-write-and-edit-a-projects-files-read-and-written-with-a-hash-in-between) `FLPCS-B02`

- [write with no content is refused](layers/comando.md#flpcs--fileopscommands--anchors-read-write-and-edit-a-projects-files-read-and-written-with-a-hash-in-between) `FLPCS-E01`

- [edit takes pairs for one file, or --file for each of several](layers/comando.md#flpcs--fileopscommands--anchors-read-write-and-edit-a-projects-files-read-and-written-with-a-hash-in-between) `FLPCS-B03`

- [The project's own and managed files are refused; the header date is set](layers/comando.md#flpcs--fileopscommands--anchors-read-write-and-edit-a-projects-files-read-and-written-with-a-hash-in-between) `FLPCS-B04`

- [The history is the notes of the branch's commits, newest first](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-B01`

- [A gate's history holds its counts and, when asked, its findings](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-B02`

- [The notes are fetched before they are read](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-B03`

- [Each commit is a line, and no note says how to keep them](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-B04`

- [A ref that names no commit is refused](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-E01`

- [A configuration that does not load fails the command](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-E02`

- [A note that does not read as a check's result is left out](layers/comando.md#hstry--history--the-cis-results-commit-by-commit) `HSTRY-E03`

- [The evidence moves to the current content with the reason](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B01`

- [A rebuilt map's lost evidence comes from HEAD](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B02`

- [Nothing to keep is said](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B03`

- [The contract stamps are refreshed under the same declaration](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B04`

- [A missing reason, file or map fails](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-E01`

- [The suites a later run did not replace come back from HEAD and are carried with the rest](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B05`

- [The scenarios of a changed rule, marked stale by the rebuild, are kept too](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B06`

- [The evidence kept survives a later change that proves nothing, as a header's date](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B07`

- [A mutation a later run did not replace comes back from HEAD and is carried with the rest](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B08`

- [A moved file's evidence comes from HEAD at its old path](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B09`

- [The map git holds at a commit or in the index reads its signal deltas over the base](layers/comando.md#kpevd--keepevidence--a-change-that-proves-nothing-new-keeps-the-files-evidence) `KPEVD-B10`

- [A suite's run holds a lease at the level its files' scope costs, released after; with no load: or with the queue off it holds none](layers/comando.md#ldoax--suiteload--a-suites-run-waits-for-the-load-queue-and-the-commit-hook-jumps-it) `LDOAX-B01`

- [The issues in todo and doing are counted, with the user-owned ones apart](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-B01`

- [The pending and claimed tasks are counted](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-B02`

- [A project with nothing open prints no backlog](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-B03`

- [Only the side that has something open gets its line](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-B04`

- [User-owned and past-window counts alone do not make a backlog](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-I01`

- [Reading the backlog changes no issue and no task](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-X01`

- [An issue folder that cannot be listed counts as zero](layers/comando.md#lcbcl--localbacklog--what-is-still-open-locally-after-a-full-check-said-in-two-lines) `LCBCL-E01`

- [where answers a rule and a unit](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-B01`

- [A unit is printed in short](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-B02`

- [refs prints definitions and uses with context](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-B03`

- [unit show answers in JSON](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-B04`

- [A long list stops at the limit](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-B05`

- [A stranger is refused with the way out](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-E01`

- [No map, no answer](layers/comando.md#lkspl--lookupcommands--anchors-where-anchors-refs-anchors-unit-show) `LKSPL-E02`

- [The committed map is the one a build of the commit makes](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B01`

- [A dated file keeps its proofs](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B02`

- [The index, not the tree](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B03`

- [An untracked map is left alone](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B04`

- [A map that cannot be written gives the error back](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-E01`

- [A file the commit does not change keeps the proofs HEAD had](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B05`

- [With the tree ahead of the commit, the map on disk stays the tree's](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B06`

- [What was measured after the last commit survives the next one](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B07`

- [A file the commit leaves as HEAD has it takes HEAD's measurement over one carried from the tree's edit](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B08`

- [A file the commit moves keeps its proof](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B09`

- [A file edited in the tree with comments alone keeps on disk its revisions and its measurement](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B10`

- [A plan the commit moves takes its demand along, and the progress file is staged when nothing else of it is unstaged](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B11`

- [What a commit measured goes to a delta of its own, and the base the branches share stays as HEAD has it](layers/comando.md#mpsyn--mapsyncforcommit--the-commit-carries-the-map-a-build-of-the-commit-makes) `MPSYN-B12`

- [A check's report holds the counts and the findings](layers/comando.md#msjsm--measurejson--what-check-and-doctor-found-as-versioned-contracts) `MSJSM-B01`

- [The doctor's report holds the map's size and the findings](layers/comando.md#msjsm--measurejson--what-check-and-doctor-found-as-versioned-contracts) `MSJSM-B02`

- [check --json and doctor --json write the report alone on stdout](layers/comando.md#msjsm--measurejson--what-check-and-doctor-found-as-versioned-contracts) `MSJSM-B03`

- [The branch's files when none is named](layers/comando.md#pstne--positioncommand--anchors-position-where-the-work-on-these-files-stands-now) `PSTNE-B01`

- [The position read from the project's map and last check](layers/comando.md#pstne--positioncommand--anchors-position-where-the-work-on-these-files-stands-now) `PSTNE-B02`

- [The position in text](layers/comando.md#pstne--positioncommand--anchors-position-where-the-work-on-these-files-stands-now) `PSTNE-B03`

- [A root that cannot be resolved fails](layers/comando.md#pstne--positioncommand--anchors-position-where-the-work-on-these-files-stands-now) `PSTNE-E01`

- [The card's marks in the position](layers/comando.md#pstne--positioncommand--anchors-position-where-the-work-on-these-files-stands-now) `PSTNE-B04`

- [A review is written to the reviews' file and committed alone](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B01`

- [A review with no verdict, two verdicts or no author is refused](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-E01`

- [The push asks an ok review of its commits](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B02`

- [The refs the hook gets say what the push sends](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B05`

- [Without push_review the push confronts nothing](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B06`

- [The push asks the judgments its changes reach](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B08`

- [The push asks the blocking gates to pass, with no waiver of a commit message](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B09`

- [Each ref a push sends is confronted as the override of its destination branch says](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B10`

- [When the push meets stale proofs, it says how many more the map has beyond it](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B11`

- [The refusal says each failing gate's own way through](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B12`

- [With push_review.dir each review is a file of its own and parallel branches merge](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B13`

- [The map's signals never make a commit owe a review](layers/comando.md#psrvp--pushreview--the-review-of-what-a-push-sends-recorded-by-whoever-pushes-and-confronted-by-the-pre-push-hook) `PSRVP-B14`

- [A statement is given, read from a file or named](layers/comando.md#qryue--querycommand--anchors-query) `QRYUE-B01`

- [The rows print as columns, or as anchors.query/v1](layers/comando.md#qryue--querycommand--anchors-query) `QRYUE-B02`

- [The named queries and the schema are listed](layers/comando.md#qryue--querycommand--anchors-query) `QRYUE-B03`

- [A parameter reaches the statement](layers/comando.md#qryue--querycommand--anchors-query) `QRYUE-B04`

- [An unknown name, a bad parameter or no statement is refused](layers/comando.md#qryue--querycommand--anchors-query) `QRYUE-E01`

- [The answer comes from the cache while nothing changed](layers/comando.md#qryue--querycommand--anchors-query) `QRYUE-B05`

- [The quality domain registers exactly its fifteen commands](layers/comando.md#qlcmq--qualitycommands--the-quality-domain-puts-its-thirteen-commands-under-the-root-command) `QLCMQ-B01`

- [Each quality command is reachable by its name](layers/comando.md#qlcmq--qualitycommands--the-quality-domain-puts-its-thirteen-commands-under-the-root-command) `QLCMQ-B02`

- [No two quality commands share a name](layers/comando.md#qlcmq--qualitycommands--the-quality-domain-puts-its-thirteen-commands-under-the-root-command) `QLCMQ-I01`

- [Registering the quality commands prints nothing](layers/comando.md#qlcmq--qualitycommands--the-quality-domain-puts-its-thirteen-commands-under-the-root-command) `QLCMQ-X01`

- [A single perspective is written to docs or to the chosen file](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B01`

- [The all command writes every perspective and an index into docs/anchors](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B02`

- [Every perspective of a configured project opens with the same header and closes with a footer](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B03`

- [The tests perspective merges execution by layer and warns about failures and stale signals](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B04`

- [The tests perspective counts only measured specs and lists the unproven scenarios](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B05`

- [The tests perspective lists the files below 70% of lines and the coverage regressions](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B06`

- [The tests perspective with nothing ingested says so in each section](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B07`

- [The quality perspective gives the verdict per gate and the divergences](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B08`

- [The structure perspective counts nodes by kind, the governance and the identity findings](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B09`

- [The configuration perspective lists what anchors.yaml declares and what it misses](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B10`

- [The issues perspective splits the open issues by who must act, and lists the tasks](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B11`

- [The inconsistencies perspective lists every health finding by check and the failing gates](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B12`

- [A finding section takes the findings of its check, caps the list at 25, and is absent when empty](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B13`

- [Without anchors.yaml the perspectives say what is missing instead of inventing](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B14`

- [An issue waiting on the user is listed only as the user's](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-I01`

- [Generating the reports leaves the map as it was](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-X01`

- [The reports without a map point at the map build](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-E01`

- [A destination that cannot be written fails the report](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-E02`

- [The reports leave frozen parts out](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B15`

- [The resources perspective says the machine, the disk and the processes](layers/comando.md#rprts--reports--markdown-perspectives-on-what-anchors-already-measures-written-into-docs) `RPRTS-B16`

- [A file is placed in one of four boxes](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B01`

- [The default takes stale below the minimum and never measured, and each flag opens a side](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B02`

- [A test file is stale through what it exercises and passes by its own layer](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B03`

- [A mutation result under load counts as stale and passes at the floor](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B04`

- [A test file belongs to the suite that ran it](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B05`

- [Support files and no_signal targets never run](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B06`

- [The run says what it selected and what it left out](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B07`

- [A suite without run_changed runs whole](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B08`

- [A selection that takes nothing runs nothing](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B09`

- [The selected files run in as few batches as the ceiling allows](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B10`

- [--all runs whole and does not combine with the other choices](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B11`

- [A suite with paths is handed only its own files](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B12`

- [A selective run without a map is refused](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-E01`

- [A file the gate does not confront is not run for it](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B13`

- [The tests of the rules a changed contract field reaches are taken](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B14`

- [A file edited since the map was built is read as it is now](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B15`

- [A frozen file is never run](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B16`

- [A test run takes every stale file by default](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B17`

- [A file the suite does not run is named as unproven](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B18`

- [A run that proved none of its files fails](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B19`

- [A time under a report no suite declares names no suite](layers/comando.md#slctn--runselection--a-run-takes-only-what-is-stale-and-below-the-minimum-unless-told-otherwise) `SLCTN-B20`

- [Expired test evidence is listed before the stale edges](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-B01`

- [Each expired evidence names why it expired](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-B02`

- [Stale edges are split into never validated and drifted](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-B03`

- [A map with every edge validated prints the clean message](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-B04`

- [An edge stamped at the current revisions is never listed](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-I01`

- [Listing the stale edges leaves the map unchanged](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-X01`

- [The stale command without a map points at the map build](layers/comando.md#steds--staleedges--lists-the-confrontation-debt-expired-test-evidence-and-stale-edges) `STEDS-E01`

- [With no test named, every test of the map is considered](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B01`

- [The missing stamp is written above the double and totalled](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B02`

- [The dry run says what it would write and writes nothing](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B03`

- [The refresh lists the doubles stamped against the old version with the block change](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B04`

- [The refresh of a file no double is stamped against says so](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B05`

- [A refreshed block with no HEAD version says there is nothing to compare](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B06`

- [The refresh in dry-run lists the doubles and writes nothing](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B07`

- [The block diff lists what left and what came, counting repeats](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B08`

- [Stamping twice writes nothing the second time](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-I01`

- [A divergent stamp is left as it is](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-X01`

- [The stamp command without configuration fails](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-E01`

- [The stamp command without a map points at the map build](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-E02`

- [A stamp whose anchor is gone is reported and not refreshed](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-E03`

- [A test of the map that cannot be read is reported and skipped](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-E04`

- [The refresh handed a test names the modules to refresh](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B09`

- [The refresh takes every file given after it, not only the first](layers/comando.md#stmpb--stampcommand--writes-the-missing-contract-stamps-on-test-doubles-and-refreshes-them-after-a-change) `STMPB-B10`

- [A directory with no git repository stops at git init](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B01`

- [Without the git binary status warns and goes on](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B02`

- [A project with neither PROJECT.md nor configuration is not started](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B03`

- [A project with PROJECT.md and no configuration is sent to init](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B04`

- [A configured project with no map is sent to the map build](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B05`

- [The configuration and the map are counted, and clean informative gates are named](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B06`

- [The local queue names the first pending step in the cycle's order](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B07`

- [An assembled local project with no work is sent to the first plan](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B08`

- [The github queue with missing pipelines stops at the doctor fix](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B09`

- [The github queue states the pull-request flow and the protected branches](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B10`

- [The agent's own open cards come before claiming new work](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B11`

- [Without an agent identity the next step is to claim work](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B12`

- [A github project with no real work is sent to the first plan](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B13`

- [Status never names a step beyond the first one missing](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-I01`

- [Status leaves the project as it found it](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-X01`

- [A configuration that does not load fails the status](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-E01`

- [The status says what runs and what ended lately](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B14`

- [The status lists what is frozen](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B15`

- [The status shows the progress](layers/comando.md#prstp--projectstatus--where-the-project-stands-in-the-cycle-and-the-one-next-step) `PRSTP-B16`

- [The selected suite runs at the root under a header naming it](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B01`

- [The report this run wrote is ingested into the map](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B02`

- [A passing suite with no report says nothing was ingested](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B03`

- [A failing suite is still ingested and stops the rest](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B04`

- [Without changed files the full command runs](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B05`

- [The incremental command receives the impact path where it declares it](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B06`

- [Tests get code and tests, mutation gets only code](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B07`

- [The target fills the placeholder and is ignored without one](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B08`

- [A passing run chains coverage, and an empty chain does nothing](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B09`

- [An impact path with no code file runs nothing](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B10`

- [A passing run chains the check over the suite's own scope](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B11`

- [A report stamped by a coarse clock just before the start is this run's](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B13`

- [A report older than the run is never ingested](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-I01`

- [The declared command runs as declared](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-X01`

- [The suite commands without configuration fail](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E01`

- [A section with no suite shows how to declare it and fails](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E02`

- [A filter that names nothing declared is refused with what is declared](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E03`

- [Declared filters that match no suite together are refused](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E04`

- [A target placeholder without a target is refused](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E05`

- [The incremental mode without an incremental command is refused](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E06`

- [A command line over the ceiling is refused before running](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E07`

- [A chain naming another command is refused](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E10`

- [The incremental mode without a map points at the map build](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E09`

- [An incremental run hands each suite only its own impact files](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B12`

- [An impact path over the ceiling runs in batches](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B14`

- [A test that ran out of time under load runs once more, and says so](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B15`

- [Without load a timeout is not retried](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B16`

- [A failed assertion is never retried, and without retry_on_load nothing is](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B17`

- [A load threshold that does not read fails naming it](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-E08`

- [An argument that is no declared layer and names a file joins --changed](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B18`

- [A run that had nothing to mutate records its files as measured](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B19`

- [test --changed alone runs what the worktree changed](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B20`

- [The runner's output goes to a log and the screen gets the suite's line and its failures](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B21`

- [A failed run whose report names no test shows the end of its output](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B22`

- [--json prints anchors.test/v1 alone on stdout](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B23`

- [A changed test runs itself, and changed code hands no code it imports](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B24`

- [Changed files all outside the layers run nothing, and that is no failure](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B25`

- [A change's tests already proven at the staged tree are not run again](layers/comando.md#stprs--suiteproxy--runs-the-test-and-mutation-suites-the-project-declared-and-binds-their-reports-to-the-map) `STPRS-B26`

- [Only a date inside the header at the top of the file is bumped](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B01`

- [A real change and a new file are bumped to the date](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B02`

- [An unchanged file, a date-only change and a file already at the date are not bumped](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B03`

- [Without the staged flag the candidates are the worktree changes and the untracked files](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B04`

- [With the staged flag the index is dated and re-staged](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B05`

- [A staged file with changes outside the index is skipped](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B06`

- [In a partial commit the real index is dated too](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B07`

- [The exclude globs of the flag and of the configuration add up](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B08`

- [The dry run says what it would bump and writes nothing](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B09`

- [Each bump and each skip is listed with its reason, then the total](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B10`

- [Without a date the day of the run is written](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B11`

- [The pre-commit bump is on unless the project turns it off](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B12`

- [A project root below the repository top dates its own files and nothing outside it](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B13`

- [Touching twice bumps nothing the second time](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-I01`

- [A changed file with no dated header is neither touched nor listed](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-X01`

- [Outside a git repository touch fails](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-E01`

- [A changed file that cannot be read is skipped and named](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-E02`

- [Named files narrow the touch to them](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B14`

- [Every named file gets a verdict](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B15`

- [A touch run on its own carries the evidence in the map](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-B16`

- [An anchors.yaml that does not load fails touch](layers/comando.md#hdthd--headerdatetouch--bumps-the-header-date-of-the-files-that-changed-and-only-of-those) `HDTHD-E03`

- [Move takes every piece of the unit into the folder](layers/comando.md#uosnt--unit-operations--anchors-unit-moverenameremove-anchors-rule-add) `UOSNT-B01`

- [The lines that still name an old path are listed](layers/comando.md#uosnt--unit-operations--anchors-unit-moverenameremove-anchors-rule-add) `UOSNT-B02`

- [Rename gives each piece the new name in its folder](layers/comando.md#uosnt--unit-operations--anchors-unit-moverenameremove-anchors-rule-add) `UOSNT-B03`

- [Remove is refused while another file cites the unit](layers/comando.md#uosnt--unit-operations--anchors-unit-moverenameremove-anchors-rule-add) `UOSNT-B04`

- [rule add writes the next code in the spec, the feature and the test](layers/comando.md#uosnt--unit-operations--anchors-unit-moverenameremove-anchors-rule-add) `UOSNT-B05`

- [The rule is one line, after a first one written by hand](layers/comando.md#uosnt--unit-operations--anchors-unit-moverenameremove-anchors-rule-add) `UOSNT-E01`

- [The staged scope is the added, copied, modified and renamed files of the index](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B01`

- [Nothing staged has nothing to verify](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B02`

- [Verify hands the files to check in a child process](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B03`

- [An automatic phase asks check for computable gates and issues only](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B04`

- [The manual phase, or no phase, asks check for the full report](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B05`

- [The pre-commit over the index dates the staged files first](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B06`

- [A project that turned pre-commit dating off gets no dating](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B07`

- [A staged file with changes outside the index is named, not dated](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B08`

- [The facade's flags reach check unchanged](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B09`

- [A project root below the repository top hands check its own staged files, by its own paths](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B14`

- [Verify never asks check for both the full sweep and a file list](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-I01`

- [Verify holds no verdict of its own](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-X01`

- [The child's not-governed exit stays not-governed](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-E01`

- [Any other failing exit of the child stays a failure](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-E02`

- [Verify with no scope is refused](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-E03`

- [The staged scope outside a git repository is refused](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-E04`

- [A dating failure warns and does not stop the verify](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-E05`

- [An argument that names no file is refused, naming it](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-E06`

- [Over the index the check reads the index](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B11`

- [--timing reaches the check, so a slow pre-commit is measured as the hook runs it](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B10`

- [The commit-msg replays the pre-commit's verdict while the index holds and the message waives nothing](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B12`

- [The verify asks the check to fail fast when told to](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B13`

- [A passing commit closes the triage of the files it carries](layers/comando.md#vpfvr--verifyphasefacade--one-invocation-per-phase-delegated-to-the-check-pipeline) `VPFVR-B15`

- [A frozen project refuses the command, naming it and the reason](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B01`

- [The commands that only read, and thaw, run while frozen](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B02`

- [A subcommand of an allowed command runs while frozen](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B03`

- [A missing or broken config is not frozen](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B04`

- [The root flag decides which project is read](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B05`

- [The project's top-level lang is applied before the command runs](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B06`

- [The root prints neither the error nor the usage](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B07`

- [Every command the work guide and the pipelines teach is registered](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-I01`

- [The Claude Code plugin is whole and cites only commands that exist](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-I03`

- [The freeze refusal is written in the project language](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-X01`

- [The language is read from a CRLF file](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B08`

- [Every command that takes several files reads them the same way](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-I02`

- [A hidden command shows no telemetry notice](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B09`

- [Every heavy command takes its class's slot on the machine's queue before it runs](layers/comando.md#clrtc--cliroot--every-command-passes-through-one-root-that-speaks-the-projects-language-and-honours-the-freeze) `CLRTC-B10`

## config

- [A merge is allowed when the base's entry names its head](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B01`

- [A base no entry names takes any head, unless it is protected](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B02`

- [A branch pattern is a glob whose * does not cross /, or a regular expression after re:](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B03`

- [The bases a head merges into are the named bases whose entry takes it](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B04`

- [A merge's label is the first transition matching it](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B05`

- [The entry ruling a base and the entries taking a head](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B06`

- [A branch pattern that is neither a glob nor a regular expression refuses the configuration](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-E01`

- [A flow declares what must propagate, and how long it may wait](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B07`

- [An entry says its mode and its own window; the list form is required with the flow's window](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-B08`

- [A propagation of a pattern, to itself, or with an unreadable window is refused](layers/config.md#bfsbr--branchflow--which-branch-merges-into-which-and-which-branches-take-no-commit) `BFSBR-E02`

- [A branch a pattern matches runs only the gates it names, with the fields it gives, and the push asks what it says](layers/config.md#brovb--branch-overrides--what-a-branch-pattern-changes-of-the-pushs-demands-and-of-the-gates) `BROVB-B01`

- [A branch no pattern matches, or no branch known, runs as the project declares](layers/config.md#brovb--branch-overrides--what-a-branch-pattern-changes-of-the-pushs-demands-and-of-the-gates) `BROVB-B02`

- [An override of a protected branch, of a gate not declared, or with a field the gate or push_review lacks refuses the configuration](layers/config.md#brovb--branch-overrides--what-a-branch-pattern-changes-of-the-pushs-demands-and-of-the-gates) `BROVB-E01`

- [A branch two patterns match is refused naming both](layers/config.md#brovb--branch-overrides--what-a-branch-pattern-changes-of-the-pushs-demands-and-of-the-gates) `BROVB-E02`

- [A file's syntax is the first entry that covers it, or Anchors' own for its formats](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B01`

- [Blanking keeps strings and lines, and turns comments into spaces](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B02`

- [Lines that are only a comment, the code of a content, a line cut](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B03`

- [The writer's marker and where a comment cannot go](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B04`

- [A malformed entry refuses the config](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B05`

- [The families have an example of their comments, never applied by itself](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B06`

- [Blanking never moves a line](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-I01`

- [No language's comment is built in](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-X01`

- [The examples' entries covering a set of files](layers/config.md#cmmnt--comments--how-the-projects-files-write-a-comment-declared-in-the-dialect) `CMMNT-B07`

- [A concern declares its name and an optional question](layers/config.md#cncrn--concerns--the-subjects-every-open-plan-answers) `CNCRN-B01`

- [A malformed or repeated name refuses the file](layers/config.md#cncrn--concerns--the-subjects-every-open-plan-answers) `CNCRN-B02`

- [An unknown key in the file is a load error naming the key](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B01`

- [An unknown key gets the misspelling and old-binary hypotheses](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B02`

- [A renamed key in an older-format file advises the migration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B03`

- [The migration advice needs both an older format and a renamed key](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B04`

- [An error that is not an unknown key gets no version hint](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B05`

- [Two gates sharing an ID fail the load](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B06`

- [An unknown scope, full scope, cost, phase or perspective value fails the load](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B07`

- [Local and manual modes refuse the GitHub fields](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B08`

- [GitHub mode requires an owner/name repository and a label](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B09`

- [An unknown workflow mode fails with no fallback](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B10`

- [The tests source is one source with a pattern that compiles](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B45`

- [A test level's code filter accepts by allow and refuses by exclude](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B44`

- [A declared pattern that does not compile fails the load naming the field](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B11`

- [An unsupported language fails the load](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B12`

- [Code lengths outside two to eight fail, and valid ones reach the engine](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B13`

- [A file with no code lengths restores the default, whatever an earlier load set](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B42`

- [Every load refusal and the header Save writes are in the project's language](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B43`

- [A canonical gate inherits every field the project omitted](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B14`

- [A field the project declared wins over the canonical one](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B15`

- [Declaring run or check inherits neither of the pair](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B16`

- [A gate the catalog does not know loads untouched](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B17`

- [A gate with no declared severity does not block](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B18`

- [The scope defaults to one run per target, and the full scan uses scope_full only when it is batch or project](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B19`

- [A gate with no phases runs in every phase](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B20`

- [A gate participates in every perspective unless skip_on excludes it](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B21`

- [The mutation report format comes from the mutation-score gate, normalized, defaulting to the canonical format](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B22`

- [Section language is checked unless the gate turns it off](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B23`

- [The integration branch defaults to main, and a non-main integration branch protects main too](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B24`

- [One approval is required unless the project declares another number, zero included](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B25`

- [A stale pipeline or a manual ingest blocks only when the project asks](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B26`

- [Only an explicit enabled false freezes the project](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B27`

- [The freeze reason is shown trimmed, and a missing one asks for freeze_reason](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B28`

- [A section title comes from the layer, then the project, then the framework](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B29`

- [Placeholder markers default to the templates' marker word](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B30`

- [Rule letters come from the declared rule types, or the canonical set](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B31`

- [A scenario tag maps to every letter that declares it](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B32`

- [The code length pattern matches exactly the declared lengths, contiguous or not](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B33`

- [A rule type catalogues the sections it declares, ignoring case and surrounding spaces](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B41`

- [With no filter every suite is selected](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B34`

- [The filter axes intersect](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B35`

- [Selected suites keep the order of the file](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B36`

- [Suite names match ignoring case and surrounding spaces](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B37`

- [A name missing from the file is reported with its axis, and an empty combination is not a missing name](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B38`

- [The declared vocabulary lists each name once, in file order](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B39`

- [Patterns replace the code template and keep the other derived files](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B40`

- [What Save writes, Load reads back](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-I01`

- [A configuration with every key known keeps loading](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-I02`

- [Every reader answers its default on a nil configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-I03`

- [GitHub mode never infers the repository from the git remote](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-X01`

- [Suite names are the project's vocabulary, never a fixed list](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-X02`

- [A file that cannot be read fails the load with the read error](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E01`

- [Save to a path that cannot be written returns the write error](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E02`

- [A layer's support globs must be valid](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B46`

- [A gate's timeout ceiling is a share with a default](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B47`

- [A gate's no_signal declares targets with their reason](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B48`

- [A suite's paths say which files it runs](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B49`

- [The changelog block has defaults and refuses an unknown mode](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B50`

- [A gate's letters are single letters](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B51`

- [A gate's invocations compile and name the unit through a group](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B52`

- [A gate's floor is a percentage](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B53`

- [The declared format is read from a CRLF file](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B54`

- [Each verdict level of a gate takes a state, in order](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B55`

- [A project-wide severity is the default of its blocking gates](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B56`

- [Coverage floors are percentages, and each one says why](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B57`

- [A field is declared when its path holds a value](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B58`

- [A gate's review asks its own question, else the gate's](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B59`

- [A gate relates to the declared layers, and the catalog names what is missing](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B60`

- [A gate's premises are missing or waived, and a waived one is never suggested](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B61`

- [data_states.required makes the data states requirements, and is off by default](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B62`

- [A layer may be marked fallible](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B63`

- [navigation.entry declares the routes the app opens on](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B64`

- [A gate confronts the repeats of what it declares unless switched off](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B65`

- [dependency_kinds declares the kinds of the dependencies that are no import](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B66`

- [evidence.no_side_effect names the flags and sections with no side effect](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B67`

- [A configuration that is not valid YAML is fixed, not recreated](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E11`

- [The canonical guidance layer](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B68`

- [The configuration's revision](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B69`

- [progress.require names what each progress command must carry](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B101`

- [The progress unit](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B70`

- [A suite's retry on load reads its threshold and its retries](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B71`

- [A file's unit name drops what the layers add to it](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B72`

- [The code extensions are the code layers'](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B73`

- [The example runners, a unit's piece paths and a layer's extensions](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B74`

- [A layer's required sections are checked on load](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B75`

- [A frozen folder names its freeze](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B76`

- [A frozen_paths entry that freezes nothing is refused](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E12`

- [A gate declares a legacy severity and a tool cache](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B77`

- [required_states maps a spec layer to the states its specs register](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B78`

- [A suite's exclude leaves out files its paths cover](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B79`

- [A legacy or a cache that cannot hold is refused](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E13`

- [The awaiting level blocks on a blocking gate and informs on an informative one, unless declared](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B80`

- [coverage_directives replace the common tools' directives, and an invalid one fails the load](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B81`

- [A layer declares where its artifacts hold their items, and the converter that reads a format that is not YAML or JSON](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B82`

- [An item with no kind or no path refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E14`

- [A contract layer says which side rules it, and the command that prints it from the code](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B83`

- [An unknown mode, or code mode with no generate command, refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E15`

- [A layer declares a severity that caps its gates' verdicts on its files](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B84`

- [A layer severity whose levels are out of order refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E16`

- [A record layer declares the pattern of its codes and the project's words for a status](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B85`

- [A code pattern that is no regular expression refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E17`

- [The project says which source of its architecture rules](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B86`

- [An implicit gate runs undeclared, and a declaration of it rules](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B93`

- [A gate declared enabled false does not run, no suggestion names it, and saving keeps the declaration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B94`

- [A rule's number is two digits up to 99 and three from 100](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B95`

- [Another architecture mode refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E21`

- [notify routes events by name or family to a channel, through the webhook a variable holds](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B87`

- [A route with no event, an unknown event, or a URL where the variable's name goes refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E19`

- [A design layer declares how the code uses its tokens, and finds them at every depth](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B88`

- [The project adopts a conformance module, with its method guide and the severity that caps its gates](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B89`

- [A module Anchors does not have, or a severity out of order, refuses the configuration](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E20`

- [A module's judgment gate reads the module's method guide](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B90`

- [A record layer says which codes are measured and which a scenario accepts](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B91`

- [A risk layer says its columns, scale, threshold, owners, severities and deadlines](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B92`

- [A severity or a deadline nobody can count is refused](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-E18`

- [judgment_batch sizes the re-asked judgments a check queues](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B97`

- [process.before_plan lists the project's flows before the plan](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B98`

- [journal: is kept by default, off only when enabled is false, and its age and keep are checked](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B99`

- [verify.fail_fast turns fail-fast on for the automatic phases](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B96`

- [A double over a member of an imported binding is resolved through the file's imports](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B100`

- [A path matches the managed entry whose globs cover it](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B102`

- [files.max_write caps one write or edit](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B103`

- [Only a judgment gate judges per edge](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B104`

- [The progress weighs what it counts by kind](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B105`

- [query.dir names the folder of the named queries](layers/config.md#cnfgo--config--loads-the-projects-anchorsyaml-refuses-what-it-cannot-honour-and-answers-every-setting-with-its-default) `CNFGO-B106`

- [The declared containers come back as written, and a missing config has none](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B01`

- [The internal containers are the declared ones without the external, in declared order](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B02`

- [A layer is found in its container ignoring case and surrounding spaces](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B03`

- [A layer no container claims has no container, and that is an answer, not an error](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B04`

- [The layers of an external container are still claimed by it](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B05`

- [The orphan layers are the given ones no container claims, in the given order](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B06`

- [A layer is an orphan exactly when it has no container](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-I01`

- [With no container declared, no layer is placed by guessing: every layer is an orphan](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-X01`

- [A layer that runs no code is never an orphan](layers/config.md#cntnr--containers--what-runs-separately-and-which-layers-run-inside-each) `CNTNR-B07`

- [A project's dialect is what it declares, and nothing fills it](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B01`

- [The Gherkin language defaults to English, is found in any case, and one outside the table keeps its code with English keywords](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B06`

- [Every way to open a scenario, in every language, deduplicated and longest first](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B07`

- [Every result keyword, in every language, sorted](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B08`

- [An empty or invalid pattern compiles to nothing](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B09`

- [The opt-out is read by the YAML field name, ignoring case and spaces](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B10`

- [The keywords written for any language are among those every reader recognises](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-I02`

- [Every examples keyword, in every language, sorted](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B18`

- [The fallible patterns are the project's, and the family's only when the project declares none](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B21`

- [import_resolve and navigation_call are read from the dialect](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B23`

- [The import resolution declares imports by name](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B25`

- [The test handle patterns are read and checked on load](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B27`

- [A dialect pattern runs over the whole content, as an expression or a region](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B29`

- [Aliases scoped to the importers a glob matches](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B33`

- [A file is read with its layer's dialect alone](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B37`

- [One dialect is every layer's](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B38`

- [The project's fields are every dialect's](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B39`

- [The load refuses a dialect the layers cannot read by](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B40`

- [Every dialect's patterns are checked](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B41`

- [A presupposed field is missing at each dialect that has it not](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B42`

- [A file's family is read from its extension](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-B43`

- [Two layers matching a file give one dialect](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-I03`

- [Another dialect changes only the layers that name it](layers/config.md#dlcti--dialect--the-lexicon-of-the-projects-language-between-an-agnostic-gate-and-concrete-code) `DLCTI-X02`

- [The project declares its outputs and its worktrees](layers/config.md#dswtd--diskwatch--what-the-project-writes-on-disk-and-asks-anchors-to-watch) `DSWTD-B01`

- [The ruler orders the levels, and an unclassified item is a record](layers/config.md#dswtd--diskwatch--what-the-project-writes-on-disk-and-asks-anchors-to-watch) `DSWTD-B02`

- [What the project leaves unsaid takes the default](layers/config.md#dswtd--diskwatch--what-the-project-writes-on-disk-and-asks-anchors-to-watch) `DSWTD-B03`

- [A declaration the domain does not accept refuses the configuration](layers/config.md#dswtd--diskwatch--what-the-project-writes-on-disk-and-asks-anchors-to-watch) `DSWTD-E01`

- [A cache or build allows the clearing, with a threshold to start it](layers/config.md#dswtd--diskwatch--what-the-project-writes-on-disk-and-asks-anchors-to-watch) `DSWTD-B04`

- [The disk limits read against the machine and the volume](layers/config.md#dswtd--diskwatch--what-the-project-writes-on-disk-and-asks-anchors-to-watch) `DSWTD-B05`

- [A trigger naming a layer charges every change in that layer, whatever the unit](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B01`

- [A trigger naming a unit code charges that unit and not its neighbours in the same layer](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B02`

- [Asked without a unit code, the answer is the layer's alone](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B03`

- [A documentation with no trigger is never owed by a unit change](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B04`

- [A trigger matches ignoring case and the spaces around it](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B05`

- [Every declared documentation is listed, and a project with no docs block owes none](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B06`

- [Naming the unit never removes a documentation the layer alone owes](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-I01`

- [A trigger is matched whole, never as part of a longer name](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-X01`

- [The project keeps pages from the build's removal](layers/config.md#dcrqa--docsrequired--which-aggregate-documentation-a-change-of-a-unit-obliges-to-touch) `DCRQA-B07`

- [A system declares its calls, the layers that reach it, its version and a recording's age](layers/config.md#exsyx--externalsystems--the-real-systems-the-code-talks-to-and-the-suites-that-reach-them) `EXSYX-B01`

- [A system that cannot hold refuses the configuration](layers/config.md#exsyx--externalsystems--the-real-systems-the-code-talks-to-and-the-suites-that-reach-them) `EXSYX-E01`

- [The declared flows, or Anchors' own](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B01`

- [A card follows the flow its kind or label picks](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B02`

- [The moves that leave a column](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B03`

- [A requirement is a name or a map](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B04`

- [A flow a board could not follow is refused](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B05`

- [A column's label](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B06`

- [Where the cards' events go](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B08`

- [Anchors' own flow speaks the project's language](layers/config.md#flwso--flows--the-boards-workflows) `FLWSO-B09`

- [A limit reads as one value or as tiers, and writes back as written](layers/config.md#lmtsi--limit--a-threshold-that-depends-on-the-machine-it-runs-on) `LMTSI-B01`

- [The first tier that holds for the machine is the one](layers/config.md#lmtsi--limit--a-threshold-that-depends-on-the-machine-it-runs-on) `LMTSI-B02`

- [A value reads as a count or as bytes, plainly or as a share](layers/config.md#lmtsi--limit--a-threshold-that-depends-on-the-machine-it-runs-on) `LMTSI-B03`

- [A limit that does not read refuses the configuration](layers/config.md#lmtsi--limit--a-threshold-that-depends-on-the-machine-it-runs-on) `LMTSI-E01`

- [load: declares levels over the defaults, tasks by scope in the order written, wait limits and CI](layers/config.md#ldoaa--workload--what-each-kind-of-run-costs-so-heavy-runs-wait-for-one-another) `LDOAA-B01`

- [A level with no CPU or an unreadable size, a task the queue does not know, an undeclared level, a bad pattern or duration refuse the configuration](layers/config.md#ldoaa--workload--what-each-kind-of-run-costs-so-heavy-runs-wait-for-one-another) `LDOAA-E01`

- [The project names its groups, else find and work](layers/config.md#mcpxx--mcp--the-groups-of-tools-anchors-mcp-offers) `MCPXX-B01`

- [An unknown or repeated group refuses the file](layers/config.md#mcpxx--mcp--the-groups-of-tools-anchors-mcp-offers) `MCPXX-E01`

- [Versions are ordered part by part as numbers](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B01`

- [The tag prefix v is accepted on either side](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B02`

- [With no minimum declared, any running binary satisfies it](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B03`

- [A running version that cannot be ordered does not satisfy, and says why](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B04`

- [A declared minimum that is not MAJOR.MINOR.PATCH is refused, dev included](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B05`

- [An absent or well-formed minimum is accepted](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B06`

- [The refusal names the expected format, an example and what a bad value silences](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-B07`

- [Swapping the two versions always flips the order](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-I01`

- [A pre-release is never compared as if it were its final release](layers/config.md#mnvrm--minversion--whether-the-running-binary-meets-the-minimum-version-the-project-declares) `MNVRM-X01`

- [A path that opens with an alias reads the path the alias stands for, in every field that holds a path](layers/config.md#pthsa--paths--the-aliases-a-path-of-anchorsyaml-may-open-with-translated-in-one-place) `PTHSA-B01`

- [An alias badly named, empty or opening with another, a path citing an undeclared alias, or a URL in a glob or a file written, refuses the configuration](layers/config.md#pthsa--paths--the-aliases-a-path-of-anchorsyaml-may-open-with-translated-in-one-place) `PTHSA-E01`

- [A single pattern written as text becomes a list of one](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-B01`

- [A list of patterns is kept whole and in order](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-B02`

- [An empty list is refused, naming the cause](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-B03`

- [Any shape other than text or a list of text is refused](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-B04`

- [Written back, one pattern is text and several are a list](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-B05`

- [What is written back reads back as the same patterns](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-I01`

- [The patterns are kept as written, neither expanded nor checked as globs](layers/config.md#drptd--derivedpatterns--a-derived-file-declared-as-one-pattern-or-as-a-list-of-them) `DRPTD-X01`

- [A stage declares its branches, its requirements and the command that runs or validates it](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-B01`

- [A stage with nothing that runs or validates it, a passed: naming no stage, or an unknown requirement refuses the configuration](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-E01`

- [A stage asks of the version its sha carries, and of a branch whose head the sha contains](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-B02`

- [A version asked of no product, with nothing asked, of a stage or a listing that do not exist, or a contains: pattern refuses the configuration](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-E02`

- [A stage names the product it releases](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-B03`

- [A stage that releases a product versioning: does not declare refuses the configuration](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-E03`

- [A list of requirements is one path of an any:, all of which hold](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-B04`

- [A stage's when: names the files a merge must change for it to apply](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-B05`

- [A when: that names no file, or no glob, refuses the configuration](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-E05`

- [An empty list, or a requirement inside a list that does not hold up, refuses the configuration](layers/config.md#pcspp--pipeline--the-stages-a-workflow-asks-about-what-each-requires-and-what-validates-it) `PCSPP-E04`

- [The project names its processes and the machine's limits](layers/config.md#prcss--processes--the-processes-the-project-starts-and-may-forget-and-the-machines-limits) `PRCSS-B01`

- [A process past a limit is closed unless the project says never](layers/config.md#prcss--processes--the-processes-the-project-starts-and-may-forget-and-the-machines-limits) `PRCSS-B02`

- [A pattern is anchored when every way it matches starts the command line](layers/config.md#prcss--processes--the-processes-the-project-starts-and-may-forget-and-the-machines-limits) `PRCSS-B03`

- [A kind that cannot be watched refuses the configuration](layers/config.md#prcss--processes--the-processes-the-project-starts-and-may-forget-and-the-machines-limits) `PRCSS-E01`

- [A gate's status is named by the context](layers/config.md#pbcnp--publishconfig--where-each-gates-commit-status-goes) `PBCNP-B01`

- [A publish block no forge could take is refused](layers/config.md#pbcnp--publishconfig--where-each-gates-commit-status-goes) `PBCNP-B02`

- [The result goes to a git note unless notes is false, with 200 findings per gate unless note_findings says](layers/config.md#pbcnp--publishconfig--where-each-gates-commit-status-goes) `PBCNP-B03`

- [A ledger names its remote, and keeps notes a count of days or forever](layers/config.md#pbcnp--publishconfig--where-each-gates-commit-status-goes) `PBCNP-B04`

- [The section declares the review, the judgments, the file and the retention](layers/config.md#psrva--pushreview--the-evidence-each-push-carries-a-review-of-its-commits-and-the-judgments-they-reach) `PSRVA-B01`

- [dir: names a folder that holds one file per review, in place of file:](layers/config.md#psrva--pushreview--the-evidence-each-push-carries-a-review-of-its-commits-and-the-judgments-they-reach) `PSRVA-B02`

- [A retention or a file that cannot hold refuses the configuration](layers/config.md#psrva--pushreview--the-evidence-each-push-carries-a-review-of-its-commits-and-the-judgments-they-reach) `PSRVA-E01`

- [A roadmap date has a precision and a last day](layers/config.md#rdcnr--roadmapconfig--releases-milestones-the-calendar-and-the-forecasts-window) `RDCNR-B01`

- [The forecast's window](layers/config.md#rdcnr--roadmapconfig--releases-milestones-the-calendar-and-the-forecasts-window) `RDCNR-B02`

- [A roadmap a reader could not draw is refused](layers/config.md#rdcnr--roadmapconfig--releases-milestones-the-calendar-and-the-forecasts-window) `RDCNR-B03`

- [The project root is the nearest directory above the start that holds the config](layers/config.md#prrpr--projectrootresolution--the-project-root-a-command-works-on) `PRRPR-B01`

- [With no project above the start, the start comes back unchanged](layers/config.md#prrpr--projectrootresolution--the-project-root-a-command-works-on) `PRRPR-B02`

- [With no root given, the root is found by walking up from the working directory](layers/config.md#prrpr--projectrootresolution--the-project-root-a-command-works-on) `PRRPR-B03`

- [The resolved root is always absolute, even outside any project](layers/config.md#prrpr--projectrootresolution--the-project-root-a-command-works-on) `PRRPR-I01`

- [An explicit root is made absolute and never walked above](layers/config.md#prrpr--projectrootresolution--the-project-root-a-command-works-on) `PRRPR-X01`

- [The root is written as the disk names it](layers/config.md#prrpr--projectrootresolution--the-project-root-a-command-works-on) `PRRPR-B04`

- [The project declares its bypasses and the layers that run the skipped path](layers/config.md#tsbyt--testbypass--how-the-code-skips-an-effect-while-a-test-runs-and-the-suites-that-run-it) `TSBYT-B01`

- [A bypass declaration that cannot hold refuses the configuration](layers/config.md#tsbyt--testbypass--how-the-code-skips-an-effect-while-a-test-runs-and-the-suites-that-run-it) `TSBYT-E01`

- [The versioning block loads its products, and a configuration without it versions nothing](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B01`

- [Next is a strategy's name or a map, and manual when none is written](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B02`

- [A branch takes the first rule it matches, in the order written, else the default](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B03`

- [The tag is v{version} by default, and a tag is read back only with the product's text around it](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B04`

- [A source is read at its path or in its group, and the sources must agree](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B05`

- [A source is rewritten in place, keeping every byte around the version](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B06`

- [A product whose scheme does not build refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E01`

- [A source that names no place refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E02`

- [A tag without its version, or with it twice, refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E03`

- [A rule that cannot decide refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E04`

- [A version not found is an error naming the file](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E05`

- [released: and a branch's range load, and a branch takes the range of the first rule it matches](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B07`

- [A range keeps the parts written before its x, and from_base those of the base release but the last](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B08`

- [A listing is the keys of a map whose entries hold every field of where](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B09`

- [A product is the one named or the only one, and several with no name is an error saying where the name goes](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B10`

- [A range that is neither from_base nor parts and an x, or released: with no file, refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E06`

- [A listing whose file cannot be read, or has no map at its keys, is an error naming it](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E07`

- [A product's changelog outputs load, and its branches say which release and which write the changelog](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B11`

- [An output with no path, an unknown mode, or a format that reads nothing refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E08`

- [changelog.intents loads with its defaults, an output reads intents or commits, and intents is a strategy](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B12`

- [Intents consumed another way, a negative limit, or intents declared on an output refuse the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E09`

- [promote names the branch it takes the version of, and script the command that decides](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B13`

- [promote with no branch or a pattern, script with no command, or their options on another strategy refuse the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E10`

- [A branch labels its versions as prereleases, in the tag by default; a source may be written by an updater, and a bump may run after_bump](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B14`

- [An updater reads the version with get and rewrites it with set, over a copy of the file, in the project's root](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B15`

- [A label off semver, with a name or a place it may not have or a key it does not know, or a source with two ways refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E11`

- [An updater that fails or prints no version is an error naming the file](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E12`

- [apply says how a computed version enters the repository, release_pr by default](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B16`

- [An apply other than release_pr, commit or build refuses the configuration](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-E13`

- [A listing's skip names keys of the map that are not versions, and a requirement's listing on released:'s file takes them](layers/config.md#vrsnn--versioning--the-products-a-project-versions-where-each-writes-its-version-and-how-each-branch-moves-it) `VRSNN-B17`

- [With no source registered, the default gate names are absent, not a failure](layers/config.md#gtvcg--gatevocabulary--the-list-of-default-gate-names-injected-into-the-configuration-layer) `GTVCG-B01`

- [With a source registered, the default gate names are the ones it gives](layers/config.md#gtvcg--gatevocabulary--the-list-of-default-gate-names-injected-into-the-configuration-layer) `GTVCG-B02`

- [The letters of plans, flows and actions](layers/config.md#gtvcg--gatevocabulary--the-list-of-default-gate-names-injected-into-the-configuration-layer) `GTVCG-B03`

- [The answer always comes from the source registered last](layers/config.md#gtvcg--gatevocabulary--the-list-of-default-gate-names-injected-into-the-configuration-layer) `GTVCG-I01`

- [The names are not cached: each question asks the registered source again](layers/config.md#gtvcg--gatevocabulary--the-list-of-default-gate-names-injected-into-the-configuration-layer) `GTVCG-X01`

- [A value is a phase's code when it is a code, a dash, the phase letter and two digits](layers/config.md#gtvcg--gatevocabulary--the-list-of-default-gate-names-injected-into-the-configuration-layer) `GTVCG-B04`

- [With no name declared, the baseline keeps the dotted form](layers/config.md#vrbsn--vrbaseline--the-name-of-a-visual-baseline-beside-its-unit) `VRBSN-B01`

- [A declared name is the one the baselines take](layers/config.md#vrbsn--vrbaseline--the-name-of-a-visual-baseline-beside-its-unit) `VRBSN-B02`

- [A baseline name the gates cannot read refuses the configuration](layers/config.md#vrbsn--vrbaseline--the-name-of-a-visual-baseline-beside-its-unit) `VRBSN-E01`

## doct

- [Every declared variable is listed by name, in any language](layers/doct.md#nvrnm-b01--every-declared-variable-is-listed-by-name-in-any-language) `NVRNM-B01`

- [A variable two units read is listed once, with both](layers/doct.md#nvrnm-b02--a-variable-two-units-read-is-listed-once-with-both) `NVRNM-B02`

- [The environment page is seeded and compiled](layers/doct.md#nvrnm-b03--the-environment-page-is-seeded-and-compiled) `NVRNM-B03`

- [A placeholder row is no variable](layers/doct.md#nvrnm-e01--a-placeholder-row-is-no-variable) `NVRNM-E01`

- [navigation lists the screen specs and the edges the code's flags declare, each end taken to its screen](layers/doct.md#nvgtn-b01--navigation-lists-the-screen-specs-and-the-edges-the-codes-flags-declare-each-end-taken-to-its-screen) `NVGTN-B01`

- [An entry is marked, and a screen no entry reaches is marked unreached; with no entry, none is](layers/doct.md#nvgtn-b02--an-entry-is-marked-and-a-screen-no-entry-reaches-is-marked-unreached-with-no-entry-none-is) `NVGTN-B02`

- [ScaffoldNavigation and ScaffoldDependencies are seeded when the app has screens and dependency flags, and compile into the pages](layers/doct.md#nvgtn-b03--scaffoldnavigation-and-scaffolddependencies-are-seeded-when-the-app-has-screens-and-dependency-flags-and-compile-into-the-pages) `NVGTN-B03`

- [A component's navigation is drawn from the screens that render it](layers/doct.md#nvgtn-b04--a-components-navigation-is-drawn-from-the-screens-that-render-it) `NVGTN-B04`

- [Each Endpoint row of a spec is an operation, with its parameters, body, responses, errors, security and limits](layers/doct.md#pnpoe-b01--each-endpoint-row-of-a-spec-is-an-operation-with-its-parameters-body-responses-errors-security-and-limits) `PNPOE-B01`

- [A cited contract is a shared schema built from its Domain, in any language](layers/doct.md#pnpoe-b02--a-cited-contract-is-a-shared-schema-built-from-its-domain-in-any-language) `PNPOE-B02`

- [The document is written in OpenAPI's order, two spaces deep](layers/doct.md#pnpoe-b03--the-document-is-written-in-openapis-order-two-spaces-deep) `PNPOE-B03`

- [The compiled document carries the generated marker as a YAML comment and is valid YAML](layers/doct.md#pnpoe-b04--the-compiled-document-carries-the-generated-marker-as-a-yaml-comment-and-is-valid-yaml) `PNPOE-B04`

- [A compiled YAML is recognised as generated and its freshness checked](layers/doct.md#pnpoe-b05--a-compiled-yaml-is-recognised-as-generated-and-its-freshness-checked) `PNPOE-B05`

- [A Type cell citing a contract's code is a reference to its schema, and the contract a shared schema](layers/doct.md#pnpoe-b06--a-type-cell-citing-a-contracts-code-is-a-reference-to-its-schema-and-the-contract-a-shared-schema) `PNPOE-B06`

- [A contract that cites itself, or one citing it back, is a reference and compiles](layers/doct.md#pnpoe-b07--a-contract-that-cites-itself-or-one-citing-it-back-is-a-reference-and-compiles) `PNPOE-B07`

- [The rows of a Security table are one requirement, every scheme together](layers/doct.md#pnpoe-b08--the-rows-of-a-security-table-are-one-requirement-every-scheme-together) `PNPOE-B08`

- [A contract cited and not found fails the build, naming it](layers/doct.md#pnpoe-e01--a-contract-cited-and-not-found-fails-the-build-naming-it) `PNPOE-E01`

- [An Endpoint row with no path fails the build](layers/doct.md#pnpoe-e02--an-endpoint-row-with-no-path-fails-the-build) `PNPOE-E02`

- [A Type cell citing a code no spec has fails the build, naming it](layers/doct.md#pnpoe-e03--a-type-cell-citing-a-code-no-spec-has-fails-the-build-naming-it) `PNPOE-E03`

## gate

- [What is no API unit leaves every gate without a verdict](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-B01`

- [Every contract cited resolves to a spec with a Domain](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-B02`

- [Every error response is complete and under a declared status](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-B03`

- [Every declared error code is emitted by the unit's code](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-B04`

- [Sections and columns are read in any language](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-B05`

- [A code file with no spec beside it leaves without a verdict](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-E01`

- [A code file the spec specifies that cannot be read emits nothing](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-E02`

- [A section renamed by the project is found](layers/gate.md#apspp--apispec--the-coherence-of-an-api-spec-and-its-error-codes-in-the-code) `APSPP-B06`

- [An architecture spec whose level, element, parent and details agree with its place passes](layers/gate.md#argtr--architecture-gates--the-architecture-specs-confronted-with-one-another-and-with-the-code) `ARGTR-B01`

- [The architecture agrees with the code, the contract and itself](layers/gate.md#argtr--architecture-gates--the-architecture-specs-confronted-with-one-another-and-with-the-code) `ARGTR-B02`

- [A tree whose levels, elements, parents or details do not fit fails naming each](layers/gate.md#argtr--architecture-gates--the-architecture-specs-confronted-with-one-another-and-with-the-code) `ARGTR-E01`

- [The architecture and the code disagree](layers/gate.md#argtr--architecture-gates--the-architecture-specs-confronted-with-one-another-and-with-the-code) `ARGTR-E02`

- [The architecture's sources agree on its containers](layers/gate.md#argtr--architecture-gates--the-architecture-specs-confronted-with-one-another-and-with-the-code) `ARGTR-B03`

- [A container one source has and the other lacks, or held with other layers, fails naming both sides](layers/gate.md#argtr--architecture-gates--the-architecture-specs-confronted-with-one-another-and-with-the-code) `ARGTR-E03`

- [Below the floor fails naming the lines](layers/gate.md#brcvb--branchcoverage--the-tests-take-the-branches-the-code-has) `BRCVB-B01`

- [A waived branch is left out](layers/gate.md#brcvb--branchcoverage--the-tests-take-the-branches-the-code-has) `BRCVB-B02`

- [A branch no test reaches is likely dead](layers/gate.md#brcvb--branchcoverage--the-tests-take-the-branches-the-code-has) `BRCVB-B03`

- [Nothing to measure is skipped or pending](layers/gate.md#brcvb--branchcoverage--the-tests-take-the-branches-the-code-has) `BRCVB-B04`

- [Branch coverage reads a file with nothing to cover as line coverage does](layers/gate.md#brcvb--branchcoverage--the-tests-take-the-branches-the-code-has) `BRCVB-B05`

- [An isolated mutation marks no branch dead](layers/gate.md#brcvb--branchcoverage--the-tests-take-the-branches-the-code-has) `BRCVB-B06`

- [A bypass with no test passed in a suite that runs its path fails](layers/gate.md#byprs--bypassproven--a-path-the-code-skips-while-a-test-runs-is-run-by-a-suite-that-reaches-it) `BYPRS-B01`

- [Outside its subject the gate is skipped](layers/gate.md#byprs--bypassproven--a-path-the-code-skips-while-a-test-runs-is-run-by-a-suite-that-reaches-it) `BYPRS-B02`

- [Without a map the gate is pending](layers/gate.md#byprs--bypassproven--a-path-the-code-skips-while-a-test-runs-is-run-by-a-suite-that-reaches-it) `BYPRS-E01`

- [An output whose blocks read as versions, newest first, one per tag, in its format, passes](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B01`

- [Blocks out of order, twice, an unreleased one below another, or a marker no version, fail](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B02`

- [A tag with no block, a block with no tag, a heading off the format or a date that is not the tag's fail](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B03`

- [A required section missing, a section left empty, or a block above max_chars fails](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B04`

- [The block of a release that changed against HEAD fails; the unreleased one may change](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B05`

- [required: changed fails an output unchanged since the latest release while the sources hold a version not released](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B06`

- [A per_version output has a file per tag named by format.file, plus an unreleased one at most](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B07`

- [No product with an output skips the gate](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B08`

- [An intent naming no declared product, a bump or type it may not, saying nothing, too long, or added before its product's latest release fails](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B09`

- [The block of the version the sources hold, not released yet, needs no tag](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B10`

- [A prerelease tag owes no block](layers/gate.md#chvla--changelogvalid--a-products-changelog-outputs-hold-what-they-claim-whoever-wrote-them) `CHVLA-B11`

- [An artifact that is not a spec leaves without a verdict](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B01`

- [An exported symbol the spec never names fails, and the verdict names it](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B02`

- [What the spec already catalogues is never accused](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B03`

- [A no-rule marker with a written reason waives the symbol](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B04`

- [A bare no-rule marker does not waive](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B05`

- [A spec cataloguing every exported symbol passes](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B06`

- [With no code linked the gate leaves without a verdict](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B07`

- [Without a declared export pattern the gate skips and says so](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B08`

- [With the pattern declared the gate confronts for real in any language](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B09`

- [The declared dialect family also supplies the pattern](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B10`

- [The waiver holds in the comment block above the symbol](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-I01`

- [The waiver does not leak between symbols](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-I02`

- [The gate never approves a language it cannot read](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-I03`

- [The gate does not judge whether the rule describes the symbol well](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-X01`

- [The gate does not decide which symbols deserve a rule](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-X02`

- [The gate knows no language, the project declares what is public](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-X03`

- [The gate does not charge the absence of code](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-X04`

- [With no map the gate does not approve](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-E01`

- [A code file missing from disk does not hide the orphans of the other target](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-E02`

- [A declared export pattern with no capture group is named, not called undeclared](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-E03`

- [Every file the spec governs is confronted, not only the first](layers/gate.md#cdctc--codecataloged--what-the-code-exports-must-be-in-the-spec-or-waived-in-the-code) `CDCTC-B11`

- [An identifier in the wrong language is accused, and an English one passes](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B01`

- [The verdict returns the word that accused](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B02`

- [Only a DECLARATION is the subject](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B03`

- [The declarations are found in every form the language offers](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B04`

- [Deciding one word is separate from deciding a whole identifier](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B05`

- [The project's own production code declares no identifier in the wrong language](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B06`

- [No gate decides by matching prose in the team's language](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-B07`

- [A short word does not count](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-I01`

- [The gate does not read comments](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-X01`

- [The gate does not read user-facing text](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-X02`

- [The gate does not use a dictionary to decide the language](layers/gate.md#cdlng--codelanguage--the-code-does-not-go-back-to-mixing-languages) `CDLNG-X03`

- [Non-specification artifacts skip confrontation](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B01`

- [Confronting without a map graph returns pending](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B02`

- [Confronting with an empty identity universe returns pending](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B03`

- [Citations resolving to existing units in the map pass](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B04`

- [Citations pointing to non-existent units fail](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B05`

- [Citations matching the specification's own identity code pass](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B06`

- [Multiple orphaned requirement citations are reported sorted](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B07`

- [Identity ownership is resolved from graph nodes and header metadata](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B08`

- [Non-requirement tokens are ignored](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-B09`

- [Self-references to a specification's own requirements never fail](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-I01`

- [Missing map or empty identity universe returns pending rather than pass](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-I02`

- [Unresolvable external citations always produce a blocking fail verdict](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-I03`

- [Implementation correctness of referenced requirements is not evaluated](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-X01`

- [Non-specification artifacts are not inspected by this gate](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-X02`

- [External requirement citations are not mandatory](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-X03`

- [A spec missing from disk is left out of the declared codes](layers/gate.md#crvcd--codereferencevalid--cross-referenced-requirement-codes-must-resolve-to-existing-units) `CRVCD-E01`

- [Changed and removed fields change, added ones do not](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B01`

- [A changed field names its rules, here and in the dependents, and their tests](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B02`

- [The gate is divergence with the impact, and passes without](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B03`

- [The impacted tests are listed for the selection](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B04`

- [The rules the change's own revision revises or checks answer the impact](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B05`

- [A rule is answered by a revision added to its own spec, even one not yet in git, or by the changed spec's naming its full code; a short code answers only its own spec's rule](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B06`

- [The dependent units are found through the code](layers/gate.md#cnimc--contractimpact--a-changed-field-names-the-rules-that-use-it-and-their-tests) `CNIMC-B07`

- [A contract in code mode is the file its generate command prints; another mode is skipped](layers/gate.md#cnmdc--contract-modes--which-side-of-a-contract-rules-and-its-twins-in-other-artifacts) `CNMDC-B01`

- [A twin with its namesake's fields passes; one with no namesake diverges; a file with no twin is skipped](layers/gate.md#cnmdc--contract-modes--which-side-of-a-contract-rules-and-its-twins-in-other-artifacts) `CNMDC-B02`

- [A contract that differs from what its command prints fails; a command that fails is pending](layers/gate.md#cnmdc--contract-modes--which-side-of-a-contract-rules-and-its-twins-in-other-artifacts) `CNMDC-E01`

- [A twin missing a field of its namesake, or carrying one it lacks, fails naming both](layers/gate.md#cnmdc--contract-modes--which-side-of-a-contract-rules-and-its-twins-in-other-artifacts) `CNMDC-E02`

- [A data model whose every table names a spec passes, and its file is confronted with what its command prints](layers/gate.md#cnmdc--contract-modes--which-side-of-a-contract-rules-and-its-twins-in-other-artifacts) `CNMDC-B03`

- [A table naming no spec of the map fails naming it](layers/gate.md#cnmdc--contract-modes--which-side-of-a-contract-rules-and-its-twins-in-other-artifacts) `CNMDC-E03`

- [Every version an operation promises has a test that calls it at that version](layers/gate.md#cnprc--contract-proof--every-promised-version-tested-every-api-workflow-a-declared-scenario) `CNPRC-B01`

- [An API workflow tagged with a scenario a spec declares passes](layers/gate.md#cnprc--contract-proof--every-promised-version-tested-every-api-workflow-a-declared-scenario) `CNPRC-B02`

- [A promised version no test calls fails naming it; a call outside a test proves nothing](layers/gate.md#cnprc--contract-proof--every-promised-version-tested-every-api-workflow-a-declared-scenario) `CNPRC-E01`

- [A workflow naming a scenario no spec declares fails naming it](layers/gate.md#cnprc--contract-proof--every-promised-version-tested-every-api-workflow-a-declared-scenario) `CNPRC-E02`

- [A status emitted and not declared is accused by number](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B01`

- [A status declared and emitted by no path is accused as a phantom](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B02`

- [A faithful table passes](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B03`

- [The 500 of the top-level try/catch is not charged](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B04`

- [The 5xx range covers, the 4xx range does not](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B05`

- [A status that lives only in a comment is not emitted](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B06`

- [Without the contract section there is nothing to confront](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B07`

- [Code that returns no status is skipped](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B08`

- [A literal status passed to a local helper counts as emitted](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B09`

- [With a dynamic status the phantom side goes quiet and the literals still count](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B10`

- [Without a declared dialect the verdict is Pending](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B11`

- [An explicit opt-out of the http_status field is honoured](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B12`

- [The lexicon comes from the project's dialect, not from the gate](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-I01`

- [A dialect declared by hand teaches the gate its own lexicon](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-I02`

- [A named constant is worth the number it means](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-I03`

- [The gate does not demand the generic ranges](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-X01`

- [The gate does not judge when each status is right](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-X02`

- [The gate does not charge the phantom side under a dynamic status](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-X03`

- [Without a built map the confrontation is pending](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-E01`

- [Linked code gone from disk is pending, not a code without status](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-E02`

- [A dialect status pattern that does not compile is pending](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-E03`

- [The API catalog's Responses section is the output contract](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B13`

- [Each code file is read with its own dialect's http_status](layers/gate.md#csdcn--contractstatusdeclared--the-output-contract-lists-the-status-codes-the-code-really-returns-and-only-those) `CSDCN-B14`

- [What is no API unit leaves without a verdict](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-B01`

- [The feature must carry the contract scenario](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-B02`

- [A test of the unit must name the contract code](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-B03`

- [The contract test must load the OpenAPI document](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-B04`

- [The contract regime tag comes from the project](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-B05`

- [Scenario and a contract test that loads the document pass](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-B06`

- [A code file with no spec beside it leaves without a verdict](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-E01`

- [A test that cannot be read is read by its path](layers/gate.md#cntsf--contracttested--an-api-unit-is-proven-against-the-projects-openapi-document) `CNTSF-E02`

- [A payload change carries a minor or a major, and a version bumped with no change passes](layers/gate.md#cnvrc--contract-version--every-change-of-the-contract-carries-its-jump-and-every-client-its-version) `CNVRC-B01`

- [A handler whose evidence changed with no jump of its operation needs a patch; a comment alone does not](layers/gate.md#cnvrc--contract-version--every-change-of-the-contract-carries-its-jump-and-every-client-its-version) `CNVRC-B02`

- [A call at the operation's version, or at one the contract still serves, passes](layers/gate.md#cnvrc--contract-version--every-change-of-the-contract-carries-its-jump-and-every-client-its-version) `CNVRC-B03`

- [A call at a version the contract neither has nor serves diverges, naming it and the contract's](layers/gate.md#cnvrc--contract-version--every-change-of-the-contract-carries-its-jump-and-every-client-its-version) `CNVRC-B04`

- [A payload change with no jump or a patch, an operation whose carried schema changed, and a version going down fail naming each](layers/gate.md#cnvrc--contract-version--every-change-of-the-contract-carries-its-jump-and-every-client-its-version) `CNVRC-E01`

- [Confronting an artifact that is not a spec skips](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B01`

- [A spec containing no count declarations skips](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B02`

- [A declared file count matching the number of files on disk passes](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B03`

- [A declared file count that differs from disk fails](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B04`

- [A declared regex pattern counts occurrences across files instead of file count](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B05`

- [A declared regex occurrence count that differs from reality fails](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B06`

- [A glob pattern matching zero files fails with a path warning](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B07`

- [An invalid glob expression fails reporting the glob syntax error](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B08`

- [An invalid regex pattern fails reporting the regex syntax error](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B09`

- [Divergent count stated in adjacent prose fails even if marker matches](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B10`

- [Non-restrictive complements attached to prose labels are confronted as total count](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B11`

- [Qualifying words attached to prose labels indicate subsets and are not accused](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B12`

- [Arbitrary numbers in prose without declaration markers are ignored](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B13`

- [Numerical claims without declaration markers never trigger confrontation](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-I01`

- [Matching markers cannot conceal lying prose](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-I02`

- [Zero matched files indicates path error rather than legitimate zero count](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-I03`

- [The gate does not guess what to count from arbitrary text](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-X01`

- [Specs without count markers are not penalized](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-X02`

- [Prose phrases qualifying subsets are not accused as total count divergences](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-X03`

- [Only files are counted, never directories](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-B14`

- [An unreadable file fails the pattern count naming it](layers/gate.md#cnhnc--counthonored--a-numerical-assertion-written-in-a-spec-must-match-reality-in-code) `CNHNC-E03`

- [A cited rule of another unit must realize the product; references are no citation](layers/gate.md#cuccr--crossunitcitation--a-rule-of-another-unit-a-spec-cites-lives-in-the-product) `CUCCR-B01`

- [The imports are read by the dialect's pattern and resolved to files of the map](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B01`

- [dep-declared names each import of a governed file with no flag, and the code it would carry](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B02`

- [dep-honored names each flag whose code is not the one its import resolves to](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B03`

- [used-by-declared names each imported symbol whose flag is missing or wrong, and each flag nobody imports](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B04`

- [The fixers write the dependency and used-by flags, correct a wrong code, and remove a stale flag](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B05`

- [A re-export declares the names it lists, and an inline import brings the member it reads](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B06`

- [Tests, test support and flows take part in the chain](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B07`

- [A kinded dependency needs a declared kind, and no import](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B08`

- [An import of types only is flagged as such](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B09`

- [Imports by name are flagged per file](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B10`

- [The fixer finds a declaration whose name ends in a letter outside ASCII](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B11`

- [Without import patterns the chain is pending, and a commented import is none](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B12`

- [A Go import block is read import by import](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B13`

- [An import path divided by another separator resolves by it](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B14`

- [The symbol of a listed used-by flag is written inside the comment](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B15`

- [A flag whose kind contradicts its import is named](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B16`

- [A line holding two statements of one module takes one flag](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B17`

- [Each importer is read with its own dialect](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B18`

- [A symbol no declaration of the file names keeps its name in the flag the fixer writes](layers/gate.md#dcgdp--dependencychain--every-import-flagged-with-the-code-it-uses-and-every-symbol-with-who-uses-it) `DCGDP-B19`

- [A spec still carrying a Dependencies table diverges, pointing at the migration](layers/gate.md#dphnd--dependencyhonored--a-spec-declares-no-dependency-the-code-does) `DPHND-B09`

- [Tokens defined, states designed, components specified; nothing to confront is skipped](layers/gate.md#dsgtd--design-gates--the-design-as-files-confronted-with-the-code-and-the-specs) `DSGTD-B01`

- [A token the design lacks, a state with no frame, and a component with no spec fail naming each](layers/gate.md#dsgtd--design-gates--the-design-as-files-confronted-with-the-code-and-the-specs) `DSGTD-E01`

- [A mandatory document that does not exist fails](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B01`

- [A document that exists and does not mention the unit fails](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B02`

- [A mention by the identity code counts as documented](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B03`

- [A mention by the file name also counts](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B04`

- [Satisfying one of two duties is not enough](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B05`

- [Without a declaration nothing is charged](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B06`

- [A layer with no trigger is not charged](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B07`

- [Aggregated, the verdict is one per document](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B08`

- [In a document with sections only a title of its own documents the unit](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B09`

- [The duty starts from the spec, not from the code](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-I01`

- [The layer used is the UNIT's, not the node's](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-I02`

- [Without a map the aggregated verdict is skipped](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-I03`

- [The gate does not understand the document's content](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-X01`

- [The gate does not decide which documents are mandatory](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-X02`

- [A YAML comment is not a Markdown heading](layers/gate.md#dcrqd--docrequired--the-aggregated-document-the-unit-must-feed) `DCRQD-B10`

- [A reference that brings the passage it announces passes](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B01`

- [A reference that only points is accused](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B02`

- [A quotation counts in any written tradition](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B03`

- [A path inside a code fence is an example, not a reference](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B04`

- [The spec citing its own path is identifying itself](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B05`

- [A rule code is not a revision](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B06`

- [Only the spec is charged](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B07`

- [A revision cited with an explanation on the same line passes](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B08`

- [With no map the confrontation is skipped](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-B09`

- [The ruler matches structure, never vocabulary](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-I01`

- [The on-line explanation escape belongs to the revision, not to the path](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-I02`

- [The verdict names the line and shows what it says](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-I03`

- [The gate does not judge whether the accompanying content is faithful](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-X01`

- [The gate marks and does not block](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-X02`

- [Measuring explanation errs on the permissive side](layers/gate.md#dscdc--docselfcontained--the-spec-has-to-stand-on-its-own) `DSCDC-X03`

- [An artifact that is not a spec is skipped](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-B01`

- [A project with no templates directory is skipped](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-B02`

- [A spec no template reaches fails, naming the spec](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-B03`

- [A spec a template reaches passes](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-B04`

- [A template that does not compile skips with no message](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-B05`

- [The coverage is computed once per project root and map](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-B06`

- [Another spec's orphan status never fails the confronted spec](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-I01`

- [A reached spec passes without any page having been built](layers/gate.md#dccvd--docscovered--every-spec-must-reach-some-page-of-the-compiled-documentation) `DCCVD-X01`

- [A compiled document that no longer matches the spec fails](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B01`

- [The verdict names the stale documents](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B02`

- [A compiled document that matches the templates passes](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B03`

- [An artifact that is not a spec leaves without a verdict](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B04`

- [A project with no template directory is not charged](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B05`

- [A template whose document was never produced counts as stale](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B06`

- [A document written by hand is not charged](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B07`

- [A template that cannot be compiled fails](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B08`

- [A project whose specs cannot be read leaves without a verdict](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B09`

- [The comparison happens in memory](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-B10`

- [The gate never repairs what it points at](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-I01`

- [The charge starts from the spec and never from the compiled document](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-I02`

- [The gate does not judge whether the compiled document is good](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-X01`

- [The gate does not run the build even knowing the fix](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-X02`

- [The gate does not charge documents written by hand](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-X03`

- [The compiled document is not confronted as an artifact of its own](layers/gate.md#dcfrd--docsfresh--the-compiled-document-has-to-reflect-the-spec) `DCFRD-X04`

- [A TBD marker defers only with a reason and outside backticks](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B01`

- [Without a map the gates that read edges are Pending](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B02`

- [plan-doctrine-exists skips an artifact that is not a plan](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B03`

- [A plan whose cited doctrine exists passes](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B04`

- [A plan citing missing doctrines fails, naming each once, in order](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B05`

- [A missing doctrine cited on a TBD line is a divergence, naming it](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B06`

- [A citation with no directory, or of a template, seeds nothing](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B07`

- [doctrine-realized skips an artifact that is not a doctrine](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B08`

- [A doctrine with no rules is skipped](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B09`

- [A doctrine whose every rule is realized passes](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B10`

- [The unrealized rules of a doctrine fail, and only they are named](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B11`

- [Unrealized rules that are all deferred with TBD await the owner's decision](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B12`

- [An open question is not a rule to realize](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B13`

- [spec-doctrine-exists skips an artifact that is not a spec](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B14`

- [A spec that declares no realization outside TBD lines is skipped](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B15`

- [A declared rule the map resolved, or present in a resolved doctrine, passes](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B16`

- [A declared rule no resolved doctrine holds fails, naming it](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B17`

- [doctrine-not-duplicated skips an artifact that is not a spec](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B18`

- [A spec with no readable realized doctrine is skipped](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B19`

- [A corpus under four rules is Pending, and four rules are measured](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B20`

- [A spec rule that copies the doctrine rule it realizes fails, naming both and the score](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B21`

- [A near copy with a word changed still fails](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B22`

- [A spec rule with text specific to its unit passes](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B23`

- [A copy on a line deferred with TBD is not charged](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B24`

- [spec-realizes-doctrine skips a non-spec and a project with no configuration](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B25`

- [spec-realizes-doctrine skips a spec whose layer does not demand doctrine](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B26`

- [A rule with no realizes tag fails where the layer demands doctrine, naming it](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B27`

- [A rule that declares what it realizes passes](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B28`

- [A rule deferred with TBD is debt, not failure](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B29`

- [A realizes tag after a blank line declares nothing for the rule above](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B30`

- [The demanding layer is the one of the specified target, by edge or by path](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B31`

- [Only a realizes edge realizes a rule](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-I01`

- [A pair that only shares a rare word is not a copy](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-X01`

- [A resolved doctrine that cannot be read confirms none of its rules](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-E01`

- [Doctrine rules and realizes tags are read at the code length the project declares](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B32`

- [A rule is charged once, and an open question is no rule to realize](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B33`

- [A unit too small to weigh its words takes the project's rules as the corpus of the weights](layers/gate.md#dctrn--doctrine--the-vertical-axis-product-doctrine-exists-is-realized-and-is-never-copied) `DCTRN-B34`

- [An artifact that is not a spec leaves without a verdict](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B01`

- [A spec without the domain section is failed](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B02`

- [A section opened and left empty is failed](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B03`

- [A row filled only with placeholders is not a declaration](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B06`

- [An entry with no owner is failed, and the verdict names it](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B04`

- [An entry whose owner is named passes](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B07`

- [A title that opens with the section's name is not the section](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B08`

- [A waiver with a written reason silences the gate](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-B05`

- [A bare waiver, with no reason, does not waive](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-I01`

- [A non-answer in the owner column is not an owner](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-I02`

- [The gate does not judge whether the declared domain is correct](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-X01`

- [The gate does not read the code to check the validation exists](layers/gate.md#dmdcd--domaindeclared--the-spec-declares-what-the-unit-accepts-and-who-blocks-the-invalid) `DMDCD-X02`

- [A key declared twice turns the gate's verdict into a failure naming the lines, unless switched off or skipped](layers/gate.md#dplct--duplicates--each-gate-confronts-the-repeats-of-what-it-declares) `DPLCT-B01`

- [rule-types counts the rule codes a file defines, not those it cites](layers/gate.md#dplct--duplicates--each-gate-confronts-the-repeats-of-what-it-declares) `DPLCT-B02`

- [The spec catalogue's gates count their declarations](layers/gate.md#dplct--duplicates--each-gate-confronts-the-repeats-of-what-it-declares) `DPLCT-B03`

- [The gates of flags, code and features count their declarations](layers/gate.md#dplct--duplicates--each-gate-confronts-the-repeats-of-what-it-declares) `DPLCT-B04`

- [A code two rows of one table open is declared twice](layers/gate.md#dplct--duplicates--each-gate-confronts-the-repeats-of-what-it-declares) `DPLCT-B05`

- [A file in no clone passes](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B01`

- [A file in a clone fails naming the other side, from either side](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B02`

- [A clone inside one file names only the line ranges](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B03`

- [Clones within the declared threshold are reported, over it they fail](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B04`

- [Without a declared threshold any clone fails whatever the exit code](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B05`

- [jscpd runs once per scan](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B06`

- [An absolute path in the report is read relative to the root](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B07`

- [No report leaves the check Pending naming why](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-E01`

- [The gate runs a pinned jscpd release](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B08`

- [A clone with a side under .git/ or .anchors/ is no clone of the project](layers/gate.md#dplca--duplication--no-code-file-holds-a-block-copied-from-somewhere-else) `DPLCA-B09`

- [Nothing declared and nothing read leaves without a verdict](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B01`

- [A variable read and not declared is named](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B02`

- [A variable declared and not read is named, unless deprecated](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B03`

- [A read in a comment is no read](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B04`

- [With no env_read declared the gate is pending](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B05`

- [A specified file that cannot be read reads nothing](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-E01`

- [Each file is read by its own dialect's env_read](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B06`

- [A declared variable the unit's dependencies read is read](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B07`

- [In the layers the project names, what the unit's dependencies read is asked of its spec, but what the platform provides](layers/gate.md#endcn--envdeclared--the-environment-variables-a-unit-reads-are-the-ones-its-spec-declares) `ENDCN-B08`

- [An artifact that is not a test leaves without a verdict](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B01`

- [Without a built map the gate stays quiet](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B02`

- [A test with no execution stamp is skipped, not failed](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B03`

- [A test whose closure is intact passes](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B04`

- [The passing verdict says what it checked against](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B05`

- [A test whose dependency advanced a revision fails](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B06`

- [The failing verdict names the culprit](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B07`

- [The failing verdict states the fix](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B08`

- [A test whose own file changed is reported separately from its closure](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B09`

- [The culprit list is truncated at five and the remainder counted](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B10`

- [Absence of proof and expired proof are never the same finding](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-I01`

- [A test that never ran is never approved either](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-I02`

- [Truncation never hides the size of the problem](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-I03`

- [The gate does not charge the absence of a green test](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-X01`

- [The gate does not run the test nor judge whether the change broke it](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-X02`

- [The gate's pass and failure read no configuration](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-X03`

- [A score bound to no code is pending where the chain confronts tests](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B11`

- [In the commit hook, a stale test whose own file or culprit has changes outside the index names them and says to stage or stash them](layers/gate.md#evfrv--evidencefresh--the-score-of-this-test-holds-against-todays-code) `EVFRV-B12`

- [A row the tests do not run fails](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-B01`

- [A value is a whole token with its case](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-B02`

- [A label column is display text](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-B03`

- [The rows are the coded outline's tables](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-B04`

- [The test's body is read as the assertion gate reads it](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-B05`

- [Nothing to confront is skipped](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-B06`

- [Tests that cannot be listed fail the gate with the reason](layers/gate.md#exmtx--examplesmatch--every-examples-row-is-a-case-its-tests-run) `EXMTX-E01`

- [An external command exiting with status zero returns Pass](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B01`

- [An external command exiting with non-zero status returns Fail with output](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B02`

- [An external command failing with empty output reports execution error](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B03`

- [Single node execution delegates to RunExternalArgs](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B04`

- [Placeholder file is rewritten to positional parameter](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B05`

- [Placeholder files is rewritten to all positional parameters](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B06`

- [Execution without targets runs once for project scope](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B07`

- [Targets within budget run in a single batch](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B08`

- [Targets exceeding budget are partitioned across batches](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B09`

- [Failure in any batch causes entire execution to fail](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B10`

- [Single target failure detail is truncated at five hundred characters](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B11`

- [Batch failure detail is truncated at four thousand characters](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B12`

- [Environment variable overrides argv limit](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B13`

- [Target paths are passed strictly in argv preventing injection](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-I01`

- [Oversized single target is isolated in its own batch](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-I02`

- [Platform default argv limits are enforced](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-I03`

- [The gate does not parse or interpret linter diagnostics](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-X01`

- [The gate does not aggregate cross-file state across partitioned batches](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-X02`

- [Under --index a command reads the commit's content](layers/gate.md#excmx--externalcommand--executes-external-tools-via-shell-passing-targets-as-positional-arguments) `EXCMX-B14`

- [A file calling a real system with no test passed in a suite that reaches it fails](layers/gate.md#exprs--externalproven--a-file-that-calls-a-real-system-is-proven-by-a-test-that-reached-it) `EXPRS-B01`

- [Outside its subject the gate is skipped](layers/gate.md#exprs--externalproven--a-file-that-calls-a-real-system-is-proven-by-a-test-that-reached-it) `EXPRS-B02`

- [Without a map the gate is pending](layers/gate.md#exprs--externalproven--a-file-that-calls-a-real-system-is-proven-by-a-test-that-reached-it) `EXPRS-E01`

- [A system declared non-blocking only informs](layers/gate.md#exprs--externalproven--a-file-that-calls-a-real-system-is-proven-by-a-test-that-reached-it) `EXPRS-B03`

- [Every failure gate skips an artifact that is not a spec](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B01`

- [A failure rule is read in the heading, table row and bullet forms, not in prose](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B02`

- [A spec that declares no failure is skipped by failure-handled and failure-logged](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B03`

- [Without the dialect patterns the failure gates are Pending](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B04`

- [Without governed code that can be read the failure gates are Pending](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B05`

- [A handling written only in a comment line does not count](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B06`

- [A declared failure with no handling in the governed code fails, naming it](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B07`

- [Any handling path in the governed code passes failure-handled](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B08`

- [A failure marked resilient with a reason is not charged](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B09`

- [A bare resilient marker exempts nothing](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B10`

- [A handling that records nothing fails failure-logged, naming the failure](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B11`

- [A handling that records the occurrence passes failure-logged](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B12`

- [Handling in the code with no failure declared in the spec fails](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B13`

- [Code with no handling is skipped by failure-declared](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B14`

- [Handling in the code and a failure declared in the spec passes](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B15`

- [An Errors section closed with none and a reason passes failure-declared](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B16`

- [The conclusions read the resilient and observing reasons of each failure whole](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B17`

- [A conclusion reason ends at its table cell](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B18`

- [failure-handled and failure-logged never both fail the same spec](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-I01`

- [One handling path answers for every declared failure](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-X01`

- [A failure rule is read at the code length the project declares](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B19`

- [A unit with a fallible source and no declared failure fails, naming the source](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B20`

- [A dependency on a file of a fallible layer is a fallible source](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B21`

- [A fallible call with no handling in its window fails, named by its line](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B22`

- [A fallible call whose result is returned hands its failure to the caller](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B23`

- [A pattern with no propagates group propagates nothing](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B26`

- [A fallible call is cited by the name its pattern's name group says](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B24`

- [A pattern with no name group names no function](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B25`

- [The failure gates read a unit's code with its dialect, and are pending naming them when it is written in several](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B27`

- [A cause names what was found and the rules that now decide the case](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B28`

- [A cause closes a failure only through a rule that exists with its scenario](layers/gate.md#flrai--failure--the-failure-a-spec-declares-must-be-handled-recorded-and-every-handling-declared) `FLRAI-B29`

- [Non-feature artifacts skip confrontation](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B01`

- [A nil graph returns pending without approving](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B02`

- [A feature declaring no scenarios skips confrontation](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B03`

- [A feature with no linked tests returns pending](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B04`

- [Scenarios belonging to non-test surfaces are skipped](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B05`

- [A scenario code completely absent from tests fails](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B06`

- [A scenario code appearing only in comments fails](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B07`

- [Tests implementing scenario codes with exact titles pass](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B08`

- [Tests with matching codes but drifting descriptions issue a warning](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B09`

- [Test titles containing quotes are parsed without truncation](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B10`

- [Sibling scenario codes in composite test titles are extracted](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B11`

- [Shared test titles verify scenario presence through test body](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B12`

- [Test comments contribute to descriptive match but not code presence](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B13`

- [Scenario codes match with exact word boundaries](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B14`

- [Go t.Run declarations are recognized as valid test titles](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B15`

- [Script comment markers are stripped when verifying code presence](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B16`

- [RootCode returns the root requirement code without scenario sub-index](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B17`

- [Missing scenario code is always a failure](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-I01`

- [Descriptive divergence is always an informative warning](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-I02`

- [Code presence ignores comments while description matching reads them](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-I03`

- [Static analysis does not run tests or inspect execution results](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-X01`

- [Non-unit surfaces are left to their respective gates](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-X02`

- [Minor description drift is a divergence, not a failure](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-X03`

- [An unmapped regime tag does not exempt a scenario](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B18`

- [A linked test gone from disk implements nothing while the others still count](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-E01`

- [Comment markers inside strings or glued to a name keep the line](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B19`

- [The drift verdict is written in the project's language](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B20`

- [A parametrised, focused or skipped test is read by its own title](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B21`

- [A failing tests source fails the gate naming the error](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-E02`

- [A support file linked to a feature is not confronted as its test](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B22`

- [A scenario suffix gives each case of a rule its own identity](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B23`

- [Every test that cites the code is compared, not only the first](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B24`

- [A test title that says the scenario's title and more matches it](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B25`

- [A VR code carries its state, and each state's scenario is its own code](layers/gate.md#ftmft--featuretestmatch--scenarios-in-feature-must-be-implemented-in-test-by-code-and-description) `FTMFT-B26`

- [Only a check with a registered fixer is fixable](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B01`

- [A stale date on a committed file is rewritten to its last commit date](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B02`

- [A file with an uncommitted edit takes today's date](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B03`

- [A date that already matches is left alone and reported as nothing](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B04`

- [Only fixable gates, the nodes they apply to and files on disk are touched](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B05`

- [Outside a git repository the file is left untouched](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B06`

- [A file never committed and not edited is left untouched](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B07`

- [Only the date changes, the rest of the file is kept byte for byte](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-I01`

- [A header without the date field is never given one](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-X01`

- [A write that fails is reported as not fixed, with the cause](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-E01`

- [The repair detail is written in the project's language](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B08`

- [The fix writes the missing header from the map](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B09`

- [The fix gives a file with an identity and no code of its own a code unique in the map](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B10`

- [FixWithConfig gives the fixers the project's config for that run](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B11`

- [Each repair says whether it moved lines](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B12`

- [The date repair answers each file from one snapshot of the repository](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B13`

- [The fix gives a date-only change HEAD's date back](layers/gate.md#fxixx--fix--the-self-healer-that-applies-the-mechanical-safe-repairs-of-check---fix) `FXIXX-B14`

- [The flag gates skip what is not a flag, and a flag with no scenario](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B01`

- [A flag whose every condition is in the grammar passes](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B02`

- [A condition in prose fails the grammar, naming the scenario](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B03`

- [A flag that declares the absent case passes completeness](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B04`

- [A flag without the absent case fails, naming the waiver](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B05`

- [The absent waiver needs a written reason, outside backticks](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B06`

- [Only a citation of a G code is confronted](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B07`

- [A citation of a declared scenario passes](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B08`

- [Citations of scenarios that do not exist fail, each named once and sorted](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B09`

- [Without a map the governance gate is Pending](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B10`

- [A scenario no rule cites fails governance](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B11`

- [A scenario with a reasoned governance waiver is not charged](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B12`

- [Without a map the coverage gate is Pending](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B13`

- [Coverage is judged per scenario](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B14`

- [A scenario no test names fails as having no test](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B15`

- [A written test not yet proven is told apart: not ingested, or ingested and not green](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B16`

- [A gate that could not measure never answers Pass](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-I01`

- [No waiver is accepted without a written reason](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-X01`

- [A gated-by citation is read at the code length the project declares](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B17`

- [Flags that cannot be read leave the citation Pending, naming the flags folder](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-E02`

- [With a tests source a flag scenario is written only when a title cites it](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B18`

- [A failing tests source fails flag-covered naming the error](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-E03`

- [A flag scenario is green only by its own proof](layers/gate.md#flscf--flagscenarios--the-scenarios-a-feature-flag-declares-are-written-complete-cited-and-tested) `FLSCF-B19`

- [A gate on a frozen part answers frozen, with the reason](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-B01`

- [A frozen rule leaves the questions asked of a rule](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-B02`

- [The freeze marks and records are confronted](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-B03`

- [A change to a frozen part is told and goes on](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-B04`

- [Frozen verdicts are counted apart](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-B05`

- [Thawing gives back the verdicts](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-I01`

- [With no map the freezes are not confronted](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-E01`

- [A frozen folder that holds no file is named](layers/gate.md#frgtf--frozen-gates--a-frozen-part-is-quiet-and-told-when-touched) `FRGTF-B06`

- [A gate reaches only the kinds it declares](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B01`

- [A gate that names labels reaches only the nodes carrying one](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B02`

- [One excluded label is enough to keep a node out](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B03`

- [Exclusion wins over the positive label filter](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B04`

- [A gate demanding a mark reaches only the targets that carry it](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B05`

- [An unreadable target does not apply](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B06`

- [A gate with no applicable target does not run at all](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B07`

- [A gate whose required binary is absent steps aside](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B08`

- [A waiver by target spares one node and confronts the rest](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B09`

- [An aggregate gate runs once and reports against the scope](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B10`

- [A judgment gate asks for judgment when nothing has answered it](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B11`

- [A judgment gate reads the stamp an earlier judgement left](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B12`

- [A judgement recorded as waived becomes Skip and never Pass](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B13`

- [A gate declaring neither a command nor a check is undetermined](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B14`

- [Each verdict level does what the gate's severity says](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B15`

- [Only the obligations gate produces assumed debt](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B16`

- [The engine reconfigures the code grammar before running anything](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B17`

- [The plain entry point runs with the map and no Structure](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B18`

- [The entry point that carries the Structure hands it to the checkers](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B19`

- [The entry point that knows the sweep kind honours the full-sweep scope](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B20`

- [The entry point that honours a waiver by target keeps the gate running](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B21`

- [A vendored file is out of every internal ruler and still reached by an external command](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B22`

- [A gate declared with run executes the custom runner even when canonical specifies check](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B23`

- [A waiver by target never removes the gate from the list](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-I01`

- [Stepping aside, not measuring and failing are three different answers](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-I02`

- [A waived target leaves the failure tally without leaving the report](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-I03`

- [The reported target of an aggregate gate is the scope](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-I04`

- [The engine does not decide whether a target is correct](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-X01`

- [The engine does not compute the verdict of a judgment gate](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-X02`

- [The engine invents neither a map nor a Structure nor a waiver](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-X03`

- [A target declared with nothing to measure is skipped with its reason](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B24`

- [The gate's reach is offered to the runs that choose what to measure](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B25`

- [The gates read files from the source set](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B26`

- [The gates ask whether a file changed through the source set](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B27`

- [A gate that breaks fails its target and the check goes on](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B28`

- [Under an index source no gate reads the tree](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-I05`

- [A gate presupposing an undeclared field asks nothing](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B29`

- [Git is read once per run, and forgotten when the run writes files](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B30`

- [A run reads each file once, and again after a tool](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B31`

- [The gates run side by side, and one after another when asked](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B32`

- [A gate's shape is answered without reading the node](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B33`

- [A target older than the legacy cutoff answers with the legacy severity](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B34`

- [A tool that exits 77 measured nothing: a skip, kept in no cache](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B44`

- [A project run is keyed on every node the gate applies to, not on the change's slice](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B45`

- [A judgment given against another ruler is asked again](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B47`

- [A batch tool runs only over the files it has not passed as they are](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B46`

- [A tool that reads only its inputs is keyed on them](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B43`

- [A tool is not run again over the same inputs](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B35`

- [An external file — a guide read from a URL — is out of every gate](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B36`

- [Past the legacy deadline, every target answers with the gate's own severity](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B37`

- [An awaited decision has its own level, bars where the gate bars, and counts apart](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B38`

- [A tool over the whole project or a batch holds a lease of the load queue while it runs, at the gate task's level, and none with no load:](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B39`

- [A waived target is still confronted, and the report says what the waiver spared](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B40`

- [A waiver restricted to a target that spared nothing is listed](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B41`

- [A layer's severity lowers what each level of a gate's verdict does on its files, and never raises it](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B42`

- [A judgment per edge asks only what moved](layers/gate.md#gteng--gateengine--which-gates-reach-which-node-and-what-the-run-concludes) `GTENG-B48`

- [The guidance points to the agreement](layers/gate.md#gdgtg--guidance-gates--the-working-agreement-is-one-file-and-the-others-point-to-it) `GDGTG-B01`

- [The catalog offers the guidance gates](layers/gate.md#gdgtg--guidance-gates--the-working-agreement-is-one-file-and-the-others-point-to-it) `GDGTG-B02`

- [A headless layer is asked no header](layers/gate.md#gdgtg--guidance-gates--the-working-agreement-is-one-file-and-the-others-point-to-it) `GDGTG-B03`

- [A layer the Estrutura does not have fails](layers/gate.md#hldhd--headerlayerdeclared--the-layer-a-header-declares-is-one-the-estrutura-has) `HLDHD-B01`

- [A layer that differs only in case fails naming both](layers/gate.md#hldhd--headerlayerdeclared--the-layer-a-header-declares-is-one-the-estrutura-has) `HLDHD-B02`

- [Nothing to confront is skipped](layers/gate.md#hldhd--headerlayerdeclared--the-layer-a-header-declares-is-one-the-estrutura-has) `HLDHD-B03`

- [Confronting an artifact that is not a spec skips](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B01`

- [Confronting without a graph returns Pending](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B02`

- [Confronting a spec without a declared code skips](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B03`

- [A testID prefix matching the spec identity code passes](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B04`

- [An orphan testID prefix with code shape fails](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B05`

- [A testID prefix matching another declared unit is accepted as legitimate reuse](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B06`

- [A visual regression baseline with a divergent code fails](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B07`

- [A baseline of one of the unit's rules is read by its unit code](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B11`

- [Short testID prefixes of three letters or fewer pass](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B08`

- [Inconsistency failures cite conflicting acronyms and origin files](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B09`

- [When no orphan testID prefixes or baseline discrepancies exist the gate passes](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B10`

- [Without a map graph the relational gate never approves](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-I01`

- [Cross-unit reuse is never permitted for visual regression baselines](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-I02`

- [Absence of a spec code is never double-charged](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-I03`

- [Common shorthand prefixes of three letters or fewer are not scrutinized](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-X01`

- [The gate does not enforce code presence on specs](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-X02`

- [Components referencing parent screen codes in testIDs are not forbidden](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-X03`

- [A governed file gone from disk is left out and the others are still confronted](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-E01`

- [A spec under a bracketed directory still has its baselines confronted](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-E02`

- [A testID prefix with a code the project renamed to this unit's, or to another unit's, passes](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B12`

- [The testIDs are read by the project's patterns, and without them the gate is pending](layers/gate.md#idcnd--identityconsistent--a-units-spec-identity-must-match-its-exposed-testid-and-visual-baseline) `IDCND-B13`

- [A declared name routes to the function registered under it](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B01`

- [A name that does not resolve answers undetermined](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B02`

- [The routing tries the relational registry before the simpler ones](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B03`

- [The per-node path reads the target file, and a failed read is a failure](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B04`

- [The aggregate path reads no file at all](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B05`

- [An unresolved name in the aggregate path is undetermined too](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B06`

- [An aggregate checker that needs the declaring gate receives it](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B07`

- [Setting the rule letters reconfigures every dependent pattern together](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B08`

- [A file that is empty or only whitespace fails the emptiness ruler](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B09`

- [The identity ruler charges the presence of a scenario code](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B10`

- [A governed file with no identity block fails the header ruler](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B11`

- [A governed file passes with ownership or with reference, never with layer alone](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B12`

- [A file of a recognised layer passes with the layer alone](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B13`

- [A binary file steps aside from the header ruler](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B14`

- [An executable test script steps aside by a different path](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B15`

- [A guide without compliance points fails](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B16`

- [An unresolved name never approves, on either path](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-I01`

- [Every registered name is reachable through exactly one routing path](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-I02`

- [The compliance ruler is recognised in every language of the catalogue](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-I03`

- [The registry does not decide which checks a project runs](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-X01`

- [The registry does not invoke external tooling](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-X02`

- [The registry does not judge whether the text is good](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-X03`

- [A test missing from disk does not hide the codes the other tests name](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-E01`

- [With a tests source a scenario is written only when a title cites it](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B17`

- [A failing tests source fails scenario-coverage naming the error](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-E02`

- [A support file is neither run nor counted as naming a scenario](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B18`

- [A feature scenario is recognised in any Gherkin language](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B19`

- [Scenario coverage charges what the spec defines, not what it cites](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B20`

- [Scenario coverage tells a missing test apart from a test never run](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B21`

- [Scenario coverage honours a layer that dispenses tested-by](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B22`

- [Mutation score passes at the threshold and fails below it naming the survivors](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B23`

- [A missing or stale mutation signal is pending, unless it met the floor](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B24`

- [A score between acceptable and desirable is divergence, not failed](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B25`

- [The mutation thresholds come from the report](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B26`

- [The verdict follows the isolated scope and the report reads the delta](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B27`

- [A scope measured at an older revision decides nothing](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B28`

- [Without a repository updated-at skips instead of blaming the file](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B29`

- [A section title in another language fails unless the gate waives it](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B30`

- [The skeletons anchors new emits are born conforming](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B31`

- [A mutation score measured under load is not trusted](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B32`

- [A header below the top fails the header ruler](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B33`

- [Each variant of a rule must be proven](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B34`

- [The header's layer is read as the project declares it](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B35`

- [A file with nothing to cover is not pending](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B36`

- [A file the mutation tool measured with no mutant has nothing to mutate](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B37`

- [Line coverage is held to the gate's floor, or a glob's floor with its reason](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B38`

- [A header in a double-dash comment has its identity](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B39`

- [A header without a code of its own fails, and a code another file owns fails naming it](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B41`

- [A code or ref that is no identity code fails naming the value and the shape of a code](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B45`

- [The header is the block at the top, and a file of no unit is identified by its layer](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B40`

- [Scenario coverage reads the scenarios of a changed rule as stale, and the rest as proven](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B42`

- [Scenario coverage names the suite behind a stale scenario](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B50`

- [A first measure skips, an earlier 0% is a baseline](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B43`

- [Static survivors are out of the score and named in the detail](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B44`

- [The mutation verdict does not depend on the order of the runs](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B46`

- [A check of the file's own text charges only what the change wrote](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B47`

- [Only a check of the file's own text is listed as one](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B48`

- [A failure ingested in another layer names the layer](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B49`

- [A file whose only change from HEAD is its updated_at is sent back to HEAD's date](layers/gate.md#inchn--internalchecks--the-registry-that-routes-a-declared-check-name-to-a-function) `INCHN-B51`

- [An artifact that is not code leaves without a verdict](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B01`

- [Content matching a forbidden pattern fails, naming line and reason](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B02`

- [A rule scoped to a layer charges only that layer](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B03`

- [A rule with no layer holds for all code](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B04`

- [Severity warn records without failing, and the default is error](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B05`

- [A waiver with a written reason on the line waives that line](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B06`

- [The waiver also holds in the comment on the line above](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B07`

- [A bare marker with no reason does not waive](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B08`

- [With no boundary declared the verdict is Pending, never Pass](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B09`

- [An invalid forbid pattern fails visibly](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B10`

- [The pattern is matched against the whole file, catching a multi-line import](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B11`

- [The same rule is expressible in six language dialects](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-I01`

- [A single-line import of the same shape is still caught](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-I02`

- [The waiver holds on any line of the matched stretch](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-I03`

- [A line anchor keeps holding per line](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-I04`

- [The gate does not decide which boundaries exist](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-X01`

- [The gate does not parse the language, it matches text](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-X02`

- [The gate does not judge whether the boundary is the right one to draw](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-X03`

- [A pattern matches the code alone, unless the rule says in_comments](layers/gate.md#lybnl--layerboundary--a-layer-does-not-reach-what-is-not-its-own) `LYBNL-B12`

- [A rule marked at both declared scopes passes](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B01`

- [A rule missing from one end fails, and the verdict names the empty scope](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B02`

- [Two markings on the same side do not satisfy the gate](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B03`

- [A rule left over at one end fails and is named](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B04`

- [Total absence of the prefix is not approval](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B05`

- [A declaration with no prefix returns Pending](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B06`

- [With no scopes declared the ruler is the count](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B07`

- [The marking crosses language](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B08`

- [Ignored directories never count towards parity](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-B09`

- [A marking inside an unreadable directory counts as absent from its end](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-E01`

- [The failing verdict names the rule and the empty scope](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-I01`

- [What was not measured is never approved](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-I02`

- [The gate does not read what each end actually does](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-X01`

- [The gate does not decide which rules live at two ends](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-X02`

- [A file whose comments the project does not declare is not read](layers/gate.md#mrprm--markerparity--the-same-rule-has-to-appear-at-both-ends-that-fulfil-it) `MRPRM-X03`

- [A radar on the floor passes; an ADR with none is skipped](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B01`

- [The table between the markers being the one the data computes passes](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B02`

- [A module's method guide with its four sections passes; another file is skipped](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B03`

- [A module's severity caps what its gates' verdicts do](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B04`

- [A radar off the floor fails naming each defect](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-E01`

- [No markers, or a table other than the one the data computes, fails](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-E02`

- [A guide missing one of its sections fails naming it](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-E03`

- [A winner that hangs on one weight is seen](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B05`

- [An accepted decision reweighed keeps its history](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B06`

- [An accepted decision reweighed in place fails](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-E04`

- [A radar's chart is the one its data computes](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-E05`

- [matrix-honours-guide judges the radar against the method guide](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B07`

- [The guide Anchors ships keeps its shape](layers/gate.md#mtgtm--matrix-gates--the-radars-floor-its-table-the-method-guides-shape-the-modules-severity) `MTGTM-B08`

- [A fresh report that meets the target evidences the requirement](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-B01`

- [A missing, stale or short measure is said](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-E01`

- [A functional requirement is cited by a feature](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-B02`

- [A trigger that holds sends its decision to be revisited](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-B03`

- [A trigger over a field the report lacks fails](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-E02`

- [A decision's value is the record's and the code's](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-B04`

- [A tuned constant diverges](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-E03`

- [trigger-judged asks the judge about each judged trigger](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-B05`

- [A limit past its headroom fails or diverges before it breaks](layers/gate.md#msgtr--measure-gates--requirements-evidenced-and-accepted-triggers-decision-values) `MSGTR-B06`

- [A generated stamp passes the gate, and a change to its snippet fails it](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B01`

- [An ambiguous specifier resolves to the test's workspace, or is skipped](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B02`

- [A stamp per factory key covers only that export](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B03`

- [An automock gets one stamp over the whole module](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B04`

- [A third-party double is not stamped](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B05`

- [A package that shares a project file's basename is not stamped](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B08`

- [The header stays out of a whole-module stamp](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B06`

- [A key added to a stamped double gets a stamp](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B07`

- [An existing stamp is never rewritten](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-I01`

- [A repeated line never anchors a stamp](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-I02`

- [Generator does not refresh a divergent stamp](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-X01`

- [A double detector that does not compile stops the generator with an error](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-E01`

- [An undeclared double detector stops the generator with an error](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-E02`

- [A module missing from disk is skipped and the other doubles are still stamped](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-E03`

- [A member double of an imported binding is stamped for the member it names](layers/gate.md#msgma--mockstampgenerator--writes-the-missing-contract-stamps-and-never-rewrites-one) `MSGMA-B09`

- [An artifact that is not a test leaves without a verdict](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B01`

- [A stamp that matches the module today passes](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B02`

- [A snippet that changed since the stamp was written fails](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B03`

- [The stamp is immune to displacement](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B04`

- [An anchor that vanished fails with its own message](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B05`

- [An anchor occurring more than once is ambiguous and fails](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B06`

- [The declared line count delimits the window](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B07`

- [Without the dialect declared the gate goes quiet](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B08`

- [A double of a module the project does not govern is not charged](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B09`

- [A stamp whose module no longer exists is a finding, not a crash](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B10`

- [The absence of a stamp on a governed double is accused](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B11`

- [A stamp present and correct satisfies both charges](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B12`

- [A dialect regex that does not compile fails loudly](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B13`

- [A dialect regex with no capture group fails](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B14`

- [Another ecosystem's dialect is charged the same way](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B15`

- [The gate recomputes the hash instead of validating the stamp's format](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-I01`

- [The double and the stamp are tied by the module's path](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-I02`

- [A configuration fault fails and a project decision skips](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-I03`

- [The gate does not interpret the code of the stamped module](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-X01`

- [The gate carries no built-in dialect for detecting doubles](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-X02`

- [The gate does not skip the absence of a stamp to accommodate legacy code](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-X03`

- [The gate does not guarantee cryptographic strength](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-X04`

- [A module with a dot in its name is matched to its stamp](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B16`

- [Changing a module checks the doubles stamped against it](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B17`

- [The author of a change refreshes the stamps and gets the doubles to adjust](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B18`

- [A stamp with a non-positive line count is not a stamp](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-E01`

- [A test missing from disk is left out of the doubles of a changed module](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-E02`

- [The modules a test's stamps point at](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B19`

- [The stamps that held before a mechanical rewrite are refreshed after it, and a stamp already stale stays stale](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B20`

- [The chain's flags change no contract](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B21`

- [A flag in a block comment inside a line changes no contract](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B22`

- [The stamp the writer wrote covers an aliased module and a directory's index](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B23`

- [A stamp holds across a change only to comments](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B24`

- [A stamp holds in the merge that brings its branch in](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B25`

- [The stamp index reads each test once and answers every module](layers/gate.md#mcstm--mockstamped--the-double-carries-the-mark-of-the-snippet-it-replaces-and-the-gate-recomputes-it) `MCSTM-B26`

- [A double with no tie fails and the verdict names the loose module](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B01`

- [A double whose factory carries the declared tie passes](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B02`

- [The charge is per module, not per file](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B03`

- [A double with no factory is not charged](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B04`

- [Without the tie shape declared the gate goes quiet](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B05`

- [An artifact that is not a test leaves without a verdict](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B06`

- [A test that doubles nobody leaves without a verdict](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B07`

- [Another runner of the same ecosystem is recognised the same way](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B08`

- [A third-party library double is not charged](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B09`

- [The third-party exemption is not an escape hatch](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B10`

- [A relative import that resolves in the map is an own module](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B11`

- [Another ecosystem's dialect is charged the same way](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B12`

- [What is governed is decided by the graph, never by a prefix list](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-I01`

- [An undeclared tie shape is pending instead of guessing one](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-I02`

- [The verdict counts the loose doubles, not just names them](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-I03`

- [The gate does not check whether the annotated type matches the real module](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-X01`

- [The gate does not cover drift of behaviour](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-X02`

- [The gate carries no built-in tie shape and no built-in ecosystem](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-X03`

- [The gate does not charge third-party library doubles](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-X04`

- [A double with no factory is not charged](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-X05`

- [With no map the verdict is pending, not an external-only skip](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-E02`

- [A factory on the next line is still read, tie and all](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B13`

- [A double of a module another workspace names with the same alias is the project's](layers/gate.md#mctym--mocktyped--every-test-double-must-derive-from-the-module-it-replaces) `MCTYM-B14`

- [nav-annotated names each navigation call with no flag, and each flag naming another screen than its route](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B01`

- [nav-matches-spec names each Out row no flag answers, and each flag the Out table does not declare](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B02`

- [nav-symmetric names each Out with no matching In, and each In with no matching Out](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B03`

- [nav-reachable fails a screen no entry route reaches, and is pending with no entry declared](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B04`

- [The fixer flags a navigation call whose route names one screen, and leaves a back navigation to the author](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B05`

- [On a line ending in a JSX tag the fixer writes the flag where it renders nothing](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B06`

- [A component's navigation counts for every screen that renders it](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B07`

- [A dormant navigation is no edge](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B08`

- [A name two apps share names the screen nearest the file that cites it](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B09`

- [In a file reached by an import that names its symbols, only the navigation inside those symbols' declarations counts](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B10`

- [A screen of an entry layer is entered by its address, and what it leads to is reached from it](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B11`

- [A flag that names its rule counts for that rule's screen](layers/gate.md#ncgnv--navigationchain--every-navigation-flagged-with-the-screen-it-leads-to-and-the-screens-tables-confronted-with-it) `NCGNV-B12`

- [A node that carries the trigger and is absent from the demanded file fails](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B01`

- [A node that carries the trigger and does appear passes](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B02`

- [A node without the trigger contracts no obligation](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B03`

- [A waiver exempts only when it carries a written reason](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B04`

- [A project with no declared obligation is skipped](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B05`

- [An acknowledged debt with a written when yields a divergence](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B06`

- [A bare debt marker keeps failing](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B07`

- [Waiver and debt stay distinct](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B08`

- [The failing verdict offers the three ways out](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B09`

- [The token is derived through the declared form](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-I01`

- [A glob that matches no file produces no violation](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-I02`

- [The node's own identified_as wins over the automatic form](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-I03`

- [The gate does not decide which obligations exist](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-X01`

- [The gate does not understand what the destination does with the token](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-X02`

- [A declaration written in the body is not read](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-X03`

- [An unreadable destination file is not proof, and the others are still searched](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-E01`

- [A must_appear_in glob that does not parse fails naming it](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-E02`

- [The token is found at an identifier's edge, in any script](layers/gate.md#obhnb--obligationhonored--the-cross-cutting-duty-that-lives-outside-the-unit) `OBHNB-B10`

- [The duties in force are the resolved list](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B01`

- [Without packs the duties in force are the inline list](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B02`

- [The pack's duties come first, the inline ones last, with the pack's fields carried over](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B03`

- [A pack duty's reason cites the norm it comes from](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B04`

- [A pack that fails to load keeps the inline duties](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B05`

- [The pack duties are read once per root](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B06`

- [Another set of packs for the same root is read, not served from the cache](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B12`

- [The report gives one status per duty, in the order handed](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B07`

- [A node is a subject only when its header carries the duty's trigger](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B08`

- [A waiver with a reason counts as fulfilled and as waived](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B09`

- [A duty declared pending counts as debt](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B10`

- [Every other subject is missing, and the missing list is sorted](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-B11`

- [Every subject is counted exactly once](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-I01`

- [The report evaluates only the duties it is handed](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-X01`

- [A node whose file cannot be read is not a subject](layers/gate.md#blgtn--obligations--the-duties-in-force-resolved-from-packs-and-config-and-their-status-across-the-project) `BLGTN-E02`

- [An artifact that is not a spec leaves without a verdict](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B01`

- [Whoever OPENED the section is confronted by its content](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B02`

- [An open item bars the spec](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B03`

- [A section closed honestly releases the spec](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B04`

- [An item marked as resolved does not block](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B05`

- [A question with no code is charged](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B06`

- [The count of pending decisions reads the project's own lexicon](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B07`

- [Prose is not an item](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-I01`

- [The section boundary is respected](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-I02`

- [Filling in what the question BECOMES does not close the question](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-I03`

- [The gate does not judge whether the question is good](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-X01`

- [A spec with no section is a divergence item, and the verdict teaches the way out](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-X02`

- [A code the question cites as context does not close it](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B08`

- [An identified open decision awaits a person's decision, naming who decides](layers/gate.md#opqsp--openquestions--a-spec-with-an-open-question-is-not-ready-to-implement) `OPQSP-B09`

- [Every failure a spec declares that a runbook names passes; no runbook, or no failure, is skipped](layers/gate.md#prtns--operations--runbooks-for-the-declared-failures-incidents-closed-by-a-rule) `PRTNS-B01`

- [An incident that names a rule of a spec that exists is closed](layers/gate.md#prtns--operations--runbooks-for-the-declared-failures-incidents-closed-by-a-rule) `PRTNS-B02`

- [A failure no runbook names fails naming it](layers/gate.md#prtns--operations--runbooks-for-the-declared-failures-incidents-closed-by-a-rule) `PRTNS-E01`

- [An incident that names no rule of a spec that exists fails](layers/gate.md#prtns--operations--runbooks-for-the-declared-failures-incidents-closed-by-a-rule) `PRTNS-E02`

- [A limit received from the caller passes](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B01`

- [A limit hidden in a default value is accused](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B02`

- [The NAME bounds the promise](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B03`

- [Sibling functions that paginate are the proof by asymmetry](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B04`

- [A waiver with a written reason leaves the report](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B05`

- [The verdict offers the way out](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B06`

- [Without a declared dialect the verdict is undetermined](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B07`

- [The ruler is agnostic across languages](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-I01`

- [Where the construct is not recognised, the gate stays silent](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-I02`

- [The waiver above a signature is that function's, wherever it stands in the module](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B08`

- [A function that reads through a helper of the module that drains the cursor paginates](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-B09`

- [A comment is no code: a loop or a cursor a comment mentions drains nothing](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-I05`

- [A cursor with no loop does not count as pagination](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-I03`

- [A provider prefix in the name does not hide the promise](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-I04`

- [The gate does not invent a cursor the provider does not offer](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-X01`

- [The gate does not measure performance or page size](layers/gate.md#pghnp--paginationhonored--what-promises-a-set-does-not-return-the-first-page-in-silence) `PGHNP-X02`

- [The PlanPhases function extracts catalogued phase codes](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B01`

- [Non-plan artifacts skip phase ordering confrontation](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B02`

- [Plans without phase headings skip confrontation](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B03`

- [Plans with phase-like sections lacking codes return Diverge](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B04`

- [Plans declaring valid backward phase dependencies pass](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B05`

- [Plans with duplicate phase codes fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B06`

- [Phases depending on uncatalogued phase codes fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B07`

- [Phases depending on themselves fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B08`

- [Phases depending on future phases fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B09`

- [Specifications declaring existing phase dependencies pass](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B10`

- [Specifications declaring missing phase dependencies fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B11`

- [Artifacts declaring valid parents pass](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B12`

- [Artifacts declaring invalid parents, self-parenting, or parent cycles fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B13`

- [Phase dependencies are strictly acyclic and backward-directed](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-I01`

- [Phase and parent targets must exist in the map](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-I02`

- [Parent chains are cycle-free and bounded](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-I03`

- [Phase detection identifies level-three sections regardless of language](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-I04`

- [Small plans are not required to catalog phases](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-X01`

- [Phase duration and calendar timing are not verified](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-X02`

- [Both artifact codes and phase codes are accepted as parents](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-X03`

- [With no map a phase or parent reference is not judged](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-E01`

- [A plan missing from disk does not unresolve the phases of the other plans](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-E02`

- [The dependency is read in any supported language](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B14`

- [A phase may depend on a phase another plan catalogs, and a plan's needs may name one](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B15`

- [Phases of different plans depending on one another in a cycle fail](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-E03`

- [The phases of a plan are listed with their titles and dependencies](layers/gate.md#phorp--phaseordered--plan-phases-and-phase-dependencies-must-be-ordered-and-consistent) `PHORP-B16`

- [The gate passes when every call names a declared stage, every stage is called and recorded, and every workflow calls one or is unguarded](layers/gate.md#pwspp--pipelinewired--the-stages-the-workflows-call-are-the-stages-the-configuration-declares) `PWSPP-B01`

- [A call to an undeclared stage, a stage no workflow calls, a stage asked and never recorded, and a workflow calling none fail the gate](layers/gate.md#pwspp--pipelinewired--the-stages-the-workflows-call-are-the-stages-the-configuration-declares) `PWSPP-B02`

- [With no stage declared, or no workflow found, the gate is pending](layers/gate.md#pwspp--pipelinewired--the-stages-the-workflows-call-are-the-stages-the-configuration-declares) `PWSPP-B03`

- [A stage that releases, recorded by a workflow granting no contents: write, diverges naming both](layers/gate.md#pwspp--pipelinewired--the-stages-the-workflows-call-are-the-stages-the-configuration-declares) `PWSPP-B04`

- [A raw skeleton fails confrontation](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B01`

- [A header field whose value is the marker fails](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B02`

- [A table cell holding only the marker fails](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B03`

- [A title or body line opening with the marker fails](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B04`

- [The verdict names what was left behind](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B05`

- [An artifact with every marker replaced passes](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B06`

- [The marker vocabulary is the project's, and TODO by default](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-B07`

- [A section written on purpose to list pending work is not accused](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-I01`

- [The gate does not judge the quality of replacement text](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-X01`

- [A marker in running prose is not accused](layers/gate.md#plflp--placeholderfilled--the-skeleton-the-generator-emits-must-be-filled-in) `PLFLP-X02`

- [An artifact reached only by the impact radius is skipped](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B01`

- [An artifact with no identity code is skipped](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B02`

- [A changed plan or spec with no declared revision fails](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B03`

- [A changed plan or spec with a valid revision passes](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B04`

- [Citing the revision of another document does not count](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B05`

- [Revisions with non-sequential numbering fail](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B06`

- [Multiple sequential revisions pass and cite the latest](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B07`

- [Revisions written in various markdown formats pass](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B08`

- [A change already explained by the plan revision mechanism passes](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B09`

- [A newly created untracked file is skipped](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B10`

- [A newly created staged file is skipped](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B11`

- [An existing committed file modified without a revision fails](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B12`

- [Outside a git repository the gate trusts the changed list](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B13`

- [RevisionsOf parses declared revisions in order](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B14`

- [A revision written as a section title is read with the others](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B15`

- [Untouched nodes in the impact radius are never charged](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-I01`

- [Revisions must be sequential from one without gaps](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-I02`

- [Files not existing in HEAD are never charged](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-I03`

- [The gate does not judge whether a correction is directional](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-X01`

- [The gate does not enforce identity code presence](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-X02`

- [Without a changed files list the gate skips confrontation](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-X03`

- [A change only in the header and in renamed codes is mechanical and skips](layers/gate.md#pcjpl--planchangejustified--a-modified-plan-or-spec-must-declare-why-it-changed) `PCJPL-B16`

- [A declared concern the plan does not answer fails](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B01`

- [An answer is a marked line, and a TODO answer is not one](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B02`

- [A plan answering every declared concern passes](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B03`

- [An answer naming an undeclared concern fails](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B04`

- [A closed plan is not charged, a plan with no demand is](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B05`

- [No declared concern, or no plan, is skipped](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B06`

- [The failing message shows how to answer](layers/gate.md#plcnp--planconcerns--an-open-plan-answers-every-concern-the-project-declares) `PLCNP-B07`

- [Non-plan artifacts skip confrontation](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B01`

- [Confronting without a map graph returns pending](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B02`

- [A plan with neither revisions nor revisers skips confrontation](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B03`

- [Declaring a revision target that does not exist in the map fails](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B04`

- [A revising plan receives a divergence reminder when the target lacks a top notice](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B05`

- [The divergence reminder on a revising plan clears once the target carries the notice](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B06`

- [A revised plan lacking a top revision notice fails](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B07`

- [A revised plan placing the revision notice after line 40 fails](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B08`

- [A revised plan with top notice but no section amendment markers returns divergence](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B09`

- [A revised plan with top notice and marked section amendments passes](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B10`

- [Markdown alerts and metadata directives are both accepted as valid markers](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B11`

- [Revision notices must be placed within the first 40 lines](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-I01`

- [Missing section amendment markers yield divergence rather than failure](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-I02`

- [The divergence reminder clears once the revised plan is notified](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-I03`

- [Language neutrality allows markdown alerts and metadata directives](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-X01`

- [Prose description quality accompanying revision markers is not evaluated](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-X02`

- [Section amendment markers are not demanded on unrevised plans](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-X03`

- [A callout with no code is no notice](layers/gate.md#plrvp--planrevised--mutual-revision-visibility-between-superseded-and-revising-plans) `PLRVP-B12`

- [Non-plan artifacts skip confrontation](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B01`

- [Missing project configuration returns Pending](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B02`

- [Plans without seeded specifications skip confrontation](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B03`

- [Template specification references are ignored as templates](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B04`

- [Bare specification file names without directory paths are ignored](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B05`

- [Informal path abbreviations without real top-level directories are ignored](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B06`

- [Seeded specifications targeting valid governed layers pass](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B07`

- [Multiple target source file extensions resolve the governed layer](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B08`

- [Seeded specifications targeting declarative layers fail](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B09`

- [Seeded specifications matching no declared layer in a real directory fail](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B10`

- [Multiple seed defects across declarative and undeclared layers are aggregated](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B11`

- [Seeded specifications with no code target owe no code layer](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B12`

- [A seed line declaring @no-code waives the code layer until the spec is born](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-B13`

- [Plan seed validation applies exclusively to plan artifacts](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-I01`

- [Declarative layers reject specification seeding](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-I02`

- [Seed validation evaluates structural layer validity without requiring file existence](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-I03`

- [Casual prose citations and templates are not treated as seeded paths](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-I04`

- [Existing file presence is not required for seeded specifications](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-X01`

- [Plan progress synchronization is not evaluated by this gate](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-X02`

- [Specification content and scenarios within seeded files are not verified](layers/gate.md#psvpl--planseedsvalid--specifications-seeded-in-a-plan-must-target-valid-governed-layers) `PSVPL-X03`

- [A source that lives only in the prose is failed](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B01`

- [The verdict names which source and where its adapter lives](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B02`

- [With the owning plan declared in needs the gate passes](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B03`

- [Every source of the line is confronted on its own](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B04`

- [The source name matches the adapter regardless of case](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B05`

- [A source whose adapter nobody seeds is not charged](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B06`

- [The plan that seeds the adapter is not charged for itself](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B07`

- [A plan with no source line returns Skip](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B08`

- [An artifact that is not a plan returns Skip](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B09`

- [Every source line of the plan is read](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B10`

- [Every letter and digit of the name counts in the match](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-B11`

- [What was not measured is never approved](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-I01`

- [A seeded file off the naming pattern owns nothing](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-I02`

- [The gate does not confront the order of the phases](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-X01`

- [The gate does not demand a needs pointing at nothing](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-X02`

- [The gate does not interpret what the source is for](layers/gate.md#psdpl--plansourcedeclared--a-plan-that-names-a-source-has-to-declare-who-builds-it) `PSDPL-X03`

- [The rows are read by position, and a spec with none is skipped](layers/gate.md#prsnt--presentationgates--the-presentation-validations-confronted) `PRSNT-B01`

- [Every declared value has an appearance](layers/gate.md#prsnt--presentationgates--the-presentation-validations-confronted) `PRSNT-B02`

- [One prop and one condition lead to one appearance](layers/gate.md#prsnt--presentationgates--the-presentation-validations-confronted) `PRSNT-B03`

- [The text shown is a message code, not copy](layers/gate.md#prsnt--presentationgates--the-presentation-validations-confronted) `PRSNT-B04`

- [What changes is something a test can point at](layers/gate.md#prsnt--presentationgates--the-presentation-validations-confronted) `PRSNT-B05`

- [Each gate gets a summary counting its verdicts](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B01`

- [The summary carries the total time and the most expensive run](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B02`

- [Every failed result is listed as a failure](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B03`

- [Only a failure of a blocking gate blocks promotion](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B04`

- [A pending verdict blocks only when its gate blocks and it impedes](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B05`

- [Results awaiting judgement are listed as awaiting judgement](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B06`

- [Per-node verdicts include only confronted nodes, sorted](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B07`

- [A node is failed when a blocking gate failed on it or left it an impeding pending](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-B08`

- [Promotion is refused exactly when something blocks](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-I01`

- [The profile does not decide whether a pending impedes](layers/gate.md#prflo--profile--the-verdicts-of-a-run-gathered-per-gate-and-per-node) `PRFLO-X01`

- [An artifact that is not a plan leaves without a verdict](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B01`

- [An untracked plan is skipped, not failed](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B02`

- [The skip for an untracked plan says how to track it](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B03`

- [A ticked item whose file does not exist is failed](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B04`

- [An open item whose file already exists is failed](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B05`

- [A spec the plan seeds and the progress does not list is failed](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B06`

- [A checkbox item promising no file at all is failed](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B07`

- [The ticked-but-absent finding is reported first](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B08`

- [An item in prose citing no path is not charged](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B09`

- [A progress that agrees with the disk on every item passes](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B10`

- [The verdict names each offending path](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B11`

- [The verdict carries only the directions that found something](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B12`

- [The progress file's name has one definition, derived from the scanner](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-I01`

- [A seed is matched by path, never by the item's text](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-I02`

- [A spec mentioned in the plan's prose is not a seed](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-I03`

- [A template file is never a seeded spec](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-I04`

- [The gate does not charge that the plan is tracked](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-X01`

- [The gate does not judge the content of an item beyond the path](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-X02`

- [The gate does not put the progress file into the map](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-X03`

- [An unreadable progress file is pending](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-E01`

- [The progress file is the one Anchors wrote](layers/gate.md#prhnp--progresshonest--the-progress-file-tells-the-truth-about-the-disk) `PRHNP-B13`

- [The project's own source wins over its family's, and neither declares nothing](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B01`

- [A pattern reads only the map's test files](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B02`

- [The tests are read once per scan](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B03`

- [The tests of a set of files come in file order then line](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B04`

- [A source error is returned with the declaration](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B05`

- [Support files are not read as tests](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B06`

- [Under --index the tests are listed from the commit](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B07`

- [The project's tests are offered to the commands](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B08`

- [Each test file is read by its own dialect's source](layers/gate.md#prtsp--projecttests--the-gates-read-the-projects-tests-through-the-source-the-project-declares) `PRTSP-B09`

- [Returns an empty list of Promotable gates when profile contains no gates](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B01`

- [An informative gate with passes and zero failures is included](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B02`

- [An informative gate with failures is excluded from promotion](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B03`

- [An informative gate with zero passes is excluded as having no data](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B04`

- [A blocking gate is excluded from promotion suggestions](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B05`

- [Returned Promotable populates Gate with the declared gate name](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B06`

- [Returned Promotable records Passou equal to passed node count](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B07`

- [PromotableGates returns candidates sorted deterministically by name](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B08`

- [Multiple clean informative gates are all collected](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-B09`

- [An informative gate is candidate if and only if non-blocking zero failures and positive passes](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-I01`

- [A gate with zero passes is never classified as clean](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-I02`

- [Does not automatically promote gates or modify anchors yaml](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-X01`

- [Does not evaluate gate execution results directly from disk](layers/gate.md#prgtp--promotablegates--identifies-clean-informative-gates-ready-for-promotion-to-blocking) `PRGTP-X02`

- [An artifact that is not a spec leaves without a verdict](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B01`

- [A marked rule whose governed code does not import the cited unit fails](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B02`

- [A citation living only in a comment does not satisfy the charge](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B03`

- [Governed code that imports the cited unit passes](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B04`

- [An import through a different alias still matches](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B05`

- [A declared waiver with a written reason is not charged](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B06`

- [The owner stamp does not demand an import](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B07`

- [A relation claimed in prose, with no mark, is reported as a suspicion](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B08`

- [The mark with no target on the line is reported](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B09`

- [A target declared by rule code is resolved through the map](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B10`

- [A rule code that resolves to nothing is reported as unresolved](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B11`

- [A rule code of the unit itself is not a target](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B12`

- [A rule with no relation claim leaves without a verdict](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B13`

- [An import is what the project's dialect declares](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-B14`

- [Without a map the demand is left pending, not approved](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-E01`

- [Governed code gone from disk leaves the demand pending](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-E02`

- [The claim and the target must be on the same rule line](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-I01`

- [The import is charged on the governed code, never on the test](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-I02`

- [A satisfied charge does not swallow a pending suspicion](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-I03`

- [The gate does not hunt duplicated concepts across the project](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-X01`

- [The gate does not compare the values on the two sides](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-X02`

- [The gate does not decide whether an unmarked prose claim blocks](layers/gate.md#pcbpr--proofcrossesboundary--when-a-rule-claims-a-relation-the-proof-must-reach-the-other-side) `PCBPR-X03`

- [A data read that ties the file to no writer fails, naming it](layers/gate.md#rdwrs--readswritten--every-data-a-header-reads-is-written-by-some-files-header) `RDWRS-B01`

- [A file whose header reads nothing is skipped](layers/gate.md#rdwrs--readswritten--every-data-a-header-reads-is-written-by-some-files-header) `RDWRS-B02`

- [Without a map the gate is pending](layers/gate.md#rdwrs--readswritten--every-data-a-header-reads-is-written-by-some-files-header) `RDWRS-E01`

- [A recording of another version fails](layers/gate.md#rccrs--recordingcurrent--a-recorded-response-is-of-the-system-the-project-speaks-to-today) `RCCRS-B01`

- [A recording past its system's age diverges](layers/gate.md#rccrs--recordingcurrent--a-recorded-response-is-of-the-system-the-project-speaks-to-today) `RCCRS-B02`

- [A file with no recording is skipped](layers/gate.md#rccrs--recordingcurrent--a-recorded-response-is-of-the-system-the-project-speaks-to-today) `RCCRS-B03`

- [A mark that cannot be placed fails](layers/gate.md#rccrs--recordingcurrent--a-recorded-response-is-of-the-system-the-project-speaks-to-today) `RCCRS-E01`

- [Records in shape, each code once, each citation of a standing record, and each accepted decision realised or a process one pass](layers/gate.md#rcgtr--record-gates--the-decisions-confronted-with-one-another-and-with-what-cites-them) `RCGTR-B01`

- [A record file that keeps every record it had at the base passes](layers/gate.md#rcgtr--record-gates--the-decisions-confronted-with-one-another-and-with-what-cites-them) `RCGTR-B02`

- [Records out of shape, codes twice, citations of missing or superseded records fail; an accepted decision nothing realises is pending](layers/gate.md#rcgtr--record-gates--the-decisions-confronted-with-one-another-and-with-what-cites-them) `RCGTR-E01`

- [A record the file had at the base and no longer has fails naming it](layers/gate.md#rcgtr--record-gates--the-decisions-confronted-with-one-another-and-with-what-cites-them) `RCGTR-E02`

- [A reference that does not match the sibling spec fails](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B01`

- [The failing verdict names both sides of the divergence](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B02`

- [A reference equal to the sibling spec passes](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B03`

- [A spec is not confronted](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B04`

- [An artifact with no reference declared leaves without a verdict](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B05`

- [With no sibling spec the gate goes quiet](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B06`

- [A sibling spec that declares no identity counts as no sibling](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B07`

- [The sibling is found by the name convention](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B08`

- [A test file lands on the same sibling its code does](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B09`

- [An intermediate extension is dropped from the stem](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B10`

- [The reference is read whatever the comment syntax of the language](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B11`

- [The accepted identity length comes from the project's Structure](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B12`

- [A leading dot is not a stem separator](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B13`

- [A reference to a code that exists nowhere fails](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B14`

- [Without sibling spec, an existing code still skips](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B15`

- [An inferred identity does not satisfy the reference](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B16`

- [Without a graph, absence is not asserted](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-B17`

- [The ruler is the sibling on disk, never the map](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-I01`

- [The gate never repairs what it points at](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-I02`

- [The gate does not charge the absence of the reference field](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-X01`

- [The gate does not charge the absence of the sibling spec](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-X02`

- [The gate does not consult the map to resolve the reference](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-X03`

- [The gate does not judge whether the spec describes the unit well](layers/gate.md#rfrsr--refresolves--the-reference-points-at-the-spec-that-really-describes-the-unit) `RFRSR-X04`

- [Confronting an artifact that is neither code nor test skips](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B01`

- [Code or test artifacts without region markers skip](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B02`

- [Balanced regions closing with matching identity codes pass](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B03`

- [An opened region that is never closed fails](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B04`

- [An end region marker without an opening marker fails as an orphan close](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B05`

- [An end region marker closing with a different code fails](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B06`

- [Multiple pairing errors are ordered sequentially by line number](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-B07`

- [Region absence is never charged as a failure](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-I01`

- [Pairing defects produce a blocking Fail verdict](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-I02`

- [End markers must explicitly match opening codes](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-I03`

- [The gate does not mandate region markers across all source files](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-X01`

- [Region markers inside specifications or documentation are ignored](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-X02`

- [Internal code semantics inside regions are not evaluated](layers/gate.md#rphrg--regionpairhonored--every-opened-source-region-must-close-with-its-own-identity-code) `RPHRG-X03`

- [feature-spec-match skips a node that is not a feature, and a feature with no coded scenario](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B01`

- [Without a map both gates are Pending](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B02`

- [A feature no spec covers is Pending](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B03`

- [A covering spec that defines no requirement leaves feature-spec-match Pending](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B04`

- [A scenario whose rule the spec no longer declares fails, named as written](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B05`

- [A numbered variant is the same rule](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B06`

- [A data state is defined by its name](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B07`

- [The visual baseline is never charged](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B08`

- [The rules of every covering spec count together](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B09`

- [test-feature-match skips what is not a test, and a test no feature exercises](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B10`

- [A linked feature with no coded scenario leaves test-feature-match Pending](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B11`

- [A code the test names that no scenario declares fails](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B12`

- [A test naming the bare rule where the feature declares its variants](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B13`

- [A revision code is not charged as a rule](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B14`

- [A linked spec or feature that cannot be read contributes nothing](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-E01`

- [Neither gate answers Pass when it had nothing to match against](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-I01`

- [Codes of another unit are never charged](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-X01`

- [A code named only in a comment is not a claim of proof](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-X02`

- [A data state defined with the unit prefix is read at the code length the project declares](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B15`

- [A support file is not confronted as a test](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B16`

- [A test of a declarative unit is not charged a feature](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B17`

- [A test naming a variant its feature does not declare](layers/gate.md#rvmtr--reversematch--every-scenario-still-has-its-rule-and-every-proven-code-still-has-its-scenario) `RVMTR-B18`

- [The targets of a reviewed gate with no review at their revision are to review](layers/gate.md#rvdur--reviewsdue--the-targets-of-a-reviewed-gate-that-no-review-covers-at-their-current-revision) `RVDUR-B01`

- [A gate with no review has nothing to review, and a named gate lists its own](layers/gate.md#rvdur--reviewsdue--the-targets-of-a-reviewed-gate-that-no-review-covers-at-their-current-revision) `RVDUR-B02`

- [A change to a reviewed target makes it to review again](layers/gate.md#rvdur--reviewsdue--the-targets-of-a-reviewed-gate-that-no-review-covers-at-their-current-revision) `RVDUR-B03`

- [Listing what is to review changes no verdict](layers/gate.md#rvdur--reviewsdue--the-targets-of-a-reviewed-gate-that-no-review-covers-at-their-current-revision) `RVDUR-I01`

- [The list never blocks](layers/gate.md#rvdur--reviewsdue--the-targets-of-a-reviewed-gate-that-no-review-covers-at-their-current-revision) `RVDUR-X01`

- [Non-spec artifacts skip confrontation](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B01`

- [A spec with no revision has nothing to confront](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B02`

- [A revision naming no rule cannot be confronted](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B03`

- [A revision naming a rule the spec does not define fails](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B04`

- [A sibling sharing vocabulary and left unmentioned is reported](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B05`

- [Every vocabulary-sharing sibling accounted for passes](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B06`

- [Checked clears the accusation without asserting correctness](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B07`

- [A revised rule is never its own orphan](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-I01`

- [Terms shared by the whole unit do not discriminate](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-X01`

- [A rule's title is its heading, not its usage row](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B08`

- [A revision that revised no rule says so](layers/gate.md#rvorp--revisionorphans--the-rules-a-revision-changed-the-meaning-of-without-saying-so) `RVORP-B09`

- [A revision the branch added whose number the base already uses moves to the next free number](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-B01`

- [After a rebase, only the branch's revision moves, not the base's with the same number](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-B02`

- [When one added revision collides, every added revision of that code moves in order](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-B03`

- [A revision the branch added whose number the base does not use stays](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-B04`

- [A citation is rewritten only on a line the branch added](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-B05`

- [The branch adding the same number twice is refused, naming the code](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-B06`

- [A revision the base has is never renumbered, even with its explanation edited](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-I01`

- [Rewriting is one pass, and a chain of renames never cascades](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-I02`

- [Does not rewrite a revision cited without its unit code](layers/gate.md#rvrnr--revisionrenumber--the-revisions-a-branch-added-move-to-a-free-number-when-the-base-took-theirs) `RVRNR-X01`

- [A risk's exposure is its probability times its impact](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B01`

- [An exposure that is not the product, or a number that does not read, fails](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-E01`

- [Each risk is owned by a declared role](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B02`

- [A risk with no owner, or an undeclared one, fails](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-E02`

- [An open risk at the threshold names its response](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B03`

- [An open risk at the threshold whose response is prose alone fails](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-E03`

- [An accepted risk cites the accepted decision that accepts it](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B04`

- [An accepted risk with no accepted decision fails](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-E04`

- [A threat whose control is implemented is cited by the code](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B05`

- [A threat said implemented that no code cites diverges](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-E05`

- [An open vulnerability inside its deadline passes](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B06`

- [A vulnerability past its deadline fails when severe, and is pending otherwise](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-E06`

- [data-class-honoured asks whether classified data leaks](layers/gate.md#rskix--risk-gates--risks-threats-and-vulnerabilities-confronted-with-their-numbers-owners-decisions-code-and-deadlines) `RSKIX-B07`

- [An artifact that is not a screen leaves without a verdict, and says why](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B01`

- [A screen with no named route fails](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B02`

- [A navigation row carrying a generic term fails](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B03`

- [A screen with a named route and concrete neighbours passes](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B04`

- [Route and navigation are recognised in either declared language](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B05`

- [The header's declared layer wins over the node's tags](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-I01`

- [A generic term in prose is not accused](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-I02`

- [No layer other than screen is charged for a route](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-X01`

- [The declared route is not confronted against the real router](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-X02`

- [A navigation section ends at any heading](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B06`

- [A spec whose header names a layer tagged screen is a screen](layers/gate.md#rtdcl--routedeclared--a-screen-declares-how-one-arrives-and-names-its-neighbours) `RTDCL-B07`

- [Non-spec artifacts skip confrontation](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B01`

- [Specifications without declared routes skip confrontation](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B02`

- [Specifications with declared routes return Pending when route registry is unconfigured](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B03`

- [Invalid route registry glob patterns return Pending](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B04`

- [Route registry files containing zero registered routes return Pending](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B05`

- [Declared screen route matching a component navigation prop passes](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B06`

- [Declared screen route matching a navigation stack parameter type entry passes](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B07`

- [Declared backend route matching an HTTP resource registration passes](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B08`

- [HTTP method verb prefixes are stripped when evaluating declared routes](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B09`

- [Route paths match regardless of leading slash differences between specification and code](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B10`

- [Custom route pattern regex matches custom route registration patterns](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B11`

- [Custom route pattern regex that is malformed or lacks capture groups returns Pending](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B12`

- [Declared routes missing from all registered route definitions fail](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-B13`

- [Route presence is validated only for specifications](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-I01`

- [The gate never approves route existence without inspecting registry files](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-I02`

- [Route matching is slash-normalized between specification and code](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-I03`

- [Missing routes produce a blocking Fail verdict](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-I04`

- [The gate does not require every specification to declare a route](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-X01`

- [Route parameter schemas and payload contracts are not evaluated by this gate](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-X02`

- [Route access permissions and authentication middlewares are outside evaluation scope](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-X03`

- [An unreadable registry file leaves the route pending](layers/gate.md#rtexr--routeexists--declared-route-in-specification-must-exist-in-application-route-registry) `RTEXR-E03`

- [Building an identifier joins the gate and the rule](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B01`

- [A gate with a single verification gains no separator](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B02`

- [The identifier decomposes into gate and rule](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B03`

- [The rule half is empty when the identifier carries only a gate](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B04`

- [A waiver with no reason is refused](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B05`

- [A waiver with no rule name is refused](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B06`

- [A path is refused as the waiver target](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B07`

- [A target marker with nothing after it is refused](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B08`

- [The waiver accepts both granularities](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B09`

- [A waiver that declares targets does not hold for the whole gate](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B10`

- [A waiver by target spares the named codes and confronts the rest](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B11`

- [A waiver with no declared target holds for every code](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B12`

- [An artifact with no code is not reached by a waiver restricted to targets](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B13`

- [Each target carries its own reason](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B14`

- [The commit message declares waivers that survive in the history](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B15`

- [The marker's pattern is the one the message is read by](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B18`

- [A commit marker whose reason is blank is refused](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B16`

- [Two waivers merge instead of forcing a choice](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-B17`

- [A waiver never reaches what nobody waived](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-I01`

- [Every accepted waiver carries a written reason](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-I02`

- [A refusal always reaches the caller as an error](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-I03`

- [The unit does not accept a path as the waiver target](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-X01`

- [The unit does not decide whether a rule passes](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-X02`

- [The unit reads neither files nor the map](layers/gate.md#rluex--rule--the-identity-of-a-verification-inside-a-gate-and-the-waiver-that-names-it) `RLUEX-X03`

- [A spec whose rules the code ignores is accused, and the verdict names them](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B01`

- [A rule waived with a written reason closes the account](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B02`

- [A unit that predates the practice is a divergence item, not a failure](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B03`

- [Declaring the requirement turns the divergence item into a failure](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B04`

- [A spec with no linked code is not this gate's subject](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B05`

- [A waiver with no named rule covers the rule of its line, or every rule outside one](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B06`

- [Requiring the marking never punishes whoever already marks](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-I01`

- [The identity survives a rename](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-I02`

- [The gate does not judge whether the implementation is correct](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-X01`

- [The gate does not demand a mark on EVERY rule](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-X02`

- [A code file that cannot be read is pending, naming the file](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-E01`

- [With data_states.required, the code cites each data state the spec defines](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B07`

- [The rules are looked for in every code file of the unit](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B08`

- [A mention implements no rule](layers/gate.md#rlimr--ruleimplemented--a-spec-catalogues-rules-and-the-code-shows-it-realized-them) `RLIMR-B09`

- [A letter that is not declared in the vocabulary fails](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B01`

- [A declared letter under a claimed section passes](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B02`

- [A section cataloguing rules under a title no letter claims fails](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B03`

- [The same letter claimed by two terms is a conflict in the vocabulary](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B04`

- [With no vocabulary declared the gate confronts the canonical letters](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B05`

- [A heading that is the rule code itself is not a category section](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B06`

- [A section that only cites other sections' codes claims no letter](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B07`

- [A section that defines a code in the first table cell is charged](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B08`

- [A section declared as rule-cataloguing and filled without a code is a divergence](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B09`

- [A section whose table already carries the code is not charged](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B10`

- [A declared section outside sections_require_code is not charged](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B11`

- [A project that does not use sections_require_code changes no behaviour](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B12`

- [A spec with no rule code at all is not this gate's problem](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-I01`

- [The verdict names the letter and where to declare it](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-I02`

- [A filled section with no code is the gap where the scenario loses its anchor](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-I03`

- [The gate does not decide which letters exist](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-X01`

- [Without a declared vocabulary only the letter is charged](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-X02`

- [The gate does not judge whether the letter suits the rule](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-X03`

- [The gate charges traceability, not format](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-X04`

- [A section whose rows cite rules is not charged as a catalogue with no letter](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B13`

- [A subsection of a citing section cites too](layers/gate.md#rltyr--ruletypes--the-rule-vocabulary-is-extensible-but-it-must-be-declared) `RLTYR-B14`

- [The sections are read in any language and by position](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B01`

- [A uses cell lists backticked or comma-separated items](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B02`

- [A rule that does not say what it uses fails](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B03`

- [Nothing to ask about is a skip](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B04`

- [What a rule uses must exist in the spec](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B05`

- [A spec whose rules say nothing yet is a skip](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B06`

- [The fields a rule uses appear in the code the spec governs](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B07`

- [A rule waived by @no-uses is not asked what it reads](layers/gate.md#rlusg--ruleuses--each-rule-says-what-it-uses-and-what-it-uses-exists) `RLUSG-B08`

- [The ruler changes with the guide, the question and the Anchors guide it names](layers/gate.md#rlrvg--rulerrev--the-revision-of-what-a-judge-reads) `RLRVG-B01`

- [No judgment, or no readable guide, has no ruler](layers/gate.md#rlrvg--rulerrev--the-revision-of-what-a-judge-reads) `RLRVG-B02`

- [Non-feature artifacts skip confrontation](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B01`

- [Genuinely assertive outcome steps pass](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B02`

- [Tautological outcome steps citing only the code fail](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B03`

- [Tautological variations wrapped in linking words fail](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B04`

- [Outcome steps citing a code with substantive assertion pass](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B05`

- [Multiple tautological outcome steps are reported sorted and deduplicated](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B06`

- [Outcome steps across recognized dialect keywords are enforced](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B07`

- [Empty and comment lines are ignored](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B08`

- [Non-outcome steps citing codes are ignored](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-B09`

- [Up to two residual content words is classified as a tautology](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-I01`

- [Truly assertive outcome steps are never flagged as tautologies](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-I02`

- [Language recognition covers all supported dialect alternatives](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-I03`

- [Prose style and semantic elegance are not graded](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-X01`

- [Setup and trigger steps are not inspected for code citations](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-X02`

- [Scenario or test presence is not enforced by this gate](layers/gate.md#scass--scenarioasserts--scenario-outcome-steps-must-assert-concrete-verifiable-outcomes) `SCASS-X03`

- [Two scenarios sharing one code are reported](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B01`

- [The report names the repeated code](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B02`

- [The report says how many scenarios share the code](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B03`

- [The report teaches the way out with the project's own code](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B04`

- [The suffix gives each scenario its own identity](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B05`

- [Distinct codes pass](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B06`

- [The verdict is a divergence and never a failure](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B07`

- [An artifact that is not a feature leaves without a verdict](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B08`

- [A feature with no coded scenario leaves without a verdict](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B09`

- [Several repeated codes are reported together in a stable order](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B10`

- [Long titles are shortened in the report](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B11`

- [Grouping is by the complete code, suffix included](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-I01`

- [The message is deterministic](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-I02`

- [The gate does not judge whether the two scenarios describe different behaviours](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-X01`

- [The gate does not look across features](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-X02`

- [The gate does not charge the absence of a code on a scenario](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-X03`

- [The gate does not renumber the scenarios](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-X04`

- [A scenario whose steps copy another's is reported](layers/gate.md#scids--scenarioidentity--two-scenarios-of-the-same-feature-cannot-share-one-code) `SCIDS-B12`

- [An artifact that is not a feature leaves without a verdict](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B01`

- [With no declared vocabulary the canonical letters apply](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B02`

- [A feature carrying no scenario code leaves without a verdict](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B03`

- [Every letter inside the vocabulary passes](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B04`

- [A letter outside the vocabulary is undetermined, not a failure](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B05`

- [The verdict names the letters that are outside and the codes carrying them](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B06`

- [Codes sharing one unknown letter are grouped into a single line](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-B07`

- [The scan is over the shape of a code, never over the vocabulary](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-I01`

- [The code-length pattern is read at every call](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-I02`

- [A valid letter is never named in the verdict](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-I03`

- [The gate does not choose between declaring and remapping](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-X01`

- [The tags accompanying a code are not judged](layers/gate.md#sldsc--scenarioletterdeclared--the-letter-of-a-scenario-code-exists-in-the-vocabulary) `SLDSC-X02`

- [Non-feature artifacts skip confrontation](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B01`

- [Missing or empty rule types in configuration skip confrontation](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B02`

- [Configuration without tag mappings skips confrontation](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B03`

- [Features without coded scenarios skip confrontation](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B04`

- [Codes lacking a recognized rule letter are ignored](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B05`

- [Unregistered scenario tags are ignored](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B06`

- [Scenarios whose classification tags align with code letters pass](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B07`

- [A tag mapped to multiple rule letters passes if any matches](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B08`

- [A multi-coded scenario passes when a tag matches any code](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B09`

- [A scenario tag disagreeing with the code rule letter returns a divergence](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B10`

- [The Diverge verdict cites details of the type divergence](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B11`

- [Multiple mismatch findings are sorted deterministically](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-B12`

- [Classification alignment is evaluated only on feature artifacts](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-I01`

- [Absence of tag mappings prevents speculative enforcement](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-I02`

- [Mismatched scenario types return Diverge rather than Fail](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-I03`

- [Secondary requirement codes prevent false mismatch reporting](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-I04`

- [The gate does not mandate classification tags on every scenario](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-X01`

- [The gate does not decide whether tag or code is erroneous](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-X02`

- [Specifications and test files are not inspected or modified](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-X03`

- [Tags are permitted to map across multiple rule letters](layers/gate.md#stasc--scenariotypealigned--scenario-classification-tags-must-match-the-code-nature-letter) `STASC-X04`

- [An object bound between @schema and @schema-end, its count, its marks and the contract's properties agreeing, passes](layers/gate.md#scbns--schema-bound--the-codes-objects-and-calls-agree-with-the-contract-they-mark) `SCBNS-B01`

- [An object that binds a subset says partial, and is confronted only on its names](layers/gate.md#scbns--schema-bound--the-codes-objects-and-calls-agree-with-the-contract-they-mark) `SCBNS-B02`

- [Every operation of a contract has one handler; one with none, or with several, fails naming them](layers/gate.md#scbns--schema-bound--the-codes-objects-and-calls-agree-with-the-contract-they-mark) `SCBNS-B03`

- [Every @operationId of a file of code names an operation of the contract](layers/gate.md#scbns--schema-bound--the-codes-objects-and-calls-agree-with-the-contract-they-mark) `SCBNS-B04`

- [A block unclosed, nested, closed by another name, with no count or another count, a loose property unqualified, a schema or a property the contract lacks, fails naming each](layers/gate.md#scbns--schema-bound--the-codes-objects-and-calls-agree-with-the-contract-they-mark) `SCBNS-E01`

- [Nothing to confront leaves without a verdict](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-B01`

- [A triggered section the spec lacks fails, named once](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-B02`

- [A section present satisfies the requirement](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-B03`

- [Each trigger reads what the core measures](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-B04`

- [A trigger that cannot be measured is pending, not silent](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-B05`

- [A code file that cannot be read calls for nothing](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-E01`

- [A dependency on types only calls for nothing unless asked](layers/gate.md#scrqr--sectionrequired--the-spec-sections-a-units-code-calls-for-exist-in-its-spec) `SCRQR-B06`

- [An artifact that is not code leaves without a verdict](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B01`

- [Without a declared dialect the verdict is undetermined](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B02`

- [Fewer than three siblings on the same parameter is left alone](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B03`

- [The sibling that does not guard is accused](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B04`

- [When every sibling guards, nothing is accused](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B05`

- [When no sibling guards, nothing is accused either](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B06`

- [The verdict names the function and the parameter](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B07`

- [A waiver with a written reason silences the accusation](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-B08`

- [The gate never judges what the guard does](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-I01`

- [The three conservatism conditions hold together](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-I02`

- [The gate does not invent what an exported function looks like](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-X01`

- [A single function in isolation is not accused](layers/gate.md#sbgrd--siblingguard--sibling-functions-treat-the-same-parameter-consistently) `SBGRD-X02`

- [Two test files of one unit in one layer fail](layers/gate.md#stpus--singletestperunit--a-unit-has-one-test-file-per-test-layer) `STPUS-B01`

- [A declared split passes](layers/gate.md#stpus--singletestperunit--a-unit-has-one-test-file-per-test-layer) `STPUS-B02`

- [Not code, no test, no map](layers/gate.md#stpus--singletestperunit--a-unit-has-one-test-file-per-test-layer) `STPUS-B03`

- [A requirement no scenario tags is failed and named](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B01`

- [A requirement that has a scenario is not accused](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B02`

- [With every requirement tagged the gate passes](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B03`

- [A code merely cited contracts no obligation](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B04`

- [A per-requirement waiver with a written reason waives](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B05`

- [A bare per-requirement waiver does not waive](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B06`

- [A whole-spec waiver drags the waiver to every requirement](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B07`

- [Without the whole-spec waiver the same requirements keep failing](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B08`

- [A bare whole-spec waiver drags nothing](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B09`

- [A spec with no feature returns Skip](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B10`

- [Requirements are looked for across every linked feature](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B11`

- [An artifact that is not a spec returns Skip](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B12`

- [A rule alias needs no scenario of its own](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B13`

- [An alias that stands for no rule fails](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B14`

- [Every waiver requires a written reason](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-I01`

- [Each gate accuses one thing](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-I02`

- [The gate does not judge whether the scenario proves the requirement](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-X01`

- [A cited code produces no accusation](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-X02`

- [The gate does not confront feature against test](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-X03`

- [Without a built map the confrontation is pending](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-E01`

- [A feature missing from disk does not hide the scenarios of the other features](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-E02`

- [Scenarios tagged with a suffix cover the requirement](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B15`

- [A code in the open-decisions section is no requirement](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B16`

- [With data_states.required, a data state the spec defines is a requirement](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B17`

- [A rule marked @retired is no requirement, no rule of the code, and uses nothing](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B18`

- [The requirements are given to a report under the project's data-states choice](layers/gate.md#sfmsp--specfeaturematch--every-requirement-the-spec-defines-has-at-least-one-scenario) `SFMSP-B19`

- [What has nothing to confront leaves both gates without a verdict](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-B01`

- [Every validation is the trigger of a transition](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-B02`

- [A transition from or to an unknown state does not count](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-B03`

- [A validation exempted with a reason is not asked](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-B04`

- [Every error names the message it shows](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-B05`

- [A code file with no spec beside it leaves without a verdict](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-E01`

- [Sections nested under another are found](layers/gate.md#sttrs--statetransitions--every-change-of-a-visual-unit-is-proven-through-what-the-screen-shows) `STTRS-B06`

- [A required state the spec neither registers nor waives fails](layers/gate.md#strqs--statesrequired--every-spec-of-a-layer-registers-the-states-the-project-requires-of-it) `STRQS-B01`

- [Outside its subject the gate is skipped](layers/gate.md#strqs--statesrequired--every-spec-of-a-layer-registers-the-states-the-project-requires-of-it) `STRQS-B02`

- [A state is registered where it is defined, by its name](layers/gate.md#strqs--statesrequired--every-spec-of-a-layer-registers-the-states-the-project-requires-of-it) `STRQS-B03`

- [A layer tagged screen takes the states required of screen](layers/gate.md#strqs--statesrequired--every-spec-of-a-layer-registers-the-states-the-project-requires-of-it) `STRQS-B04`

- [A marked name the code no longer has fails, naming where it is cited](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-B01`

- [Only real marks in comments and in the spec's prose are confronted](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-B02`

- [A line that cites a name on purpose is waived](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-B03`

- [No mark, or another kind of artifact, is skipped](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-B04`

- [A code file whose comments the project does not declare is pending](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-E01`

- [Without a map the gate is pending](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-E02`

- [Each file's names are kept between runs by its revision; a new revision, a file with uncommitted changes or another configuration reads the file again](layers/gate.md#symxs--symbolexists--a-name-marked-as-a-symbol-is-in-the-projects-code) `SYMXS-B05`

- [A test with no assertion fails, named by its line and title](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B01`

- [The body is the block the test's line opens](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B02`

- [A multi-line literal is text, not layout](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B03`

- [An empty test is a label only when the gate says so](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B04`

- [The source's end bounds the body](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B05`

- [Nothing to measure is skipped](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B06`

- [Tests that cannot be listed fail the gate with the reason](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-E01`

- [A test that declares it asserts nothing is left out](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B07`

- [A test at a line the content does not have](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B08`

- [A closer that opens again goes on with the block](layers/gate.md#thats--testhasassertion--every-test-asserts-something-in-its-body) `THATS-B09`

- [A node that is not a feature is skipped](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B01`

- [A project with no filter per level is skipped](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B02`

- [A feature with no filtered level is skipped](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B03`

- [A level with allow accepts only matching codes](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B04`

- [A level with exclude refuses matching codes even when allowed](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B05`

- [Every code of the scenario is confronted without its suffix](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B06`

- [The failure names each refused code with its level, sorted](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B07`

- [Accepted codes pass](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B08`

- [Levels come from the gate's own entries, and two entries add their lists](layers/gate.md#tlcts--testlevelcodes--each-scenario-references-only-codes-its-test-level-accepts) `TLCTS-B09`

- [A test that names what its unit defines exercises it](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B01`

- [An import of the unit's module reaches it](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B02`

- [A test that defines the unit's names exercises a copy](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B03`

- [Short names are anyone's](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B04`

- [The ref's unit must be reached](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B05`

- [A declared invocation reaches the unit it names](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B06`

- [Nothing to confront is skipped](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B07`

- [A declared way to reach the unit passes](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B08`

- [A member of the test's own type is not a copy of the unit's](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B09`

- [Each side is read by its own dialect](layers/gate.md#tsrch--testreach--a-test-reaches-the-unit-it-says-it-tests) `TSRCH-B10`

- [Non-test artifacts skip confrontation](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B01`

- [Confrontation without a dependency graph returns Pending](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B02`

- [A test with no linked feature skips confrontation](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B03`

- [A test whose linked feature cannot be read skips confrontation](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B04`

- [A test whose linked feature declares no scenario codes skips confrontation](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B05`

- [A test containing a declared scenario code passes](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B06`

- [A single declared scenario code is sufficient to pass](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B07`

- [A test containing none of the linked feature scenario codes fails](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B08`

- [A test with transposed or misspelled codes fails exact substring confrontation](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B09`

- [A failing verdict names the linked feature and lists expected codes](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B10`

- [Scenario codes appearing anywhere in test content satisfy traceability](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B11`

- [Traceability is strictly charged on test artifacts](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-I01`

- [Tests without a linked feature are never charged](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-I02`

- [The acceptance threshold requires only one scenario code present](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-I03`

- [Missing graph structure produces Pending rather than approving](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-I04`

- [The gate does not enforce one-to-one scenario coverage](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-X01`

- [Test execution results are not inspected by this gate](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-X02`

- [Scenario codes are not required in standalone test files](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-X03`

- [Test assertion semantics and quality are not evaluated](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-X04`

- [With a tests source a test traces only through its titles](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B12`

- [A failing tests source fails the gate naming the error](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-E03`

- [A support file is not charged with tracing](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B13`

- [A test written over a table traces through its cases' codes](layers/gate.md#tstrt--testtraceable--a-test-linked-to-a-feature-must-declare-what-scenario-it-proves) `TSTRT-B14`

- [The gate skips what is not a spec, and is Pending without a map](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B01`

- [Without the exposed patterns declared the gate is pending, naming the field](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B02`

- [A spec with no readable linked code skips](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B03`

- [A unit that exposes no handle and declares none skips](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B04`

- [A handle exposed, declared and queried passes](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B05`

- [A handle the code exposes and the spec does not declare fails](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B06`

- [A handle the spec declares and the code does not expose fails](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B07`

- [A handle no consumer queries fails when a consumer surface exists](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B08`

- [With no consumer surface the queried end is not charged](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B09`

- [The handle attribute is the one the project declares](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B10`

- [A literal handle counts, also through a derived prop or an object key](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B11`

- [A template handle, or a prefix prop, exposes the prefix as a wildcard](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B12`

- [Only the branches of a conditional handle are handles, never its condition](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B13`

- [A pattern says what it captures, and a project helper is read like any other](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B25`

- [The inventory is read only inside the test surface section](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B14`

- [In a table only the first cell is the id; on any other line every quoted id counts](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B15`

- [The attribute's own name is not a declared id](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B16`

- [A wildcard at either end covers the concrete ids it opens](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B17`

- [A handle is queried when a consumer mentions it; a wildcard, when it mentions the prefix](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B18`

- [The e2e flows the project declares are consumers](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B19`

- [The test files beside the spec, and in its sibling folders, are consumers](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B20`

- [One handle is one line of the report, whatever the spelling at each end](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-I01`

- [A handle only a consumer mentions is not charged to the spec](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-X01`

- [A surface declared with a glob is read from the directory before the first wildcard](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B21`

- [A consumer that names only a longer id does not query the shorter one](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B22`

- [The test linked to the spec's feature is a consumer wherever it lives](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B23`

- [The report shows whether the feature describes each handle](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B24`

- [Linked code that cannot be read is not an end](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-E01`

- [A handle derived from the caller's head is declared, queried and counted](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B26`

- [A consumer that cannot be read leaves the gate pending, not failing](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B27`

- [A file the run's reader does not hold is no consumer, not an unreadable one](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B31`

- [A derived handle whose segment ends it is queried with the id's end or a hyphen after](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B28`

- [A handle of values alone is its file's own head's](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B29`

- [The handle patterns are every dialect's together](layers/gate.md#ticts--testidcontract--a-test-handle-is-one-contract-with-four-ends-the-code-exposes-it-the-spec-declares-it-a-consumer-queries-it) `TICTS-B30`

- [Without the exposed and queried patterns declared the gate is pending, naming the field](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B01`

- [The gate skips when no E2E surface is configured](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B02`

- [The gate skips when no exposed handles exist in code](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B03`

- [A queried handle that exists in code passes](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B04`

- [A queried handle missing from code fails](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B05`

- [The verdict names the missing handle and the querying flows](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B06`

- [A negative assertion on a missing handle fails](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B07`

- [An exposed template handle covers a queried instance](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B08`

- [A regex pattern in a flow matches an exposed prefix head](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B09`

- [A flow handle with runtime interpolation does not trigger a failure](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B10`

- [A marked handle defined in a lookup table counts as exposed](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B11`

- [A template behind a nullish coalescing fallback counts as exposed](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B12`

- [A suffix composed in a child component counts as exposed](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B13`

- [A terminal suffix composed from a prop counts as exposed](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B14`

- [A handle appearing only in a test file does not count as exposed](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-B15`

- [Missing configuration never reports a pass](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-I01`

- [Findings are grouped by handle identifier](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-I02`

- [Negative assertions are checked against code presence](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-I03`

- [Handles exposed in code but unused in flows are not accused](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-X01`

- [Flow expressions requiring runtime execution are not evaluated](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-X02`

- [No default pattern is assumed](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-X03`

- [A declared E2E directory missing from disk skips the gate](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-E01`

- [An unreadable flow or source leaves the verdict pending](layers/gate.md#tqets--testidqueriedexists--every-handle-queried-by-an-e2e-flow-must-exist-in-code) `TQETS-E02`

- [A test file with no retry passes](layers/gate.md#tsrta--testsretried--a-test-that-passed-only-on-a-retry-under-load-stays-in-sight) `TSRTA-B01`

- [A test file with tests passed on retry is listed](layers/gate.md#tsrta--testsretried--a-test-that-passed-only-on-a-retry-under-load-stays-in-sight) `TSRTA-B02`

- [Non-spec artifacts skip confrontation](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B01`

- [Specifications without cited triggers skip confrontation](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B02`

- [Cited triggers return Pending when no vocabulary is declared](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B03`

- [Non-trigger key-value citations are ignored](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B04`

- [Natural language mentions without backticks are ignored](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B05`

- [Valid declared trigger values pass confrontation](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B06`

- [Valid declared obligation names pass confrontation](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B07`

- [An undeclared trigger value fails with a nearest-match suggestion](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B08`

- [An undeclared trigger without close match lists declared triggers](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B09`

- [An undeclared obligation name fails confrontation](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B10`

- [Duplicate citations of triggers or obligations are deduplicated](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B11`

- [Multiple vocabulary errors are sorted deterministically](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B12`

- [The list of declared triggers is capped at four](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-B13`

- [Trigger confrontation applies exclusively to specification artifacts](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-I01`

- [Missing compliance packs produce Pending rather than Pass](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-I02`

- [Trigger keys are limited to recognized compliance predicates](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-I03`

- [Undeclared triggers produce a blocking Fail verdict](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-I04`

- [The gate does not require every specification to cite triggers](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-X01`

- [Code and test artifacts are not checked for trigger citations](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-X02`

- [Code obligation implementation is not evaluated by this gate](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-X03`

- [Unquoted prose text is not evaluated as symbol citations](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-X04`

- [A declared pack that does not load leaves the verdict pending](layers/gate.md#trdct--triggerdeclared--cited-compliance-triggers-and-obligations-must-exist-in-the-declared-vocabulary) `TRDCT-E02`

- [An artifact that is not a spec leaves without a verdict](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B01`

- [A recognised layer leaves without a verdict](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B02`

- [Without a map the verdict is undetermined](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B03`

- [A spec with the three pieces linked passes](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B04`

- [A spec missing a piece is failed, and the verdict names which](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B05`

- [The layer may waive a piece for every spec in it](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B06`

- [The unit may waive a piece in its own spec, with a written reason](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B07`

- [The test is reached in two hops, through the feature](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-I01`

- [Waiving the test while the feature carries a scenario is a contradiction](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-I02`

- [Waiving the test demands saying where the proof is, and the place must exist](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-I03`

- [A waiver covers only the piece it declares](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-I04`

- [The gate does not confront whether the pieces MATCH one another](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-X01`

- [A per-rule waiver in a table row does not waive the unit](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B09`

- [A piece declared TO BE DEVELOPED leaves the verdict undetermined](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B08`

- [The gate does not judge the QUALITY of any piece](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-X02`

- [A test missing from disk does not orphan a reference another test resolves](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-E01`

- [A feature missing from disk does not hide the scenario of the covered feature](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-E02`

- [A waiver in a rule's body is the rule's, not the unit's](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B10`

- [The contradiction with the feature's scenarios names the marker the spec wrote, at its line](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B11`

- [A spec that waives its code while a module is tied to it fails](layers/gate.md#uncma--unitcomplete--the-pieces-that-realize-a-spec-exist) `UNCMA-B12`

- [A declaration matching its code line passes](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B01`

- [A declaration whose code line says another value fails](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B02`

- [Comment and blank lines between declaration and code are skipped](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B03`

- [Copies of the same key with different values are reported](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B04`

- [The value a rule declares in the spec is the source](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B05`

- [Without a declared pattern the gate skips and says how to enable it](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B06`

- [A declaration with nothing below annotates nothing](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B07`

- [An anchor inside prose is a mention, not a declaration](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-B08`

- [A pattern with fewer than two capture groups is treated as not declared](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-I01`

- [Declarations are indexed once per graph instance](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-I02`

- [With no built map the verdict is never approval](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-I03`

- [A prose rule declares no value](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-X01`

- [A literal nobody declared is not charged](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-X02`

- [A spec missing from disk does not drop the values of the other specs](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-E01`

- [A code file missing from disk does not hide the copies in the other files](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-E02`

- [A declared value anchor with too few groups is named, not called undeclared](layers/gate.md#vlanv--valueanchored--a-replicated-key-is-declared-where-it-is-used-and-every-copy-carries-the-same-value) `VLANV-E03`

- [A variant no scenario of its rule names fails, naming it](layers/gate.md#vrprs--variantsproven--a-rule-that-names-its-variants-is-proven-once-per-variant) `VRPRS-B01`

- [A rule that follows another's variants diverges while one of them is unproven](layers/gate.md#vrprs--variantsproven--a-rule-that-names-its-variants-is-proven-once-per-variant) `VRPRS-B02`

- [A spec naming no variants, with no feature, or no spec at all, is skipped](layers/gate.md#vrprs--variantsproven--a-rule-that-names-its-variants-is-proven-once-per-variant) `VRPRS-B03`

- [A rule following a rule that names no variants fails](layers/gate.md#vrprs--variantsproven--a-rule-that-names-its-variants-is-proven-once-per-variant) `VRPRS-E01`

- [Without a map the gate is pending](layers/gate.md#vrprs--variantsproven--a-rule-that-names-its-variants-is-proven-once-per-variant) `VRPRS-E02`

- [A version kept or raised passes](layers/gate.md#vrfra--versionforward--a-change-to-a-products-version-moves-it-forward) `VRFRA-B01`

- [A version that goes back, moves sideways, cannot be read or disagrees fails naming the product](layers/gate.md#vrfra--versionforward--a-change-to-a-products-version-moves-it-forward) `VRFRA-B02`

- [A version HEAD did not hold passes](layers/gate.md#vrfra--versionforward--a-change-to-a-products-version-moves-it-forward) `VRFRA-B03`

- [No product with a source skips the gate](layers/gate.md#vrfra--versionforward--a-change-to-a-products-version-moves-it-forward) `VRFRA-B04`

- [Artifacts that are not feature files leave with verdict Skip](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B01`

- [Feature files declaring no visual regression scenarios leave with verdict Skip](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B02`

- [Visual regression scenarios having matching baseline images pass](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B03`

- [Visual regression scenarios lacking baseline images fail naming missing codes](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B04`

- [Baseline image matching supports naming variants](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B05`

- [Reads visual regime tag from project configuration](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B06`

- [Falls back to default visual regime tag when configuration is missing](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B07`

- [Multiple missing baseline scenario codes are sorted alphabetically](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B08`

- [Only scenario codes containing visual regression suffix are matched](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B09`

- [Every visual regression scenario declared must correspond to a baseline image](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-I01`

- [Visual regime tag mapping treats map key as tag in feature](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-I02`

- [Does not evaluate baseline staleness using disk modification timestamps](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-X01`

- [Does not fail commits based on git commit dates of baseline images](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-X02`

- [The baseline is looked for by the name the project declares](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B10`

- [A baseline beside a unit in a directory with brackets is found](layers/gate.md#vrbsv--vrbaseline--ensures-visual-regression-scenarios-have-captured-reference-baseline-images) `VRBSV-B11`

- [Nothing to confront leaves every gate without a verdict](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B01`

- [Every state needs a VR scenario](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B02`

- [Every VR scenario needs a VR test](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B03`

- [Every VR scenario needs its baseline image, in any image format](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B04`

- [A VR scenario of a state the spec does not register](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B05`

- [A VR scenario of no state](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B06`

- [A VR test of a scenario the feature does not declare](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B07`

- [A VR scenario carries the regime tag and the state's code, in either form](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B08`

- [Which tests are of the unit](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B09`

- [The State letter comes from the project's rule types](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B10`

- [vr-baseline accepts other image formats](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B11`

- [One state never answers for another](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-I01`

- [A code file with no spec beside it leaves without a verdict](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-E01`

- [A unit with no feature has no VR scenario](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-E02`

- [A baseline that cannot be found counts as none](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-E03`

- [A test that cannot be read is read by its path](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-E04`

- [A state with no visual value is exempted with @no-vr and a reason](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B12`

- [Every message is captured like a state](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B13`

- [The states registered are those of the States section](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B14`

- [A @no-vr exempts the code of its own row, never a code its reason mentions](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B15`

- [A VR scenario of a unit in a directory with brackets finds its baseline](layers/gate.md#vscvr--vrstatescovered--each-state-of-a-visual-unit-tied-to-its-visual-regression-both-ways) `VSCVR-B16`

## infra

- [A board names its protocol and maps its terms](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B01`

- [An agent's execution is an A2A task state](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B02`

- [A GitHub card is a ticket with its relations](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B03`

- [A task of the local queue is a ticket of work](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B04`

- [A local issue is a ticket whose folder is its state](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B05`

- [Two reads of the same state are the same document](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B06`

- [An action's answer names the protocol, the action and its ticket](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B07`

- [A queue task says what it is, where it came from and what answers it](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B32`

- [A reader asks the board for the tickets open, those resolved lately, at most a number, and is told how many were left out](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B33`

- [A progress task is a ticket that carries the task](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B34`

- [The limit cuts the resolved first and never empties a kind](layers/infra.md#brdps--boardprotocol--the-projects-work-in-one-shape-whatever-backend-holds-it) `BRDPS-B35`

- [The board names the resources it carries](layers/infra.md#rsrcp--resources--the-contracts-the-perspectives-share) `RSRCP-B01`

- [Every contract has its schema](layers/infra.md#rsrcp--resources--the-contracts-the-perspectives-share) `RSRCP-B03`

- [A plan with no date is written as before](layers/infra.md#rsrcp--resources--the-contracts-the-perspectives-share) `RSRCP-B02`

- [Events appended to the file](layers/infra.md#crden--cardevents--what-happens-to-the-boards-cards-where-the-project-says) `CRDEN-B01`

- [Events handed to a hook](layers/infra.md#crden--cardevents--what-happens-to-the-boards-cards-where-the-project-says) `CRDEN-B02`

- [A hook that fails loses nothing](layers/infra.md#crden--cardevents--what-happens-to-the-boards-cards-where-the-project-says) `CRDEN-B03`

- [The events file is read oldest first](layers/infra.md#crden--cardevents--what-happens-to-the-boards-cards-where-the-project-says) `CRDEN-B04`

- [The state is read back as written, cards by id](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-B01`

- [A card is found, or created in a column](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-B02`

- [Moving a card records its stays](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-B03`

- [The cards in a column are counted](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-B04`

- [A change is written whole under the lock](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-B05`

- [Two sides merge card by card](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-B06`

- [A newer or broken state is refused](layers/infra.md#crdss--cardstate--the-boards-current-state-anchorsboardyaml) `CRDSS-E01`

- [The key joins the stage and the normalised unit](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B01`

- [A pending record lives in the changes folder under its key](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B02`

- [The header carries the stage, the unit, the date and the agent only when named](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B03`

- [The record states the intent and the touched files](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B04`

- [Empty decision and proof sections are still written](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B05`

- [Saving the same stage and unit again replaces the record](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B06`

- [The pending list is the sorted markdown files of the changes folder](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B07`

- [Marking a record reviewed moves it to the history under the same name](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B08`

- [A second review of the same key keeps the first in the history](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B09`

- [A line break or a comment close in a field cannot break the header](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-B10`

- [A reviewed record leaves the pending list and stays in the history](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-I01`

- [Two different units never share a key](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-I02`

- [A subfolder of changes is never listed as pending](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-X01`

- [A changes folder that cannot be read is an error](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-E01`

- [A changes folder that cannot be created fails the save](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-E02`

- [Marking a missing record reviewed fails](layers/infra.md#chrcc--changerecord--the-delivery-record-an-agent-leaves-when-it-finishes-a-stage) `CHRCC-E03`

- [A breaking change is never silent](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B01`

- [A feat is a feature](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B02`

- [A fix with a Bug footer is a bug fixed, without it a fix](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B03`

- [The internal types and free-form subjects are left out](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B04`

- [The trailing blocks of footers hold the footers](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B05`

- [Each release holds the commits after the previous tag](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B06`

- [What came after the last tag is unreleased](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B07`

- [The built-in template translates its headings](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B08`

- [A written release is marked by its version](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B09`

- [New releases go on top and the file keeps what it holds](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B10`

- [The unreleased block is replaced](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B11`

- [An empty file gets a title](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B12`

- [A template that does not parse is an error](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-E01`

- [A git failure names the command](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-E02`

- [The markers of a CRLF changelog are found](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B13`

- [What is not released yet is headed by the version it would be released as, when one is computed](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B14`

- [A written file's blocks are read by their markers, in order, each with the text up to the next](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B15`

- [Replace writes a block in place of its version's and of the unreleased one, keeping the rest](layers/infra.md#chngl--changelog--the-releases-of-a-project-read-from-its-commits) `CHNGL-B16`

- [An intent reads its product, bump and type from the front matter, and its text after it](layers/infra.md#ntnts--intents--the-change-intents-read-from-their-files-and-rendered-as-a-release) `NTNTS-B01`

- [An intent with no front matter, one not closed, or a key it does not know is an error naming the file](layers/infra.md#ntnts--intents--the-change-intents-read-from-their-files-and-rendered-as-a-release) `NTNTS-E01`

- [A directory's intents are read sorted by name, each one that does not parse is an error of its own, and no directory holds none](layers/infra.md#ntnts--intents--the-change-intents-read-from-their-files-and-rendered-as-a-release) `NTNTS-B02`

- [Intents are grouped by type in the order declared, another type after them, and rendered with a heading per type](layers/infra.md#ntnts--intents--the-change-intents-read-from-their-files-and-rendered-as-a-release) `NTNTS-B03`

- [Each scope is mirrored to its own file](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B01`

- [The header comes first and the output is copied after it](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B02`

- [A long output is copied whole without hanging](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B03`

- [A mirror that cannot be opened does not stop the check](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B04`

- [The header records the command, the moment and the HEAD](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B05`

- [The tree line reports the real count](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B06`

- [The last result of a scope is kept as JSON, whole](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B07`

- [The changed-files mirror leaves the full snapshot intact](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-I01`

- [A tree that could not be counted is never called clean](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-X01`

- [The file keeps a tail the screen never shows](layers/infra.md#chlgc--checklog--the-checks-output-mirrored-to-a-file-so-it-can-be-reread-without-re-running) `CHLGC-B08`

- [The target comes from anchors.yaml, else from the runner](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B01`

- [A gate's status and its counts](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B02`

- [Statuses are posted with the forge's authorization](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B03`

- [The latest status of each gate is read back](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B04`

- [Nothing to publish on, or a forge that refuses](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-E01`

- [The result is a git note of the commit, pushed past another job's notes and fetched over the local ones](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B05`

- [The notes go to the ledger the project declares, authenticated by its token over https, else to origin](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B06`

- [Notes older than the ledger keeps, or of commits gone, are dropped and the notes' history rewritten](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B07`

- [A read of the forge or of the remote that gets no answer gives up after the network timeout](layers/infra.md#cmstc--commitstatus--each-gates-outcome-as-a-commit-status-on-github-gitea-and-forgejo) `CMSTC-B08`

- [Generic suffixes are dropped unless they are the whole name](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B01`

- [Words are split at separators, camel case and acronyms](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B02`

- [A long name takes the initials](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B03`

- [A two-word name takes letters from each word](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B04`

- [A single word takes consonants before vowels](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B05`

- [Short codes are padded with X and existing codes are completed the same way](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B06`

- [A module prefix starts the code](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B07`

- [A collision varies the last position and keeps the prefix](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B08`

- [The module prefix is the initial and the first consonant](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B09`

- [The generated length follows the smallest declared length](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B10`

- [Generation is deterministic and a resolved code is free](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-I01`

- [A saturated namespace returns the generated code](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-X01`

- [An accented name gives a code of letters](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B11`

- [A code is generated at a given length without changing the generated one](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B12`

- [A code is derivable from names when the generator gives it, or a collision's variation of it](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B13`

- [A name's ordinal prefix is dropped before compressing](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B14`

- [A numbered word enters the code whole](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B15`

- [A code holds only letters and digits](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B16`

- [A unit's stems and a type's letters](layers/infra.md#cdgnc--codegenerator--the-short-stable-identity-code-suggested-for-a-units-name) `CDGNC-B17`

- [Whether a name is generic is the caller's to say](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B01`

- [A generic file name takes its code from the parent folder](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B02`

- [The code comes from the unit's name the caller gives](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B03`

- [A normal file name gets the generated code when free](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B04`

- [Same-named units get distinct, deterministic codes](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-I01`

- [A generic file name climbs the folders while the codes are taken](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B05`

- [The module prefix leads every code of the climb](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B06`

- [A name too short for the code takes the letters of its folders](layers/infra.md#cfpcd--codefrompath--the-most-meaningful-unique-code-for-a-unit-given-its-file-path) `CFPCD-B07`

- [The state files live in the project's state folder](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B01`

- [Running answers the live PID and 0 otherwise](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B02`

- [A PID file of an exited process is removed](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B03`

- [Stopping with no watcher is refused](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B04`

- [Stopping a running watcher terminates it and removes the PID file](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B05`

- [Pause is the existence of the flag file](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B06`

- [Cleanup removes the PID file and the pause flag](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B07`

- [The meta records the start moment and the root](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-B08`

- [The PID file of an exited process does not outlive the check](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-I01`

- [A state folder that cannot be created fails the PID write](layers/infra.md#dmstd--daemonstate--the-background-watchers-state-files-pid-pause-flag-log-and-meta) `DMSTD-E02`

- [A live process is alive and an exited one is not](layers/infra.md#dmrnd--daemonruntime--how-each-platform-probes-and-terminates-the-background-watcher) `DMRND-B01`

- [Termination on Unix-like systems is a catchable SIGTERM](layers/infra.md#dmrnd--daemonruntime--how-each-platform-probes-and-terminates-the-background-watcher) `DMRND-B02`

- [A live process of another user is alive](layers/infra.md#dmrnd--daemonruntime--how-each-platform-probes-and-terminates-the-background-watcher) `DMRND-B03`

- [Stopping leaves no PID file even when the process cleans nothing](layers/infra.md#dmrnd--daemonruntime--how-each-platform-probes-and-terminates-the-background-watcher) `DMRND-I01`

- [The volume's free space is read live](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B01`

- [Each declared output is measured once where it lies, with its idle share](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B02`

- [The worktrees are listed with what in each exists nowhere else](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B03`

- [The measure is saved and read back](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B04`

- [A limit past is said, with commands only for what can go](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B05`

- [The measure is said as lines](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B06`

- [A volume that is not there, and a path that cannot be read](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-E01`

- [A worktree whose repository does not answer is pending](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-E02`

- [A saved measure that does not parse](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-E03`

- [Measuring removes nothing](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-X01`

- [No stack's output is known by itself](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-X02`

- [The clearing plans the least important and largest idle places first](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B07`

- [Each place is confronted again before it goes, and recorded](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B08`

- [The saved measure forgets what was cleared](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B09`

- [The project's folders are its root and its worktrees](layers/infra.md#dskix--disk--what-a-project-holds-on-disk-measured-and-saved) `DSKIX-B10`

- [A path that leaves the root is refused](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B01`

- [A read gives the lines numbered and the hashes](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B02`

- [A file that does not exist is refused](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-E01`

- [A write creates, or overwrites with the whole file's hash](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B03`

- [An edit is checked against the hash: whole file, or the lines read](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B04`

- [An edit of several files writes all or none](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B05`

- [Forbidden files and writes over the cap are refused](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B06`

- [Two calls with the same hash never both pass](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B07`

- [An applied edit answers its diff and the lines it touched](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B08`

- [Each call leaves a line per file, refused ones too](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-B09`

- [A lock that cannot be taken refuses the call](layers/infra.md#flpss--fileops--read-and-write-a-projects-files-with-a-hash-in-between) `FLPSS-E02`

- [The move is named by its id or its column](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B01`

- [A card waiting for a person does not move](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B02`

- [Who may move, and a review by whoever implemented](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B03`

- [WIP and branches](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B04`

- [A comment and a branch requirement](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B05`

- [A gate clean up to a level, from the last check of this commit](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B06`

- [The pull request checks read the branch's pull request](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B07`

- [The CI's result of the commit comes first](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-B08`

- [A requirement nobody could measure does not hold](layers/infra.md#flmve--flowmove--whether-a-card-may-make-a-move-of-its-flow) `FLMVE-E01`

- [Without git on the PATH the answer is no binary](layers/infra.md#gtavg--gitavailability--why-a-git-operation-cannot-happen-named-with-its-fix) `GTAVG-B01`

- [A repository above the root is seen](layers/infra.md#gtavg--gitavailability--why-a-git-operation-cannot-happen-named-with-its-fix) `GTAVG-B02`

- [A folder outside any repository is told apart from one inside](layers/infra.md#gtavg--gitavailability--why-a-git-operation-cannot-happen-named-with-its-fix) `GTAVG-B03`

- [The missing binary is explained with the install fix](layers/infra.md#gtavg--gitavailability--why-a-git-operation-cannot-happen-named-with-its-fix) `GTAVG-B04`

- [The missing repository is explained with the init fix](layers/infra.md#gtavg--gitavailability--why-a-git-operation-cannot-happen-named-with-its-fix) `GTAVG-B05`

- [An available git is not explained](layers/infra.md#gtavg--gitavailability--why-a-git-operation-cannot-happen-named-with-its-fix) `GTAVG-B06`

- [Today is the system date](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B01`

- [The last commit date is the day of the most recent commit of the file](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B02`

- [The bulk reader gives each file its most recent commit day](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B03`

- [A new file in a repository has pending changes, and the question was asked](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B04`

- [The shortcut says yes after an edit and no after a commit](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B05`

- [HEAD is the short hash and subject, and unknown without a commit](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B06`

- [The dirty count counts the modified files of a real repository](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B07`

- [A tree that could not be counted is not reported clean](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-X01`

- [Outside a repository the pending-change question is not known](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-X02`

- [A file's content at the last commit](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B08`

- [The commit's own changes, from the index](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B09`

- [A merge-back that keeps the branch's tree brings in no date](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B20`

- [The files with uncommitted changes are read in one status, relative to the root](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B21`

- [The bulk date reader under a folder gives paths relative to it](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B22`

- [The worktrees of a repository are listed](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B23`

- [The worktrees share one git folder](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B13`

- [The hooks folder is found](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B14`

- [A run's moment names the commit it measured, and a file as that commit has it](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B15`

- [The project's files are tracked and new, never ignored](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B16`

- [The moves since HEAD are read](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B17`

- [A merge dates the files it changed, not the ones it brought unchanged](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B18`

- [A run's staged changes are listed by one git call and answered from the list, in a folder inside the repository too](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B10`

- [The commit dates are read once per HEAD and kept in the common git folder; a new commit reads them again](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B11`

- [A run's changes outside the index are listed by one git call: a file staged and changed again is in it, one fully staged is not](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B12`

- [The paths a file had before are read from the history and the moves since HEAD](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B19`

- [Many files are read as a commit has them through one process](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B24`

- [A file a merge kept from one parent follows that parent alone](layers/infra.md#gtmtg--gitmeta--what-git-knows-about-the-files-last-commit-dates-pending-changes-head-dirty-count) `GTMTG-B25`

- [Only an administrator whose protection spares administrators can bypass it](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B01`

- [Each refusal of the bypass names its reason](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B02`

- [Zero required approvals or no configuration reports nothing](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B03`

- [Without the platform CLI the reachability check stays silent](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B04`

- [A required approval the account cannot bypass gives one warning on the repository](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B05`

- [The warning names both ways out](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B06`

- [Turning the requirement off sends a protection with zero approvals](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-B07`

- [The warning appears exactly when the bypass is refused](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-I01`

- [The reachability check never changes the branch protection](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-X01`

- [A refused protection update names the branch and carries the platform output](layers/infra.md#aprcp--approvalreachable--the-doctor-says-when-the-required-approval-can-never-be-given-and-how-to-get-out) `APRCP-E01`

- [A project with plans and no concerns is told how to declare them](layers/infra.md#cnhlc--concernshealth--the-doctor-tells-a-project-with-plans-that-no-concern-is-declared) `CNHLC-B01`

- [A project with no board flow is told how to declare it](layers/infra.md#cnhlc--concernshealth--the-doctor-tells-a-project-with-plans-that-no-concern-is-declared) `CNHLC-B02`

- [What of the setup nobody decided is told, and bars nothing](layers/infra.md#cnhlc--concernshealth--the-doctor-tells-a-project-with-plans-that-no-concern-is-declared) `CNHLC-B03`

- [With no configuration, the setup check tells nothing](layers/infra.md#cnhlc--concernshealth--the-doctor-tells-a-project-with-plans-that-no-concern-is-declared) `CNHLC-E01`

- [unique_stem with divergences that inform is said](layers/infra.md#cnhlc--concernshealth--the-doctor-tells-a-project-with-plans-that-no-concern-is-declared) `CNHLC-B04`

- [A project that declares nothing is told how to](layers/infra.md#dshld--diskhealth--the-doctor-says-what-the-project-holds-on-disk-past-its-limits) `DSHLD-B01`

- [A declared project with no measure is told how to measure](layers/infra.md#dshld--diskhealth--the-doctor-says-what-the-project-holds-on-disk-past-its-limits) `DSHLD-B02`

- [A limit past is a warning with its commands and the measure's age](layers/infra.md#dshld--diskhealth--the-doctor-says-what-the-project-holds-on-disk-past-its-limits) `DSHLD-B03`

- [A volume that cannot be read, and a measure that does not parse](layers/infra.md#dshld--diskhealth--the-doctor-says-what-the-project-holds-on-disk-past-its-limits) `DSHLD-E01`

- [Local mode checks nothing](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B01`

- [Each missing pipeline gives a warning that names what stops happening](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B02`

- [A pipeline without serialization is its own finding, not a missing one](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B03`

- [A pipeline behind its template is reported only while it carries the marker](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B04`

- [An unreadable branch protection is an unprotected branch](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B05`

- [A protection without required reviews is partially protected](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B06`

- [Without the platform CLI the branch protection is not asked](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B07`

- [The protection is read on the declared integration branch](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-B08`

- [After the fix seeds the pipelines no pipeline finding remains](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-I01`

- [The board is never charged](layers/infra.md#ghegt--githubenvironment--the-doctor-warns-before-the-work-starts-about-the-pieces-the-github-flow-silently-needs) `GHEGT-X01`

- [Tests and code without evidence freshness get the suggestion](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B01`

- [Code without the secret gate gets the suggestion](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B02`

- [A secret gate that does not block is suboptimal](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B03`

- [Code without dependency audit or duplication gates gets both suggestions](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B04`

- [Tests without JUnit output are a suboptimal configuration](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B05`

- [A nil map or configuration gives nothing](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B06`

- [The quick hints are the first two opportunities](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B07`

- [Every opportunity is informational](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-I01`

- [What the project already adopted is not suggested](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-X01`

- [Every applicable undeclared catalog gate is suggested](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B08`

- [No tip offers a language's pattern](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B09`

- [Files whose comments are not declared are offered the families' examples](layers/infra.md#gvopg--governanceopportunities--the-doctor-suggests-the-canonical-gates-and-settings-a-project-has-not-adopted-yet) `GVOPG-B13`

- [The report is sorted by check then subject, and counts the map](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B01`

- [Warnings keeps only the warnings](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B02`

- [A node whose file is gone is a ghost](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B03`

- [An edge to an unknown node is dead](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B04`

- [A spec that points at nothing has no realization](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B05`

- [A spec without a code has no identity](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B06`

- [A code owned by units of different domains is a duplicate identity](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B07`

- [Units of the same domain may share a code](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B08`

- [Only specs, features, tests and code own a code](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B09`

- [The files of one unit count as one owner](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B10`

- [A file that declares a shared code is not an owner](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B11`

- [A declared layer with no node of its kind is empty](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B12`

- [A guide that governs nothing is reported](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B13`

- [A spec, feature or test kind that no gate confronts is reported](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B14`

- [An unknown perspective in skip_on names the gate and the value](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B15`

- [A gate whose tool is not on the PATH is reported with its install hint](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B16`

- [A missing git binary is told to install, not to initialize](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B17`

- [A project under no repository is told to initialize one](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B18`

- [A .git in the root or an ancestor, as a folder or a file, is a repository](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B19`

- [In GitHub mode a missing repository names the work queue](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B20`

- [A needs to a plan that does not exist is broken](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B21`

- [A cycle of needs gives one finding naming only the cycle, the same on every run](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B22`

- [A chain in order, or no plan at all, gives nothing](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B23`

- [Tests without results and code without coverage are warnings](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B24`

- [Missing or partial mutation is informational](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B25`

- [A healthy project has no warnings](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-I01`

- [Code without a spec is not reported](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-X01`

- [An ingested report that reached no test is told apart from no report](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B26`

- [A gate declared over a field the project neither declares nor waives is named](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B27`

- [A pre-commit with no commit-msg beside it is reported](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B28`

- [A core.hooksPath pointing away from the hooks Anchors installed is reported, naming where it points](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B29`

- [A family a dialect declares is noted as having no effect](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B30`

- [A demand whose plan does not hold is reported](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B31`

- [A map git tracks with its signals file untracked is a warning with the command](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B34`

- [A source that has not come back is warned on every diagnosis](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B35`

- [A configuration with no version floor is noted, with the way to declare it](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B33`

- [A slow gate charged at every commit is noted, with the ways out](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B32`

- [A signal delta git does not track is a warning, and deltas past the limit ask to be compacted](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B36`

- [A typos gate that reads the files Anchors writes is a warning with the line to run](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B37`

- [Notes in the project's own repository suggest a ledger, and a ledger with no keep a keep](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B38`

- [A comments entry with markers and no strings is warned of](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B39`

- [Items older than progress.require that lack what it asks are reported](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B49`

- [An agents' setup with MCP servers and not Anchors' is noted](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B48`

- [A dialect with tests and no case template is noted](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B47`

- [A project with Claude Code and no Anchors plugin recommended is informed](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B40`

- [A process flow no flow declares is warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B41`

- [A journal session variable the environment lacks is informed](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B42`

- [A member double pattern with no imports to resolve it is warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B43`

- [A spec whose ref takes its rules out of their unit is warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B44`

- [A header key Anchors does not read is warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B45`

- [A progress file of format v1 is warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B46`

- [A .gitignore without Anchors' working area is warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B50`

- [A formatter over Anchors' files is a warning](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B51`

- [A lockfile managed: does not declare is said](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B52`

- [The snapshots of discarded work are said, with their room](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B53`

- [Native tools denied with no files tools are warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B54`

- [A screen layer whose dialect reads imports but not their names is told of, when a navigation gate is declared](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B55`

- [The map's cache turned off is told of](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B56`

- [Several screen layers measured from the same entry routes are told of](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B57`

- [A mention of nothing is told](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B58`

- [The doctor says the judgments are counted but weigh nothing](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B59`

- [The doctor warns of a machine queue that does not read](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B60`

- [The doctor says the findings are counted but weigh nothing](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B61`

- [The doctor warns of a query.dir that is not a folder](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B62`

- [Process flows at the old place are warned](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B63`

- [A doctrine with screens and no product flow is offered the draft](layers/infra.md#dctro--doctor--the-global-health-check-that-hunts-the-systemic-loose-ends-of-a-project) `DCTRO-B64`

- [Events waiting for the hook are warned](layers/infra.md#obhlt--outboxhealth--the-doctor-warns-of-card-events-the-hook-did-not-take) `OBHLT-B01`

- [A spec with two open decisions gives one warning carrying the count](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-B01`

- [A section closed with none is not pending](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-B02`

- [The spec with the most open decisions comes first](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-B03`

- [A nil map or a map without open decisions gives nothing](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-B04`

- [The doctor's count is the check's count](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-I01`

- [The count follows the check's rule, not a reading of its own](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-X01`

- [A spec missing on disk is skipped and the others are still reported](layers/infra.md#pndcp--pendingdecisions--the-doctor-lists-the-specs-that-still-hold-open-decisions-the-heaviest-first) `PNDCP-E01`

- [A project that declares no processes is told how](layers/infra.md#prhlp--processhealth--the-doctor-says-the-projects-processes-past-their-age) `PRHLP-B01`

- [A watched process past its age is warned](layers/infra.md#prhlp--processhealth--the-doctor-says-the-projects-processes-past-their-age) `PRHLP-B02`

- [A process table that cannot be read says nothing of the processes](layers/infra.md#prhlp--processhealth--the-doctor-says-the-projects-processes-past-their-age) `PRHLP-E01`

- [A loose pattern of a kind the monitor closes is observed](layers/infra.md#prhlp--processhealth--the-doctor-says-the-projects-processes-past-their-age) `PRHLP-B03`

- [A plan date that is no date is warned](layers/infra.md#rdhlt--roadmaphealth--the-doctor-warns-of-a-plan-date-that-is-no-date) `RDHLT-B01`

- [An unreadable plan is skipped](layers/infra.md#rdhlt--roadmaphealth--the-doctor-warns-of-a-plan-date-that-is-no-date) `RDHLT-E01`

- [A screen spec without any recommended section is told about all six](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B01`

- [Exactly half or a minority missing is silent](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B02`

- [A declared gate that is blind gives a warning](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B03`

- [An undeclared gate gives an informational recommendation that asks to declare it](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B04`

- [A title in another language counts](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B05`

- [The header layer wins over the map's](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B06`

- [Screen sections are not demanded from other layers](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B07`

- [Three specs lacking a section give one finding with the numbers](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B08`

- [A nil map or configuration gives nothing](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-B09`

- [Adding the reported section removes the finding](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-I01`

- [No finding names a spec file](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-X01`

- [Specs missing on disk are left out of the counts](layers/infra.md#spscs--specsections--the-doctor-tells-when-most-specs-of-a-layer-lack-a-section-a-gate-needs-to-see) `SPSCS-E01`

- [The artifact options are spec, feature, test, guide, plan and code, in that order](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B01`

- [Each artifact inference found is pre-checked, and nothing else](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B02`

- [A chosen artifact layer is created even when nothing was detected](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B03`

- [An artifact layer that was not chosen is removed, and code layers are untouched](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B04`

- [A chosen artifact layer that already exists is kept as declared](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B05`

- [The guide and plan layers take the detected directory, otherwise the default pattern](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B06`

- [Colocation is declared from the spec as anchor, and the spec is never a derivative](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B07`

- [No colocation is declared when it is not wanted, when spec is not chosen, or when nothing derives from the spec](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B08`

- [Choosing code or leaving it out creates and removes no layer](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B09`

- [Colocation keeps the rest of derived](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B10`

- [A created test layer takes the project's test pattern](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B11`

- [The colocated test template is the project's](layers/infra.md#archr--artifactchoice--turns-the-artifacts-the-user-chose-at-init-into-artifact-layers-and-colocation) `ARCHR-B12`

- [Each detected code directory becomes a code layer named after its last segment](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B01`

- [With several detected extensions the pattern lists them as a set](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B02`

- [A proposed code layer excludes specs, features and test files](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B03`

- [Colocation is proposed only when detected, with templates only for the detected kinds](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B04`

- [The test handle is proposed only when inference found one](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B05`

- [The proposal creates no artifact layer and no governs rule](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-X01`

- [The colocated test template follows the project's test convention](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B06`

- [The proposal's dialect is how the inferred family's files comment](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B07`

- [The test layer's pattern is the project's test convention](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B08`

- [A new project's dialect carries only how its files comment](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B13`

- [Code roots in several languages are proposed one dialect per family](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B14`

- [A test layer per family](layers/infra.md#blcnb--buildconfig--builds-the-configuration-that-inference-proposes-as-the-default-for-the-init-questions) `BLCNB-B15`

- [The whole guide is a title, a seeding note and the section](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B01`

- [The section states the order of the work](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B02`

- [Where each piece lives](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B03`

- [The layers are pointed at, not copied](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B04`

- [The queue the daily commands name](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B05`

- [What blocks and what informs](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B06`

- [The project's guide folder](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B07`

- [The guide never names a layer or gate](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-I01`

- [Rendering writes nothing to disk](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-X01`

- [The guide recommends watching long commands and agents](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B08`

- [The agents' entry files send the agent to the contributing guide](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B09`

- [The guide names the task prompt and forbids skipping the hooks](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B10`

- [The guide and AGENTS.md say how to record unplanned work](layers/infra.md#cngdc--contributingguide--render-the-projects-contributingmd-from-the-configuration-init-writes) `CNGDC-B11`

- [The code layer names are listed sorted, and only code layers](layers/infra.md#indcn--initdecisions--the-pure-decisions-of-init-over-the-proposed-configuration-code-layers-tags-and-governs-rules) `INDCN-B01`

- [Pruning removes the code layers not kept and never an artifact layer](layers/infra.md#indcn--initdecisions--the-pure-decisions-of-init-over-the-proposed-configuration-code-layers-tags-and-governs-rules) `INDCN-B02`

- [The candidate tags are the union of every layer's tags, deduplicated and sorted](layers/infra.md#indcn--initdecisions--the-pure-decisions-of-init-over-the-proposed-configuration-code-layers-tags-and-governs-rules) `INDCN-B03`

- [One governs rule per guide answered with a tag, ordered by guide, skipping the unanswered and none](layers/infra.md#indcn--initdecisions--the-pure-decisions-of-init-over-the-proposed-configuration-code-layers-tags-and-governs-rules) `INDCN-B04`

- [No answer gives no governs rule](layers/infra.md#indcn--initdecisions--the-pure-decisions-of-init-over-the-proposed-configuration-code-layers-tags-and-governs-rules) `INDCN-B05`

- [After pruning, the code layer names are exactly the kept code layers](layers/infra.md#indcn--initdecisions--the-pure-decisions-of-init-over-the-proposed-configuration-code-layers-tags-and-governs-rules) `INDCN-I01`

- [The starting list names five concerns, each with its question](layers/infra.md#dfcnd--defaultconcerns--the-starting-list-of-concerns-init-offers) `DFCND-B01`

- [Init writes the board's flow whole](layers/infra.md#dfcnd--defaultconcerns--the-starting-list-of-concerns-init-offers) `DFCND-B02`

- [A project with no artifact chosen is seeded with no gate](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B01`

- [A project with spec, feature and test is born with the gates of each](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B02`

- [The gates that cross spec and feature are seeded only when both are chosen](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B03`

- [Choosing only guides seeds the guide checklist and the guidance gates](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B04`

- [The parent gate confronts exactly the chosen artifacts among spec, plan and code](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B05`

- [An existing project is born with its gates informative, except the two blocking by nature](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B06`

- [A new project is born with its gates blocking](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B07`

- [A gate that depends on an ingested signal stays informative even in a new project](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B08`

- [Every judgment gate that asks about code or a test carries the @TBD instruction](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B09`

- [The canonical declaration of a gate is found by name in the catalog of every artifact](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B10`

- [Loading a configuration completes a canonical gate declared by name alone](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B11`

- [The list of seeded gates does not change with the age of the project](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-I01`

- [Every gate of the full catalog has a unique name that is also its id](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-I02`

- [Every canonical name the migration renames a legacy gate to is a default gate](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-I03`

- [No default gate carries a legacy name](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-X01`

- [The gate is of the blocking class](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B12`

- [Choosing every artifact init offers seeds every gate of the catalog](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B13`

- [The gates that run on specs, features and tests are seeded without plans](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B14`

- [The gate names registered for the vocabulary check are the full catalog](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B15`

- [Choosing specs seeds header-valid on every governed kind](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B16`

- [no-duplication is the native duplication check on code files](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B17`

- [Choosing plans adds only gates that run on plans](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-I04`

- [No default gate writes Portuguese into the project](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-X02`

- [The mock dialect judgment presupposes the pattern it asks about](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B18`

- [rule-fulfilled is judged and marked to review](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B19`

- [The catalog carries the checkers that measure the unit's kinds](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B20`

- [Init seeds what relates to the project and has its premise](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B21`

- [rule-test-coherent asks whether the tests assert what the rule says](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B22`

- [The seeded spellcheck leaves out the map, its signals and their deltas](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B23`

- [The user's choice sets how much the seeded gates bar](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B24`

- [The spellcheck fits the project's language](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B25`

- [Every project looks at its mentions again](layers/infra.md#dfgtd--defaultgates--the-gates-a-project-is-born-with-by-artifact-and-by-project-age-and-the-canonical-gate-catalog) `DFGTD-B26`

- [The local board page is the published page](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B01`

- [The collect expression comes out of the pipeline](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B02`

- [Both collect shapes are accepted and cut before the redirection](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B03`

- [The active agents are counted from the snapshot](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B04`

- [A live board counts the active agents from now](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B05`

- [The agent chips filter the cards by agent](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B06`

- [A released card is collected with no owner](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B07`

- [With no card waiting for a person the blocked strip is hidden and empty](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B08`

- [The strip orders the waiting cards by how many cards each blocks](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B09`

- [An escalated card in a work state appears in the strip with the state it stopped in](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B10`

- [The strip tells a card waiting for a person from one waiting for decided work](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B11`

- [A hostile title is escaped in the strip](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B12`

- [An escalated card is marked in its column](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B13`

- [The roadmap opens a card's details](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B14`

- [A blocked card says which card blocks it](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B15`

- [Decisions and framing requests are listed apart](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B16`

- [Bugs are listed apart from decisions](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-B17`

- [The extracted expression never carries the redirection](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-I01`

- [The page's data attributes are written and read in pairs](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-I02`

- [A collect step of another shape yields no expression](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-X01`

- [A binary without the board files fails loudly](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-E01`

- [A pipeline that changed shape fails naming the change](layers/infra.md#brexb--boardexposure--hand-the-local-board-the-same-page-and-the-same-collect-contract-the-pipeline-publishes) `BREXB-E02`

- [With git not installed the state is not installed](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B01`

- [With git installed and no repository anywhere the state is not initialised](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B02`

- [A repository with a branch reference is ready](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B03`

- [A repository with packed references is ready](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B04`

- [A repository with no reference at all has no commit yet](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B05`

- [A subfolder of an existing repository is ready](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B06`

- [A repository marker that is a file is ready](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B07`

- [Only the not-initialised and no-commit states have an action to offer](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B08`

- [Each unready state has its own warning and ready has none](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B09`

- [The seeded ignore list covers what Anchors generates](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B10`

- [Not installed and not initialised stay two states with different offers](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-I01`

- [The seeded ignore list does not guess the stack](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-X01`

- [Whether git is installed comes from the caller](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-X02`

- [The .gitignore holds Anchors' working area, whatever else it says](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B11`

- [A formatter whose exclusions do not name Anchors' files is named](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B12`

- [Init declares the lockfiles the project holds as managed](layers/infra.md#gtstg--gitstate--classify-the-projects-versioning-before-init-scans-it-and-say-what-to-do-about-it) `GTSTG-B13`

- [The comment dialect follows the language family](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B01`

- [The grouping example names the first module, or auth](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B02`

- [The module list appears only when there are modules](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B03`

- [The essentials are always present](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B04`

- [The compliance-points section is always present with five points](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B05`

- [The title falls back to project](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B06`

- [The seeded guide passes the checklist heading in every language](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-I01`

- [Rendering writes nothing to disk](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-X01`

- [A seeded guide carries its header under a free code](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B07`

- [A seeded guide governs the layers it rules](layers/infra.md#hdgdh--headerguide--render-the-projects-header-guide-in-the-languages-comment-dialect-passing-the-gate-that-init-itself-declares) `HDGDH-B08`

- [Dependency, build and tool directories are not walked](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B01`

- [The presence of specs, features and tests is detected](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B02`

- [A markdown file in a plans directory is a plan, even inside a guides directory](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B03`

- [The first guides directory is detected with every guide file in it](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B04`

- [Every folder holding code is a candidate code directory, with no minimum, ordered by volume](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B05`

- [The code extensions are the five most frequent, most frequent first](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B06`

- [Colocation is detected when at least three stems pair code with a spec, test or feature](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B07`

- [The test handle is the known attribute used most, and only from five uses](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B08`

- [Inference carries a proposed configuration with code layers and no artifact layer](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B09`

- [Only the first three hundred code files are read in search of the test handle](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-X01`

- [A root that cannot be walked fails the inference with no proposal](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-E01`

- [A test named in any known dialect pairs with the code of the same stem](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B10`

- [The same tree always gives the same code extensions and code directories, ties included](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-I02`

- [The language family comes from the root manifest, or from the most frequent extension](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B11`

- [The test conventions are the forms the project's tests follow, most followed first](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B12`

- [The proposal skips what the scan skips](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B13`

- [OCaml and C are code](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B14`

- [Each root's family is read](layers/infra.md#inprn--inferproposal--walks-the-project-and-proposes-its-structure-deterministically-for-init-to-confirm) `INPRN-B15`

- [The @TBD instruction forbids pass, orders a waiver naming the absence, and names the piece asked about](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B04`

- [A file is a test when its name carries a convention's prefix and suffix](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B06`

- [A convention gives its glob and its template](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B07`

- [A test file's unit name drops the convention's prefix and suffix](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B08`

- [With no convention read, the family default is used](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B09`

- [A family's coverage hint names the reports ingest reads](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B10`

- [A family's gate script runs in its own language](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B11`

- [The @TBD instruction demands checking that the @TBD is still true](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-I02`

- [No convention of the catalog is shadowed by a shorter one](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-I03`

- [Every family default is a convention of the catalog](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-I04`

- [The catalog names no folder](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-X02`

- [OCaml is a family](layers/infra.md#inctn--initcatalogs--the-language-dialect-catalog-and-the-tbd-instruction-that-init-seeds-into-judgment-gates) `INCTN-B12`

- [A known agent variable makes the operator an AI even with a terminal](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B01`

- [The generic AI_AGENT variable makes the operator an AI even with a terminal](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B02`

- [No terminal and no agent variable is an AI](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B03`

- [A terminal and no agent variable is a person](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B04`

- [The tool is named after the known variable that is set](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B05`

- [Several known variables resolve by the first variable name in order](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B06`

- [The discovery phase is due only when nothing is found and nothing is described](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B07`

- [The project description is recognised under its three spellings](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B08`

- [Only the tools with a stable command line get a command](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B09`

- [The discovery prompt points at the guide and back at init](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-B10`

- [The whole prompt is one argument of the command](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-I01`

- [No command is offered for a tool without a stable command line](layers/infra.md#opdtp--operatordetection--tell-whether-a-person-or-an-ai-is-running-init-and-whether-the-discovery-phase-is-still-to-be-done) `OPDTP-X01`

- [Seeding copies every carried pack byte for byte](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-B01`

- [An adapted pack is preserved, not overwritten](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-B02`

- [The created and preserved lists come back sorted](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-B03`

- [The available packs are grouped by domain](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-B04`

- [Seeding twice is the same as seeding once](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-I01`

- [Seeding does not filter by the adopted jurisdiction](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-X01`

- [A folder that cannot be written fails the seeding](layers/infra.md#pcsdp--packseeding--copy-the-compliance-packs-carried-in-the-binary-into-the-project-never-over-an-adapted-one) `PCSDP-E01`

- [The questions come in the order of the terminal UI](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B01`

- [Every question carries what the agent needs to decide](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B02`

- [The defaults come from the inference](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B03`

- [The work-queue mode has its choices and no default](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B04`

- [Every question gets a verdict and unanswered ones take the default](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B05`

- [An answer outside the options is refused with the accepted values](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B06`

- [The github mode requires repository and labels](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B07`

- [A repository outside the github mode is refused](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B08`

- [One refused answer refuses the whole set](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B09`

- [An answer given empty is not the default](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B10`

- [No answer goes missing from the verdict](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-I01`

- [An invalid answer is not corrected](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-X01`

- [The artifacts question offers the artifact options, code included](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B11`

- [The question texts, their reasons and the refusal details are in the project's language](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B12`

- [What to watch is asked after the gates](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B13`

- [The concerns are asked after what to watch](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B14`

- [The decisions only the user makes have no default](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B15`

- [The project's language is asked, this machine's locale by default](layers/infra.md#inqsn--initquestions--describe-the-human-decisions-of-init-so-an-agent-can-answer-them-without-the-terminal-ui-and-judge-every-answer) `INQSN-B16`

- [Every suggestion watches the worktrees and the machine](layers/infra.md#wtsgw--watchsuggestion--what-init-offers-the-project-to-watch-from-its-stack) `WTSGW-B01`

- [A JavaScript project is suggested its dependencies and its test workers](layers/infra.md#wtsgw--watchsuggestion--what-init-offers-the-project-to-watch-from-its-stack) `WTSGW-B02`

- [A Rust and a Python project are suggested their builds](layers/infra.md#wtsgw--watchsuggestion--what-init-offers-the-project-to-watch-from-its-stack) `WTSGW-B03`

- [A package.json that does not read suggests no workers](layers/infra.md#wtsgw--watchsuggestion--what-init-offers-the-project-to-watch-from-its-stack) `WTSGW-E01`

- [Every declared pipeline has a carried template, a role and its serialization need](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B01`

- [A pipeline is missing only when its file is absent](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B02`

- [A serial pipeline without serialization is flagged](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B03`

- [Seeding writes the missing pipelines and returns them sorted](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B04`

- [Seeding leaves a pipeline without the marker untouched](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B05`

- [The board page is seeded outside the pipelines folder, with the marker](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B06`

- [The board page seeding reports created, updated or unchanged](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B07`

- [An intact pipeline that differs from its template is outdated](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B08`

- [The integration branch, main when none is declared, replaces every marked branch line](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B09`

- [Anchors writes the board columns only up to READY TO TEST](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B10`

- [A per-card label is its prefix followed by the card](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B11`

- [The stale pipeline releases an idle owned card once](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B12`

- [A rejected card is released after the shorter rework window](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B13`

- [The review status follows the assigned reviewer's verdict line](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B14`

- [The review job is wired to verdict comments and feeds the mover](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B15`

- [A merge without the review outcome is said on the card](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B16`

- [A green PR publishes the review as pending](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B17`

- [The claim teaches the reviewer the verdict line](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B18`

- [A verdict releases the reviewer once](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B19`

- [The closing line wins over a reference](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B20`

- [A rejection sends the card back to its author](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B21`

- [What seeding writes is never outdated for the same configuration](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-I01`

- [The parsed verdict line is the one the review guide teaches](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-I02`

- [A file without the marker is never taken over](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-X01`

- [A pipelines folder that cannot be created fails the seeding](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-E01`

- [A pipeline that cannot be written fails the seeding](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-E02`

- [A template the binary does not carry fails the seeding](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-E03`

- [An approval with findings still open under the card is told](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B22`

- [The claim pipeline takes the agent's preference](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B23`

- [The board pipeline publishes the protocol beside the page](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B24`

- [The claim pipeline takes a strict ask](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B25`

- [The pipeline that confronts the gates asks for the ci phase and restores the tools' kept verdicts](layers/infra.md#flwrf--flowworkflows--declare-the-pipelines-of-the-work-flow-find-what-is-missing-or-broken-and-seed-them-without-taking-over-what-the-team-owns) `FLWRF-B26`

- [A card whose marker only starts with the key is not the issue's](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B01`

- [The title names the gate, the kind and the target](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B02`

- [The search covers every state in the configured repository](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B03`

- [A new card carries the marker and the labels](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B04`

- [An assumed debt's card has no flow label](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B05`

- [An open card is left alone](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B06`

- [A closed card is reopened with the new report](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B07`

- [Resolving closes only an open card](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B08`

- [The labels applied are the ones init creates](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-B09`

- [A gh failure is reported with gh's output](layers/infra.md#ghigt--githubissues--the-issue-lifecycle-on-the-repositorys-cards-when-the-project-works-on-github) `GHIGT-E01`

- [The key is stable across dates and distinct per gate](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B01`

- [The file name is the date and the key, with no slash](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B02`

- [The body names the kind, the target, the gate and the detail](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B03`

- [A new issue is opened in todo](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B04`

- [The same issue is not opened twice](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B05`

- [An assumed debt is born in future and shows when it is due](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B06`

- [A decision explains how to close it](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B07`

- [Resolving moves a live issue to done, and only once](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B08`

- [A new finding reopens the issue and keeps the old report](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B09`

- [Issues are listed by owner, and no owner means the agent](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B10`

- [Reassigning hands the issue over with its reason](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B11`

- [A full check closes the violations it no longer reproduces](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B12`

- [Issues are files unless GitHub is configured](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-B13`

- [A resolved issue is moved, not copied, and never resurrected](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-I01`

- [Reconciling spares decisions and the user's violations](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-X01`

- [An issue that cannot be written is reported](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-E01`

- [Reassigning a missing issue is reported](layers/infra.md#islfs--issuelifecycle--a-divergence-recorded-so-it-survives-the-session-with-its-state-as-a-folder) `ISLFS-E02`

- [A run starts when its cost fits in CPU and memory beside the leases; nothing running admits any cost](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B01`

- [A run that waited past its limit stops the admission of every run that came after it, until it fits](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B02`

- [The queue admits a project that declares load:, unless $ANCHORS_LOAD turns it off or the run is in CI and load.ci is not set](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B03`

- [The capacity is the machine's CPUs and memory minus a reserve, or what $ANCHORS_LOAD_CAPACITY says](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B04`

- [Runs share the machine's leases: a run that does not fit waits, saying for what, until a lease is released](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B05`

- [A lease whose process died is reclaimed](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B06`

- [The machine says, per class of command, how it queues](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B07`

- [A class that always queues waits for its slot](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B08`

- [An auto class takes its slot once a run turns heavy](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B09`

- [A run can leave a full class at once, or run holding its slot](layers/infra.md#ldqus--loadqueue--the-machines-runs-admitted-by-what-they-cost) `LDQUS-B10`

- [The machine's free memory is read](layers/infra.md#mchna--machine--the-machine-a-limit-is-read-against) `MCHNA-B01`

- [The machine is its CPUs and memory](layers/infra.md#mchna--machine--the-machine-a-limit-is-read-against) `MCHNA-B02`

- [Memory the system does not say reads as nothing](layers/infra.md#mchna--machine--the-machine-a-limit-is-read-against) `MCHNA-E01`

- [An event goes to every route that takes it — by name or by family —, and to none other](layers/infra.md#ntfyo--notify--the-events-anchors-produces-said-where-the-project-listens) `NTFYO-B01`

- [A route whose variable is unset, or a webhook that refuses, is said and does not stop the others](layers/infra.md#ntfyo--notify--the-events-anchors-produces-said-where-the-project-listens) `NTFYO-E01`

- [A pack file gives its metadata and its obligations](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B01`

- [A reference is a path or a name under packs](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B02`

- [Placeholders are replaced by the project's values](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B03`

- [Packs come back sorted by name](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B04`

- [A pack of an undeclared jurisdiction is skipped with a warning](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B05`

- [Global packs and projects without jurisdictions load everything](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B06`

- [A pack without a name is refused](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-E01`

- [A pack without obligations is refused](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-E02`

- [An invalid or missing pack file is refused](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-E03`

- [Unresolved placeholders refuse the whole load](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-E04`

- [A reference that is a URL reads the pack from it](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-B07`

- [A pack URL that answers nothing refuses the load](layers/infra.md#obpcb--obligationpack--distributable-sets-of-obligations-from-a-norm-resolved-against-the-project) `OBPCB-E05`

- [The file is rendered and read back](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B01`

- [Progress counts the done weight over the weight not cancelled](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B02`

- [Records are numbered in order](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B03`

- [A task moves through its states](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B04`

- [Changes made at once are all kept](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B05`

- [The summary shows demands and stages, not tasks](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B06`

- [Two branches merge by id](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B07`

- [A plan becomes a demand](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B08`

- [Per-plan progress files are migrated](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B09`

- [A task in progress says when it was started](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B10`

- [A demand, a stage or a task is renamed](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B11`

- [A task is marked unplanned](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B12`

- [A task moves within its demand, and an empty stage is removed](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B13`

- [A hand edit is refused](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-E01`

- [What the format cannot read back is refused](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-E02`

- [A frozen plan's demand is out of the count](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B14`

- [A demand with nothing in motion is settled](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B15`

- [A demand points at another plan, by hand or by the plan's move](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B16`

- [A demand with no task is removed, and stays removed across a merge](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B17`

- [A plan is developed by one demand](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B18`

- [A demand whose plan is gone, or developed by another, is loose](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B19`

- [A plan whose work is over, or frozen, is closed](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B20`

- [A file of format v1 is converted to the codes](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B21`

- [A group gathers work at any level and counts each task once](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B22`

- [The grouped view gives local beside global](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B23`

- [Groups are written, read back and merged](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B24`

- [A group in a loop or a member that names nothing is refused](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-E03`

- [The tree is the whole progress as anchors.progress/v1](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B25`

- [A done task records the effort it took beside its estimate](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B26`

- [A group is tied to the release its work ships in](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B27`

- [The items that lack what the project requires of new ones are listed](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B28`

- [A task in progress is kept on this machine, the file changing only when it is done](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B29`

- [A plan's stages follow its phases, the template's left out](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B30`

- [The sum ignores blank lines and the spaces that end a line](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B31`

- [A flag labels work, and a task carries its stage's and demand's](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B32`

- [Flags are written, read back and merged](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B33`

- [The tree lists the flags and what each item carries](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B34`

- [A flag that reads as a code or names nothing is refused](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-E04`

- [A v1 file keeps its phases' stages across writes, and the empty copies are dropped](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B35`

- [A plan counts its judgments in one line](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B36`

- [The tree says the progress of a demand's tasks outside its stages](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B37`

- [A group's part of a plan says the progress of its tasks outside the stages](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B38`

- [A tally is merged by its kind](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B39`

- [Two tasks under one id of the base are both kept](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B40`

- [A task started in another worktree is seen in progress](layers/infra.md#dmldd--demandledger--the-projects-progress-file-demands-stages-and-weighted-tasks-written-only-by-anchors) `DMLDD-B41`

- [A review is written as an entry](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B01`

- [The file is read back into its entries](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B02`

- [Writing a review drops the entries older than the retention](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B03`

- [A commit is covered by the newest entry that names it](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B04`

- [A commit that changes only the evidence owes no review](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B05`

- [The commits of a range are read with their patch id and files](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B06`

- [A range git cannot list fails naming it](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-E01`

- [A commit git gives no files or patch id is covered by hash and owes a review](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-E02`

- [A folder of reviews exempts every file inside it, and its entries are read newest first](layers/infra.md#pshrv--pushreview--the-reviews-a-push-carries-as-the-repository-keeps-them) `PSHRV-B07`

- [The tables are built from the map, the check, the issues, the progress and the gates](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B01`

- [A statement that writes is refused](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B02`

- [Named parameters take their values](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B03`

- [grep reads the files' lines with their named groups](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B04`

- [The rules are built only when named](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B05`

- [The schema names every table and column](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B06`

- [A pattern that does not compile fails the statement](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-E01`

- [An answer is kept while its inputs stand](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B07`

- [A saved answer is read as a table](layers/infra.md#qryua--query--sql-over-what-anchors-keeps-of-the-project) `QRYUA-B08`

- [An enqueued task is born pending](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B01`

- [The same target and step are not enqueued twice](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B02`

- [Listing gives the live tasks sorted, and nothing without a queue](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B03`

- [A task whose target was deleted is removed](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B04`

- [Claiming takes a pending task and records the worker](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B05`

- [A pending residue of a dead claim is not served and is cleaned](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B06`

- [A done task moves to the history](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B07`

- [Dropping deletes without history](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B08`

- [Old and unstamped claims are returned to pending](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B09`

- [Forced reclaiming returns even recent claims](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B10`

- [Recently held claims are counted](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B11`

- [The next step follows the kind that changed](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B12`

- [The suggestions of the unit kinds are composable by the work command](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B13`

- [A task whose target is an absolute path that exists is kept](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B15`

- [The pending count counts pending and claimed tasks](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B14`

- [Concurrent workers never claim the same task](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-I01`

- [A recent claim is not reclaimed](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-X01`

- [Marking an unknown task done is refused](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-E01`

- [Dropping an unknown task is refused](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-E02`

- [A corrupted task file is listed as triage, and can be claimed and dropped](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-E03`

- [Enqueuing an ID a live task already holds for another target is refused](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-E04`

- [A claim passes over the tasks a filter names](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B16`

- [A claim tries first the task an agent asked for](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B17`

- [The holder hands a claimed task back](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B18`

- [A task whose holder process is gone is handed back by anyone](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B19`

- [Closing a task already closed says so, distinct from one that never was](layers/infra.md#tsqut--taskqueue--the-file-backed-queue-between-something-changed-and-someone-works-on-it) `TSQUT-B20`

- [The lower convention derives the lower-case prefix](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B01`

- [Only quoted, hyphenated testID tokens are rewritten](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B02`

- [An empty or unchanged prefix rewrites nothing](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B03`

- [The occurrences of a prefix are counted](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B04`

- [The testID attributes are counted whatever their prefix](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B05`

- [A path matches the file patterns with the exact code](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B06`

- [The code is renamed in the file name only](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B07`

- [A longer code in a file name is not renamed](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-X01`

- [A form with a count cuts the code](layers/infra.md#rcdlr--recodedialect--the-projects-own-surfaces-of-a-code-testid-prefixes-and-file-names) `RCDLR-B08`

- [A malformed source or target code is refused](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B01`

- [Renaming a code to itself is refused](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B02`

- [The plan holds every file with the code, sorted, with its new content](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B03`

- [The declared testID prefix is rewritten and counted apart](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B04`

- [Files named after the code are planned for renaming](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B05`

- [A divergent testID prefix is warned about and never rewritten](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B06`

- [A code that appears nowhere is refused](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B07`

- [Applying writes each file with its mode and performs the renames](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B08`

- [Moves go through git inside a repository and are plain renames outside](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B09`

- [An untracked file inside a repository is moved by a plain rename](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B10`

- [A target code another unit already owns is refused](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B11`

- [The malformed-code refusal names the lengths the project declares](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B12`

- [A git refusal is surfaced and never bypassed](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-X01`

- [Planning writes nothing](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-X02`

- [A file that cannot be written stops the apply, naming it](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-E05`

- [A batch plans many codes in one pass, cited only, renames the files their names carry, and lists the bare words](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B13`

- [A binary file is renamed with its code and its bytes are never rewritten](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B14`

- [A declared testID form is rewritten, and one that cuts to another unit's prefix is refused](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B15`

- [The tracked files the map does not govern follow the rule and scenario codes](layers/infra.md#rcplr--recodeplan--planning-and-applying-the-rename-of-a-code-across-the-whole-project) `RCPLR-B16`

- [A code is well formed only in the project's lengths and alphabet](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B01`

- [The header code is replaced in every header style](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B02`

- [Only the old code changes in a ref list](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B03`

- [Scenario codes keep their suffixes](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B04`

- [A bare mention is replaced and its neighbour kept](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B05`

- [The dry run classifies each occurrence](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B06`

- [Each listed occurrence carries its line, counted from one](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B07`

- [A text without the old code is left unchanged](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-I01`

- [Longer codes and neighbours are never touched](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-X01`

- [Outside the governed files only the rule and scenario codes are rewritten](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B08`

- [A code is rewritten only where it is cited as a code, and the bare words left are listed](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B09`

- [A code inside an identifier with an underscore is not a mention](layers/infra.md#rcrwr--recoderewrite--renaming-an-identity-code-inside-a-text-on-every-surface-where-it-appears) `RCRWR-B10`

- [A run sends HEAD, runs the command there detached with the machine's session, and brings back the reports it changed with the paths rewritten](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B01`

- [The user's machines are read from their file, none when it does not exist, and each workspace names the project](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B02`

- [A machine with another Anchors version, or a workspace with changes of its own, is refused before anything runs](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-E01`

- [A machine with no name, ssh or path, one declared twice, or an unknown field refuses the file](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-E02`

- [What the run printed between the last read and its end is still printed](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B03`

- [In git mode the run's commits are said and fetched back under a remote ref](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B04`

- [In files mode a differing workspace refuses the run until it is synced](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B05`

- [A dropped connection is said and tried again](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B06`

- [A run is placed on the machine of its role with the most CPUs free](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B07`

- [The script travels as base64, through WSL on a wsl machine](layers/infra.md#rmrnr--remote-runs--a-projects-run-on-another-machine-the-user-keeps-its-reports-brought-back) `RMRNR-B08`

- [The marks of a plan and of its phases](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B01`

- [A plan carries its planned dates, a date of no precision is warned](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B02`

- [The baseline is the first declared date, and the slip its difference](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B03`

- [The tasks of the progress go out with their dates](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B04`

- [A plan's work and actual dates come from its tasks](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B05`

- [Needs and phase dependencies are finish-to-start](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B06`

- [Releases, milestones and the calendar](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B07`

- [The forecast walks the remaining work over the working days](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B08`

- [The document names what it carries](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B09`

- [A progress file edited by hand leaves the roadmap with no task and a warning](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-E01`

- [A plan with no history has no baseline, an unreadable one is skipped](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-E02`

- [A release reads its work through its group, and tasks and phases carry their groups](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B10`

- [The progress tasks are read one way](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B11`

- [A plan's judgments weigh in the roadmap as in the progress](layers/infra.md#rdmpo--roadmap--the-roadmap-perspective-anchorsroadmapv1) `RDMPO-B12`

- [A runner under the project that no record accounts for is a run found running](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B01`

- [A quiet run is stalled once, and moving again is said](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B02`

- [A run that ended is said once, by its exit, its summary, or nothing](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B03`

- [A command of the agent takes the process that runs its program](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B04`

- [A report that landed is said with its failures](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B05`

- [The heartbeat says what runs, what ended, and the load](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B06`

- [A re-armed monitor says what happened meanwhile, once](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B07`

- [Progress is sparse](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B08`

- [The settings are the defaults, then the project's block](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B09`

- [An output's end gives its verdict, its summary and its last lines](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B10`

- [Reports are read by their globs](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B11`

- [Anchors' own commands are known by themselves, and the examples recognize the common runners](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B12`

- [A command is recognized and shown by its first line](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B13`

- [Every run that ended is said once](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-I01`

- [A monitor value that does not read is an error naming its key](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-E01`

- [A check with nothing to confront is no failure](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B14`

- [The action level keeps what calls for a reaction](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B15`

- [A subagent lives by its transcript and waits on its own commands](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B16`

- [The machine is overloaded when the load passes the CPUs and the CPUs are busy](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B17`

- [Each watcher keeps a memory of its own](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B18`

- [One read finds a pid-less run's process, and a command's stall](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B19`

- [An ancestor outside the project naming the program does not hide the run](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B20`

- [The heartbeat says the volume's free space](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B21`

- [A disk limit past is said once, and again when it is back](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B22`

- [The disk is measured again when its measure is old, once per interval](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B23`

- [Below the clearing threshold the monitor clears, and says each removal](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B24`

- [A watched process past a limit is found, only the project's](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B25`

- [A process past a limit is asked to end, then forced, and recorded](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B26`

- [A machine limit past is said once, and again when it is back](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B27`

- [The watched processes are said with their limits for this machine](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B28`

- [A shell whose script only cites the pattern is not watched](layers/infra.md#mntrs--runmonitor--reading-the-projects-runs-tick-by-tick-what-started-stalled-died-ended-and-what-runs) `MNTRS-B29`

- [A record is written whole and read back as written](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B01`

- [Finishing a run records how it ended](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B02`

- [Pruning keeps the runs going and the latest ended ones](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B03`

- [The process table is read as the system prints it](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B04`

- [A process belongs to the project by its folder or its command line](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B05`

- [The process tree gives descendants, ancestors and the tree's CPU time](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B06`

- [Listing the system's processes includes the process asking](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B07`

- [The system gives a process's folder, whether it lives, and the load](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B08`

- [A reader never sees half a record](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-I01`

- [Finishing a run that has no record fails](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-E01`

- [A session's last activity is kept](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B09`

- [The working directories are read with a short PATH too](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B10`

- [A process's memory and age are read, and it is asked to end, then forced](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B11`

- [A process's memory counts what was swapped out](layers/infra.md#rnsux--processruns--the-record-of-the-projects-long-processes-and-the-operating-systems-view-of-them) `RNSUX-B12`

- [The sh on PATH is the shell](layers/infra.md#shlle--shell--the-posix-shell-that-runs-a-projects-commands) `SHLLE-B01`

- [On Windows, the shell beside git](layers/infra.md#shlle--shell--the-posix-shell-that-runs-a-projects-commands) `SHLLE-B02`

- [A command is sh -c with its arguments](layers/infra.md#shlle--shell--the-posix-shell-that-runs-a-projects-commands) `SHLLE-B03`

- [No shell is an environment error](layers/infra.md#shlle--shell--the-posix-shell-that-runs-a-projects-commands) `SHLLE-E01`

- [A command does not carry the hook's repository](layers/infra.md#shlle--shell--the-posix-shell-that-runs-a-projects-commands) `SHLLE-B04`

- [Words are upper-cased, and one-character and digit-only words are dropped](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B01`

- [A word in every text weighs nothing and a rarer word weighs the log of its rarity](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B02`

- [A single-text corpus falls back to the unweighted count](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B03`

- [Texts differing only in case and punctuation are identical](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B04`

- [Both rulers above the threshold make the pair similar](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B05`

- [Rulers that disagree make the pair borderline](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B06`

- [A shared rare word pulls a low-scoring pair to similar](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B07`

- [Different subjects are divergent](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B08`

- [The reported score is the larger of the two rulers](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B09`

- [Texts that differ only by a number are not identical](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B10`

- [Equal texts without any word are identical](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B11`

- [The rulers fall back together, so one weightless side does not make a borderline](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B12`

- [A verdict prints its English name](layers/infra.md#txsmt--textsimilarity--how-close-two-texts-that-should-be-equal-are-weighted-by-what-each-word-discriminates) `TXSMT-B13`

- [The commands that discard uncommitted work are recognized](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-B01`

- [A snapshot keeps the files and their hashes in the git dir](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-B02`

- [Restore writes back what the command discarded, not what changed after](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-B04`

- [Snapshots are listed with the latest first](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-B05`

- [Snapshots are capped in size and age](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-B03`

- [Files that do not fit the cap are refused](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-E02`

- [Outside a git work tree there is nowhere to keep them](layers/infra.md#snpsh--snapshot--a-copy-of-the-uncommitted-work-a-command-is-about-to-discard) `SNPSH-E01`

- [A new suggestion is born in pending with its context and reason](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B01`

- [A suggestion with a patch carries it in a diff block](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B02`

- [A suggestion without a patch says the fix needs a human decision](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B03`

- [Opening the same pending suggestion twice creates it once](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B04`

- [A rejected suggestion is never reopened](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B05`

- [Deciding moves the suggestion and records the reason and the decider](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B06`

- [An automatic decision is marked as the AI's](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B07`

- [Listing a state gives its sorted IDs](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B08`

- [The patch comes out clean for git apply](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-B09`

- [A decided suggestion is no longer pending](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-I01`

- [A suggestion without an ID is refused](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-E01`

- [A decision to an unknown state is refused](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-E02`

- [A decision without a reason is refused](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-E03`

- [Deciding a suggestion that is not pending is refused](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-E04`

- [Asking the patch of a suggestion without one is refused](layers/infra.md#sgsts--suggestionstore--a-proposed-fix-as-a-patch-plus-its-reason-waiting-for-someone-to-decide) `SGSTS-E05`

- [A pattern reads each match as a test, titled by its title group](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B01`

- [A pattern names a title group for each way a title is quoted](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B02`

- [A match whose title groups captured nothing is left out](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B03`

- [The pattern's tests come in file order then position](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B04`

- [A script's contract output is the list of tests](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B05`

- [Output outside the contract is refused naming what is wrong](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B06`

- [A script's file paths are normalised to the map's form](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B07`

- [A source that declares nothing lists nothing](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B08`

- [A source with both a pattern and a script is refused](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-E01`

- [A pattern that does not compile is refused](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-E02`

- [A pattern with no title group is refused](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-E05`

- [A failing script is an error naming why](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-E03`

- [The script may say where a test ends](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B09`

- [A pattern scans the files through the reader given](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B10`

- [The script may say the name the runner reports a test under](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B11`

- [A test written over a table names the codes of its cases](layers/infra.md#tstls--testlist--the-projects-tests-read-the-way-the-project-says-they-are-written) `TSTLS-B12`

- [A rule code of each canonical letter is recognized in a test name](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B01`

- [A rule code with a lowercase slug is recognized with the slug](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B02`

- [Design-system and visual-regression codes are recognized](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B03`

- [Declared rule letters replace the vocabulary](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B04`

- [A declared code length replaces the accepted identity length](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B05`

- [An empty declaration keeps the vocabulary in place](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B06`

- [The default rule letters equal the configuration's default letters](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-I01`

- [An identity too long or glued to a longer word is not a code](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-X01`

- [A scenario code keeps its variant](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B07`

- [A rule is proven only when each of its scenarios is](layers/infra.md#rcgrl--rulecodegrammar--the-grammar-that-recognizes-a-scenario-code-in-a-tests-name-in-the-projects-vocabulary) `RCGRL-B08`

- [Added lines are recorded under the file of the new-file header](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B01`

- [A hunk header sets the starting line of the new side](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B02`

- [Path prefixes and a tab-separated timestamp are stripped](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B03`

- [A deleted file records nothing](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B04`

- [Context lines advance the numbering without being recorded](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B05`

- [Git compares the working copy with the current commit or with a reference](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B06`

- [An added line that starts with two plus signs is a line, not a header](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B07`

- [A very long line in the diff is read like any other](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-B08`

- [Removals do not shift the new-side numbering](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-I01`

- [A diff file is read without git](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-X01`

- [A directory that is not a repository fails the git diff](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-E01`

- [A missing diff file surfaces the read error](layers/infra.md#dcldf--diffchangedlines--which-lines-of-which-files-a-change-added-read-from-a-unified-diff) `DCLDF-E02`

- [A report with a suites root is read case by case](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B01`

- [A report whose root is a single suite is read](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B02`

- [Nested suites are flattened](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B03`

- [A case without a file takes its suite's file](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B04`

- [A failure or an error marks the case failed and a skip marks it skipped](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B05`

- [Only codes of passing cases are proven](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B06`

- [Every case's codes are seen whatever the outcome](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B07`

- [Every code in a case name is extracted in the declared vocabulary](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B08`

- [A file that is not a JUnit report yields no case](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B09`

- [Every proven code is a seen code](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-I01`

- [A code in the suite or class name proves nothing](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-X01`

- [An unreadable report returns the read error](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-E01`

- [Each case carries its run time](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B10`

- [The proven and seen codes carry the variant](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B11`

- [A scenario is proven only by its own passing case](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-I02`

- [A green capture of a state proves the state](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B12`

- [A failed case carries what its failure says](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B13`

- [A report's content is read, with when its run began](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B14`

- [Each case is dated by its suite, and each passed code by its earliest case](layers/infra.md#juijn--junitingest--the-runs-outcome-per-test-case-and-the-scenario-codes-each-case-proves-read-from-a-junit-report) `JUIJN-B15`

- [Each record becomes one file's coverage in report order](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B01`

- [A line with hits is covered and a line without is not](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B02`

- [Stated totals win over the line entries](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B03`

- [The uncovered lines of a change are instrumented and not covered](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B04`

- [The instrumented count ignores changed lines the report did not instrument](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B05`

- [The percentage is covered over total, and zero for a file without lines](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B06`

- [A record without its end line is closed by the next record or the end of the report](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B07`

- [A line entry with a checksum field keeps its hit count](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B08`

- [Entries before the first source-file line belong to no file](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B09`

- [Uncovered changed lines never exceed the instrumented changed lines](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-I01`

- [Branch and function entries do not change the line counts](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-X01`

- [A missing report returns the error](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-E01`

- [Branch entries record each branch, taken or not](layers/infra.md#lcinl--lcovingest--line-coverage-per-file-and-the-uncovered-lines-of-a-change-read-from-an-lcov-report) `LCINL-B10`

- [The canonical format is read under each of its names](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B01`

- [Killed and timed-out mutants count as killed](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B02`

- [A survivor counts as survived with its line](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B03`

- [Uncovered mutants are counted apart and stay out of the score](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B04`

- [Ignored mutants are counted apart and stay out of the score](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B05`

- [A mutant that failed to compile stays out of the count and the score](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B06`

- [A file where no mutant ran has no score](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B07`

- [The thresholds are read from the report](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B08`

- [File paths are normalized to the map's form](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B09`

- [A file where nothing ran has no score and keeps the ignored count](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-I01`

- [Thresholds absent from the report stay zero](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-X01`

- [An unknown format is refused naming the accepted ones](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-E01`

- [A report that is not the canonical format is refused](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-E02`

- [A report with no file and no schema version is refused](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-E03`

- [A missing report returns the read error](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-E04`

- [A report in the format with no file had nothing to mutate](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B10`

- [A static survivor is counted apart and out of the score](layers/infra.md#mtinm--mutationingest--the-mutation-score-per-file-read-from-a-mutation-testing-elements-report) `MTINM-B11`

- [The listed files are read into one result per file](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B01`

- [Killed and timed-out mutants count as killed](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B02`

- [A mutant that lived counts as survived with its line](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B03`

- [Not viable, runnable, skipped and unknown statuses stay out of the score](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B04`

- [The status is matched ignoring case and spaces](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B05`

- [The thresholds stay zero](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B06`

- [File paths are normalized as in the canonical reading](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B07`

- [The score is killed over killed plus survived](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-I01`

- [A mutant no test covered is counted apart and does not enter the score](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B08`

- [A file where no mutant ran scores 100](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-B09`

- [The report's own efficacy figure is not used](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-X01`

- [A canonical-format report under the gremlins format is refused naming format](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-E01`

- [A report without files is refused](layers/infra.md#gring--gremlinsingest--the-mutation-score-per-file-read-from-a-gremlins-report) `GRING-E02`

- [A failure past its timeout ran out of time](layers/infra.md#tmtie--timeoutfailure--telling-a-test-that-ran-out-of-time-from-one-that-failed-its-assertion) `TMTIE-B01`

- [A wait that ran out is told by its line](layers/infra.md#tmtie--timeoutfailure--telling-a-test-that-ran-out-of-time-from-one-that-failed-its-assertion) `TMTIE-B02`

- [A failed assertion is not a timeout](layers/infra.md#tmtie--timeoutfailure--telling-a-test-that-ran-out-of-time-from-one-that-failed-its-assertion) `TMTIE-B03`

- [The tests that passed on a retry are kept](layers/infra.md#tmtie--timeoutfailure--telling-a-test-that-ran-out-of-time-from-one-that-failed-its-assertion) `TMTIE-B04`

- [An unreadable test file counts for nothing](layers/infra.md#tmtie--timeoutfailure--telling-a-test-that-ran-out-of-time-from-one-that-failed-its-assertion) `TMTIE-B05`

- [Semver versions are ordered as SemVer 2.0 says](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B01`

- [A calver version is read in the widths its format gives](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B02`

- [A number version is a non-negative integer](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B03`

- [A pattern version is ordered by its groups](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B04`

- [Semver raises a part and resets the ones after it, and a pre-release is the release it precedes](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B05`

- [Calver takes the date from today and its counter goes up only on the same date](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B06`

- [A pattern raises the group it names and resets the later ones](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B07`

- [Manual is the version the sources hold](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B08`

- [Increment raises the latest release, and stays there with no commit since it](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B09`

- [Semantic raises the release by the largest change since it](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B10`

- [Semantic with initial bumps the minor for a breaking change, and types give a type its level](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B11`

- [Before any release, the sources hold the version, or the scheme gives its first one](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B12`

- [A Version footer forces the next version, the newest one winning](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B13`

- [None gives no version, whatever the footers say](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B14`

- [A scheme that reads nothing is refused](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-E01`

- [A version the scheme cannot read is an error, never smaller nor equal](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-E02`

- [A next version below the latest release is refused](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-E03`

- [A strategy that would have to guess is refused](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-E04`

- [intents raises the latest release by the largest bump of the intents waiting; none or no intent releases nothing](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B15`

- [promote and script take the version decided outside, saying by what, and fail with the reason when none was](layers/infra.md#vrsne--version--a-products-version-read-ordered-and-moved-and-the-next-one-decided) `VRSNE-B16`

- [The map says which judgments are asked and which are answered](layers/infra.md#wrbsw--work-base--the-one-base-the-progress-the-board-and-the-roadmap-read) `WRBSW-B01`

- [A judgment counts in its task's demand, else its plan's, else none](layers/infra.md#wrbsw--work-base--the-one-base-the-progress-the-board-and-the-roadmap-read) `WRBSW-B02`

- [The counts are written in the progress file](layers/infra.md#wrbsw--work-base--the-one-base-the-progress-the-board-and-the-roadmap-read) `WRBSW-B03`

- [An open judgment records the task in progress](layers/infra.md#wrbsw--work-base--the-one-base-the-progress-the-board-and-the-roadmap-read) `WRBSW-B04`

- [A progress file edited by hand is not counted in](layers/infra.md#wrbsw--work-base--the-one-base-the-progress-the-board-and-the-roadmap-read) `WRBSW-E01`

- [The findings in issues/ are counted by their target's demand](layers/infra.md#wrbsw--work-base--the-one-base-the-progress-the-board-and-the-roadmap-read) `WRBSW-B05`

## mapa

- [Each scanned file becomes a node with its layer's tags and regime](layers/mapa.md#grblg-b01--each-scanned-file-becomes-a-node-with-its-layers-tags-and-regime) `GRBLG-B01`

- [The declared identity wins over cited codes and over the anchor](layers/mapa.md#grblg-b02--the-declared-identity-wins-over-cited-codes-and-over-the-anchor) `GRBLG-B02`

- [A derived file takes its sibling anchor's identity](layers/mapa.md#grblg-b03--a-derived-file-takes-its-sibling-anchors-identity) `GRBLG-B03`

- [With no header and no anchor, the first code's root is the identity](layers/mapa.md#grblg-b04--with-no-header-and-no-anchor-the-first-codes-root-is-the-identity) `GRBLG-B04`

- [A vendored file has no local identity](layers/mapa.md#grblg-b05--a-vendored-file-has-no-local-identity) `GRBLG-B05`

- [Only a header marks the identity as declared](layers/mapa.md#grblg-b06--only-a-header-marks-the-identity-as-declared) `GRBLG-B06`

- [The pieces of one unit are linked](layers/mapa.md#grblg-b07--the-pieces-of-one-unit-are-linked) `GRBLG-B07`

- [With the code as anchor, the relations still go down from the spec](layers/mapa.md#grblg-b08--with-the-code-as-anchor-the-relations-still-go-down-from-the-spec) `GRBLG-B08`

- [Without a feature, the spec is tested by the test](layers/mapa.md#grblg-b09--without-a-feature-the-spec-is-tested-by-the-test) `GRBLG-B09`

- [A layer override reaches the spec through the layer it declares](layers/mapa.md#grblg-b10--a-layer-override-reaches-the-spec-through-the-layer-it-declares) `GRBLG-B10`

- [A code override replaces the templates of the kinds it declares, and the others fall back to the default](layers/mapa.md#grblg-b11--a-code-override-replaces-the-templates-of-the-kinds-it-declares-and-the-others-fall-back-to-the-default) `GRBLG-B11`

- [A bracketed directory is literal and a template wildcard expands](layers/mapa.md#grblg-b12--a-bracketed-directory-is-literal-and-a-template-wildcard-expands) `GRBLG-B12`

- [A shared own code links spec and test across directories only](layers/mapa.md#grblg-b13--a-shared-own-code-links-spec-and-test-across-directories-only) `GRBLG-B13`

- [A guide governs the layers of its tag only, and never itself](layers/mapa.md#grblg-b14--a-guide-governs-the-layers-of-its-tag-only-and-never-itself) `GRBLG-B14`

- [A dependency row becomes a relation to an existing file](layers/mapa.md#grblg-b15--a-dependency-row-becomes-a-relation-to-an-existing-file) `GRBLG-B15`

- [A seed path is exact and a bare name must be unique](layers/mapa.md#grblg-b16--a-seed-path-is-exact-and-a-bare-name-must-be-unique) `GRBLG-B16`

- [A need links only an existing plan](layers/mapa.md#grblg-b17--a-need-links-only-an-existing-plan) `GRBLG-B17`

- [Realized doctrine and flag scenarios resolve by unit code](layers/mapa.md#grblg-b18--realized-doctrine-and-flag-scenarios-resolve-by-unit-code) `GRBLG-B18`

- [Nodes and relations are sorted](layers/mapa.md#grblg-b19--nodes-and-relations-are-sorted) `GRBLG-B19`

- [A rebuild keeps the stamps and judgments of surviving relations](layers/mapa.md#grblg-b20--a-rebuild-keeps-the-stamps-and-judgments-of-surviving-relations) `GRBLG-B20`

- [A rebuild keeps a signal only for an unchanged file](layers/mapa.md#grblg-b21--a-rebuild-keeps-a-signal-only-for-an-unchanged-file) `GRBLG-B21`

- [The build does not depend on the order of the files](layers/mapa.md#grblg-i01--the-build-does-not-depend-on-the-order-of-the-files) `GRBLG-I01`

- [With no dates given, nodes carry no date](layers/mapa.md#grblg-x01--with-no-dates-given-nodes-carry-no-date) `GRBLG-X01`

- [No relation points to a file that was not scanned](layers/mapa.md#grblg-x02--no-relation-points-to-a-file-that-was-not-scanned) `GRBLG-X02`

- [A support file becomes a node marked as support](layers/mapa.md#grblg-b22--a-support-file-becomes-a-node-marked-as-support) `GRBLG-B22`

- [The edges are in a total order](layers/mapa.md#grblg-i02--the-edges-are-in-a-total-order) `GRBLG-I02`

- [Signals are filled from another map at the same revision](layers/mapa.md#grblg-b23--signals-are-filled-from-another-map-at-the-same-revision) `GRBLG-B23`

- [A file's own code is its file code, and a ref keeps its unit](layers/mapa.md#grblg-b24--a-files-own-code-is-its-file-code-and-a-ref-keeps-its-unit) `GRBLG-B24`

- [A file with a code of its own and a ref links across directories through the unit it refs](layers/mapa.md#grblg-b25--a-file-with-a-code-of-its-own-and-a-ref-links-across-directories-through-the-unit-it-refs) `GRBLG-B25`

- [The @dep and @navigates flags become edges to the file whose own code they name](layers/mapa.md#grblg-b26--the-dep-and-navigates-flags-become-edges-to-the-file-whose-own-code-they-name) `GRBLG-B26`

- [A file's kinded dependencies are its resources in the map](layers/mapa.md#grblg-b27--a-files-kinded-dependencies-are-its-resources-in-the-map) `GRBLG-B27`

- [An edge carries whether its flag has a side effect on the tests](layers/mapa.md#grblg-b28--an-edge-carries-whether-its-flag-has-a-side-effect-on-the-tests) `GRBLG-B28`

- [A proof set aside comes back with its revision](layers/mapa.md#grblg-b29--a-proof-set-aside-comes-back-with-its-revision) `GRBLG-B29`

- [A unit's declared layer is a tag of its spec and its feature](layers/mapa.md#grblg-b30--a-units-declared-layer-is-a-tag-of-its-spec-and-its-feature) `GRBLG-B30`

- [A dependency on types only is an edge of kind type](layers/mapa.md#grblg-b31--a-dependency-on-types-only-is-an-edge-of-kind-type) `GRBLG-B31`

- [A test's doubles are resolved to one file each](layers/mapa.md#grblg-b32--a-tests-doubles-are-resolved-to-one-file-each) `GRBLG-B32`

- [A reader is tied to every writer of its data](layers/mapa.md#grblg-b33--a-reader-is-tied-to-every-writer-of-its-data) `GRBLG-B33`

- [An artifact's node carries its items, and each spec whose code an item carries references the artifact, once](layers/mapa.md#grblg-b34--an-artifacts-node-carries-its-items-and-each-spec-whose-code-an-item-carries-references-the-artifact-once) `GRBLG-B34`

- [A file's contract uses are its node's, and the file references the artifact that holds each item it uses, once](layers/mapa.md#grblg-b35--a-files-contract-uses-are-its-nodes-and-the-file-references-the-artifact-that-holds-each-item-it-uses-once) `GRBLG-B35`

- [A file's records are its node's, and a file that cites a record references the file that declares it, once](layers/mapa.md#grblg-b36--a-files-records-are-its-nodes-and-a-file-that-cites-a-record-references-the-file-that-declares-it-once) `GRBLG-B36`

- [The feature is tested by every test its patterns find](layers/mapa.md#grblg-b37--the-feature-is-tested-by-every-test-its-patterns-find) `GRBLG-B37`

- [A new file keeps the signal the signals file brought for it](layers/mapa.md#grblg-b38--a-new-file-keeps-the-signal-the-signals-file-brought-for-it) `GRBLG-B38`

- [A document with no header owns no unit, whatever rules it cites](layers/mapa.md#grblg-b39--a-document-with-no-header-owns-no-unit-whatever-rules-it-cites) `GRBLG-B39`

- [A code file that joins a unit by its header's ref is specified by the unit's spec](layers/mapa.md#grblg-b40--a-code-file-that-joins-a-unit-by-its-headers-ref-is-specified-by-the-units-spec) `GRBLG-B40`

- [A mention ties the citing file to the spec of what it cites](layers/mapa.md#grblg-b41--a-mention-ties-the-citing-file-to-the-spec-of-what-it-cites) `GRBLG-B41`

- [The task a file's judgments count in survives a rebuild](layers/mapa.md#grblg-b42--the-task-a-files-judgments-count-in-survives-a-rebuild) `GRBLG-B42`

- [A test that was never ingested has no verdict](layers/mapa.md#evfra-b01--a-test-that-was-never-ingested-has-no-verdict) `EVFRA-B01`

- [The test's own change expires its evidence](layers/mapa.md#evfra-b02--the-tests-own-change-expires-its-evidence) `EVFRA-B02`

- [A composed script that changed is named as the culprit](layers/mapa.md#evfra-b03--a-composed-script-that-changed-is-named-as-the-culprit) `EVFRA-B03`

- [Nothing moved means no verdict](layers/mapa.md#evfra-b04--nothing-moved-means-no-verdict) `EVFRA-B04`

- [A signal with no recorded closure is judged by its own file only](layers/mapa.md#evfra-b05--a-signal-with-no-recorded-closure-is-judged-by-its-own-file-only) `EVFRA-B05`

- [The closure descends transitively with current revisions](layers/mapa.md#evfra-b06--the-closure-descends-transitively-with-current-revisions) `EVFRA-B06`

- [A no-propagation node is in the closure but not walked through](layers/mapa.md#evfra-b07--a-no-propagation-node-is-in-the-closure-but-not-walked-through) `EVFRA-B07`

- [A recorded node that left the graph is not a culprit](layers/mapa.md#evfra-b08--a-recorded-node-that-left-the-graph-is-not-a-culprit) `EVFRA-B08`

- [The closure never contains the test itself](layers/mapa.md#evfra-i01--the-closure-never-contains-the-test-itself) `EVFRA-I01`

- [The closure never climbs to the spec above the test](layers/mapa.md#evfra-x01--the-closure-never-climbs-to-the-spec-above-the-test) `EVFRA-X01`

- [A capture's target enters the closure and is not descended](layers/mapa.md#evfra-b09--a-captures-target-enters-the-closure-and-is-not-descended) `EVFRA-B09`

- [A component whose capture diverged stales the captures of who uses it](layers/mapa.md#evfra-b10--a-component-whose-capture-diverged-stales-the-captures-of-who-uses-it) `EVFRA-B10`

- [A flow that asserts a navigation goes stale when its Out row changes or goes, and a flow that passes through does not](layers/mapa.md#evfra-b11--a-flow-that-asserts-a-navigation-goes-stale-when-its-out-row-changes-or-goes-and-a-flow-that-passes-through-does-not) `EVFRA-B11`

- [A test's closure is what it asserts, not the wiring](layers/mapa.md#evfra-b12--a-tests-closure-is-what-it-asserts-not-the-wiring) `EVFRA-B12`

- [A stored closure is read through today's rule](layers/mapa.md#evfra-b13--a-stored-closure-is-read-through-todays-rule) `EVFRA-B13`

- [A test's closure stops at the files it replaces with a double](layers/mapa.md#evfra-b14--a-tests-closure-stops-at-the-files-it-replaces-with-a-double) `EVFRA-B14`

- [A revision changed in place is the one the next judgment reads](layers/mapa.md#evfra-b15--a-revision-changed-in-place-is-the-one-the-next-judgment-reads) `EVFRA-B15`

- [A reader's proof holds the writer of its data, and not what the writer uses](layers/mapa.md#evfra-b16--a-readers-proof-holds-the-writer-of-its-data-and-not-what-the-writer-uses) `EVFRA-B16`

- [A proof stamps each file by its evidence revision, and a stamp holds when it is the file's evidence revision or its whole one](layers/mapa.md#evfra-b17--a-proof-stamps-each-file-by-its-evidence-revision-and-a-stamp-holds-when-it-is-the-files-evidence-revision-or-its-whole-one) `EVFRA-B17`

- [The written format and the oldest readable format are both accepted](layers/mapa.md#mpfrm-b01--the-written-format-and-the-oldest-readable-format-are-both-accepted) `MPFRM-B01`

- [A map from a newer binary is refused with the upgrade message](layers/mapa.md#mpfrm-b02--a-map-from-a-newer-binary-is-refused-with-the-upgrade-message) `MPFRM-B02`

- [A map older than the readable range asks for migration](layers/mapa.md#mpfrm-b03--a-map-older-than-the-readable-range-asks-for-migration) `MPFRM-B03`

- [A map with no version is format 1 and asks for migration](layers/mapa.md#mpfrm-b04--a-map-with-no-version-is-format-1-and-asks-for-migration) `MPFRM-B04`

- [The newer-map refusal never names the migration command](layers/mapa.md#mpfrm-b05--the-newer-map-refusal-never-names-the-migration-command) `MPFRM-B05`

- [Exactly format 9 is readable](layers/mapa.md#mpfrm-i01--exactly-format-9-is-readable) `MPFRM-I01`

- [Format 1 is migrated, not read](layers/mapa.md#mpfrm-x01--format-1-is-migrated-not-read) `MPFRM-X01`

- [Changing a spec propagates down to its code, feature and test](layers/mapa.md#imanm-b01--changing-a-spec-propagates-down-to-its-code-feature-and-test) `IMANM-B01`

- [A no-propagation child is reached but the wave stops there](layers/mapa.md#imanm-b02--a-no-propagation-child-is-reached-but-the-wave-stops-there) `IMANM-B02`

- [Changing code is validated upward against its spec and the spec's guide](layers/mapa.md#imanm-b03--changing-code-is-validated-upward-against-its-spec-and-the-specs-guide) `IMANM-B03`

- [Climbing to a shared guide does not reach the sibling unit](layers/mapa.md#imanm-b04--climbing-to-a-shared-guide-does-not-reach-the-sibling-unit) `IMANM-B04`

- [A node with no edges has no impact](layers/mapa.md#imanm-b05--a-node-with-no-edges-has-no-impact) `IMANM-B05`

- [The changed node is never in its own lists, even in a cycle](layers/mapa.md#imanm-i01--the-changed-node-is-never-in-its-own-lists-even-in-a-cycle) `IMANM-I01`

- [The analysis leaves the graph as it was](layers/mapa.md#imanm-x01--the-analysis-leaves-the-graph-as-it-was) `IMANM-X01`

- [The dependents are the side that depends, by level](layers/mapa.md#imanm-b06--the-dependents-are-the-side-that-depends-by-level) `IMANM-B06`

- [A tie of types alone, a stop and @noPropagation are listed and not walked past](layers/mapa.md#imanm-b07--a-tie-of-types-alone-a-stop-and-nopropagation-are-listed-and-not-walked-past) `IMANM-B07`

- [The dependencies are the other end of the same ties](layers/mapa.md#imanm-b08--the-dependencies-are-the-other-end-of-the-same-ties) `IMANM-B08`

- [The rulers are what governs the file, and the tests are those reached or holding it](layers/mapa.md#imanm-b09--the-rulers-are-what-governs-the-file-and-the-tests-are-those-reached-or-holding-it) `IMANM-B09`

- [A parent that imports only types is validated and not climbed past](layers/mapa.md#imanm-b10--a-parent-that-imports-only-types-is-validated-and-not-climbed-past) `IMANM-B10`

- [A change that left the file's evidence as it was confronts its dependents, and the climb stops there](layers/mapa.md#imanm-b11--a-change-that-left-the-files-evidence-as-it-was-confronts-its-dependents-and-the-climb-stops-there) `IMANM-B11`

- [An analyzer built once answers the impact of every node as the one-off analysis does](layers/mapa.md#imanm-b12--an-analyzer-built-once-answers-the-impact-of-every-node-as-the-one-off-analysis-does) `IMANM-B12`

- [A file is measured whole only when every test holding it ran](layers/mapa.md#imanm-b13--a-file-is-measured-whole-only-when-every-test-holding-it-ran) `IMANM-B13`

- [A suite ran whole when every test it measured before ran](layers/mapa.md#imanm-b14--a-suite-ran-whole-when-every-test-it-measured-before-ran) `IMANM-B14`

- [A new file enters with the same nodes and edges the full build gives](layers/mapa.md#ncrmn-b01--a-new-file-enters-with-the-same-nodes-and-edges-the-full-build-gives) `NCRMN-B01`

- [The derivation links inside the unit are replaced, removals included](layers/mapa.md#ncrmn-b02--the-derivation-links-inside-the-unit-are-replaced-removals-included) `NCRMN-B02`

- [A new anchor gives its declared code to its derived siblings](layers/mapa.md#ncrmn-b03--a-new-anchor-gives-its-declared-code-to-its-derived-siblings) `NCRMN-B03`

- [What the new file declares reaches the existing files](layers/mapa.md#ncrmn-b04--what-the-new-file-declares-reaches-the-existing-files) `NCRMN-B04`

- [A known, ignored or unclassified file adds nothing](layers/mapa.md#ncrmn-b05--a-known-ignored-or-unclassified-file-adds-nothing) `NCRMN-B05`

- [On disk the addition runs under the lock, and not without a map](layers/mapa.md#ncrmn-b06--on-disk-the-addition-runs-under-the-lock-and-not-without-a-map) `NCRMN-B06`

- [The anchor that may own a new file is read, for the override its header chooses](layers/mapa.md#ncrmn-b07--the-anchor-that-may-own-a-new-file-is-read-for-the-override-its-header-chooses) `NCRMN-B07`

- [A relation an existing file declares toward the new one waits for the full build](layers/mapa.md#ncrmn-x01--a-relation-an-existing-file-declares-toward-the-new-one-waits-for-the-full-build) `NCRMN-X01`

- [A reader that fails changes nothing](layers/mapa.md#ncrmn-e01--a-reader-that-fails-changes-nothing) `NCRMN-E01`

- [A partial build keeps, on the files it does not read again, their items, their contract uses and their architecture](layers/mapa.md#ncrmn-b08--a-partial-build-keeps-on-the-files-it-does-not-read-again-their-items-their-contract-uses-and-their-architecture) `NCRMN-B08`

- [A test node sums its layers and records its revisions](layers/mapa.md#sgina-b01--a-test-node-sums-its-layers-and-records-its-revisions) `SGINA-B01`

- [Re-ingesting a layer replaces only that layer](layers/mapa.md#sgina-b02--re-ingesting-a-layer-replaces-only-that-layer) `SGINA-B02`

- [A full run records the proven rules and erases the lost ones](layers/mapa.md#sgina-b03--a-full-run-records-the-proven-rules-and-erases-the-lost-ones) `SGINA-B03`

- [One suite never erases another suite's proof](layers/mapa.md#sgina-b04--one-suite-never-erases-another-suites-proof) `SGINA-B04`

- [A suite that proves nothing leaves the union](layers/mapa.md#sgina-b05--a-suite-that-proves-nothing-leaves-the-union) `SGINA-B05`

- [A scenario only an older suite proves is stale on its own](layers/mapa.md#sgina-b06--a-scenario-only-an-older-suite-proves-is-stale-on-its-own) `SGINA-B06`

- [A partial run changes only what it saw](layers/mapa.md#sgina-b07--a-partial-run-changes-only-what-it-saw) `SGINA-B07`

- [The external proof a full run measured again is dropped](layers/mapa.md#sgina-b08--the-external-proof-a-full-run-measured-again-is-dropped) `SGINA-B08`

- [Coverage with no suite records the percentage and the baseline](layers/mapa.md#sgina-b09--coverage-with-no-suite-records-the-percentage-and-the-baseline) `SGINA-B09`

- [Suite coverage is the union of lines](layers/mapa.md#sgina-b10--suite-coverage-is-the-union-of-lines) `SGINA-B10`

- [Totals-only suites fall back to the best suite](layers/mapa.md#sgina-b11--totals-only-suites-fall-back-to-the-best-suite) `SGINA-B11`

- [A measurement of the current text replaces those of another](layers/mapa.md#sgina-b12--a-measurement-of-the-current-text-replaces-those-of-another) `SGINA-B12`

- [A report older than the file is kept without a revision alone, and dropped beside a fresh one](layers/mapa.md#sgina-b13--a-report-older-than-the-file-is-kept-without-a-revision-alone-and-dropped-beside-a-fresh-one) `SGINA-B13`

- [Line ranges round-trip](layers/mapa.md#sgina-b14--line-ranges-round-trip) `SGINA-B14`

- [Mutation totals and the per-scope measurement](layers/mapa.md#sgina-b15--mutation-totals-and-the-per-scope-measurement) `SGINA-B15`

- [A signal goes stale when its file moves](layers/mapa.md#sgina-b16--a-signal-goes-stale-when-its-file-moves) `SGINA-B16`

- [Paths match at a path boundary in either direction](layers/mapa.md#sgina-b17--paths-match-at-a-path-boundary-in-either-direction) `SGINA-B17`

- [Report paths resolve by the report's folder, or stay unowned](layers/mapa.md#sgina-b18--report-paths-resolve-by-the-reports-folder-or-stay-unowned) `SGINA-B18`

- [A report with no instrumented line leaves no percentage behind](layers/mapa.md#sgina-b19--a-report-with-no-instrumented-line-leaves-no-percentage-behind) `SGINA-B19`

- [Among several report paths matching a node, the exact one, then the closest in length, is always chosen](layers/mapa.md#sgina-b20--among-several-report-paths-matching-a-node-the-exact-one-then-the-closest-in-length-is-always-chosen) `SGINA-B20`

- [The proven rules are the sorted union of the suites](layers/mapa.md#sgina-i01--the-proven-rules-are-the-sorted-union-of-the-suites) `SGINA-I01`

- [Each measurement lands only on its kind of node](layers/mapa.md#sgina-x01--each-measurement-lands-only-on-its-kind-of-node) `SGINA-X01`

- [A mutation ingestion records the timed-out apart](layers/mapa.md#sgina-b21--a-mutation-ingestion-records-the-timed-out-apart) `SGINA-B21`

- [An execution ingestion records each test file's run time under its suite](layers/mapa.md#sgina-b22--an-execution-ingestion-records-each-test-files-run-time-under-its-suite) `SGINA-B22`

- [The mutation result keeps its own rev](layers/mapa.md#sgina-b25--the-mutation-result-keeps-its-own-rev) `SGINA-B25`

- [The tree's revs replace the map's](layers/mapa.md#sgina-b24--the-trees-revs-replace-the-maps) `SGINA-B24`

- [A run time Anchors measured is recorded on the node](layers/mapa.md#sgina-b23--a-run-time-anchors-measured-is-recorded-on-the-node) `SGINA-B23`

- [The branches are the union of the fresh suites](layers/mapa.md#sgina-b26--the-branches-are-the-union-of-the-fresh-suites) `SGINA-B26`

- [The lines of mutants no test ran are recorded](layers/mapa.md#sgina-b27--the-lines-of-mutants-no-test-ran-are-recorded) `SGINA-B27`

- [A proven variant is kept on the node that declares its rule](layers/mapa.md#sgina-b28--a-proven-variant-is-kept-on-the-node-that-declares-its-rule) `SGINA-B28`

- [A file the coverage report lists, or leaves out, says so](layers/mapa.md#sgina-b29--a-file-the-coverage-report-lists-or-leaves-out-says-so) `SGINA-B29`

- [A suite that ran none of a file's lines leaves its coverage](layers/mapa.md#sgina-b30--a-suite-that-ran-none-of-a-files-lines-leaves-its-coverage) `SGINA-B30`

- [The external coverage goes only from the files the run covered](layers/mapa.md#sgina-b31--the-external-coverage-goes-only-from-the-files-the-run-covered) `SGINA-B31`

- [The suites another measurement holds and this signal does not are adopted, and the ones it has stay](layers/mapa.md#sgina-b40--the-suites-another-measurement-holds-and-this-signal-does-not-are-adopted-and-the-ones-it-has-stay) `SGINA-B40`

- [A late run stamps what changed after it as changed](layers/mapa.md#sgina-b32--a-late-run-stamps-what-changed-after-it-as-changed) `SGINA-B32`

- [Each test file and proven code of a merged report is stamped by its own run](layers/mapa.md#sgina-b36--each-test-file-and-proven-code-of-a-merged-report-is-stamped-by-its-own-run) `SGINA-B36`

- [A suite proving only a scenario the spec no longer declares leaves](layers/mapa.md#sgina-b33--a-suite-proving-only-a-scenario-the-spec-no-longer-declares-leaves) `SGINA-B33`

- [An old suite whose codes are all proven again at the current rev does not stale the union](layers/mapa.md#sgina-b34--an-old-suite-whose-codes-are-all-proven-again-at-the-current-rev-does-not-stale-the-union) `SGINA-B34`

- [The static survivors of a file are kept on its signal and its scope](layers/mapa.md#sgina-b35--the-static-survivors-of-a-file-are-kept-on-its-signal-and-its-scope) `SGINA-B35`

- [The lines where a mutant survived are recorded](layers/mapa.md#sgina-b37--the-lines-where-a-mutant-survived-are-recorded) `SGINA-B37`

- [An isolated mutation keeps the uncovered lines of a wider run](layers/mapa.md#sgina-b38--an-isolated-mutation-keeps-the-uncovered-lines-of-a-wider-run) `SGINA-B38`

- [Each scope keeps its survivors' lines](layers/mapa.md#sgina-b39--each-scope-keeps-its-survivors-lines) `SGINA-B39`

- [A variant the features no longer declare leaves the proof, and the spec is fresh](layers/mapa.md#sgina-b41--a-variant-the-features-no-longer-declare-leaves-the-proof-and-the-spec-is-fresh) `SGINA-B41`

- [The lock is a file beside the map with its owner](layers/mapa.md#mplck-b01--the-lock-is-a-file-beside-the-map-with-its-owner) `MPLCK-B01`

- [A second writer waits for the first](layers/mapa.md#mplck-b02--a-second-writer-waits-for-the-first) `MPLCK-B02`

- [An abandoned lock is taken over, a live one is not](layers/mapa.md#mplck-b03--an-abandoned-lock-is-taken-over-a-live-one-is-not) `MPLCK-B03`

- [Parallel processes each changing their part all reach the map](layers/mapa.md#mplck-b04--parallel-processes-each-changing-their-part-all-reach-the-map) `MPLCK-B04`

- [The lock is released when the function returns](layers/mapa.md#mplck-b05--the-lock-is-released-when-the-function-returns) `MPLCK-B05`

- [A lock held past the timeout](layers/mapa.md#mplck-e01--a-lock-held-past-the-timeout) `MPLCK-E01`

- [No map, or a refused change, writes nothing](layers/mapa.md#mplck-e02--no-map-or-a-refused-change-writes-nothing) `MPLCK-E02`

- [A lock that cannot be created names the file](layers/mapa.md#mplck-e03--a-lock-that-cannot-be-created-names-the-file) `MPLCK-E03`

- [The lock protects any file by name](layers/mapa.md#mplck-b06--the-lock-protects-any-file-by-name) `MPLCK-B06`

- [The release insists on a removal refused for a moment](layers/mapa.md#mplck-b07--the-release-insists-on-a-removal-refused-for-a-moment) `MPLCK-B07`

- [A relation never stamped is stale](layers/mapa.md#grmdg-b01--a-relation-never-stamped-is-stale) `GRMDG-B01`

- [A stamp is fresh while both ends keep their revisions](layers/mapa.md#grmdg-b02--a-stamp-is-fresh-while-both-ends-keep-their-revisions) `GRMDG-B02`

- [A mutation scope is stale only against a recorded, different revision](layers/mapa.md#grmdg-b03--a-mutation-scope-is-stale-only-against-a-recorded-different-revision) `GRMDG-B03`

- [The map file's keys are fixed and English](layers/mapa.md#grmdg-i01--the-map-files-keys-are-fixed-and-english) `GRMDG-I01`

- [Empty optional fields are left out](layers/mapa.md#grmdg-i02--empty-optional-fields-are-left-out) `GRMDG-I02`

- [The node kinds and relation types are the fixed vocabulary](layers/mapa.md#grmdg-i03--the-node-kinds-and-relation-types-are-the-fixed-vocabulary) `GRMDG-I03`

- [The stamp's date and verdict play no part in staleness](layers/mapa.md#grmdg-x01--the-stamps-date-and-verdict-play-no-part-in-staleness) `GRMDG-X01`

- [The navigation between screens is an edge type of its own](layers/mapa.md#grmdg-b04--the-navigation-between-screens-is-an-edge-type-of-its-own) `GRMDG-B04`

- [A node keeps one reason per gate, the last; an empty one drops it](layers/mapa.md#grmdg-b05--a-node-keeps-one-reason-per-gate-the-last-an-empty-one-drops-it) `GRMDG-B05`

- [A guide governs only the targets of its governs edges, sorted](layers/mapa.md#grqrg-b01--a-guide-governs-only-the-targets-of-its-governs-edges-sorted) `GRQRG-B01`

- [The governance summary counts governs edges only](layers/mapa.md#grqrg-b02--the-governance-summary-counts-governs-edges-only) `GRQRG-B02`

- [The neighbourhood is one step each way, sorted](layers/mapa.md#grqrg-b03--the-neighbourhood-is-one-step-each-way-sorted) `GRQRG-B03`

- [Orphans are the nodes with no edge, sorted](layers/mapa.md#grqrg-b04--orphans-are-the-nodes-with-no-edge-sorted) `GRQRG-B04`

- [Statistics count nodes and edges by kind and type](layers/mapa.md#grqrg-b05--statistics-count-nodes-and-edges-by-kind-and-type) `GRQRG-B05`

- [Parents come before their children](layers/mapa.md#grqrg-b06--parents-come-before-their-children) `GRQRG-B06`

- [A depends-on edge imposes no order](layers/mapa.md#grqrg-b07--a-depends-on-edge-imposes-no-order) `GRQRG-B07`

- [Cycle members are appended at the end](layers/mapa.md#grqrg-b08--cycle-members-are-appended-at-the-end) `GRQRG-B08`

- [The order does not depend on how nodes are stored](layers/mapa.md#grqrg-i01--the-order-does-not-depend-on-how-nodes-are-stored) `GRQRG-I01`

- [Queries leave the graph as it was](layers/mapa.md#grqrg-x01--queries-leave-the-graph-as-it-was) `GRQRG-X01`

- [A node's unit codes come from its identity edges](layers/mapa.md#grqrg-b09--a-nodes-unit-codes-come-from-its-identity-edges) `GRQRG-B09`

- [Neighbors reads through an index of the edges, and follows the slice when it is replaced, grows, is reordered in place or has an edge's end renamed](layers/mapa.md#grqrg-b10--neighbors-reads-through-an-index-of-the-edges-and-follows-the-slice-when-it-is-replaced-grows-is-reordered-in-place-or-has-an-edges-end-renamed) `GRQRG-B10`

- [A review holds only at the revision it looked at](layers/mapa.md#mprvm-b01--a-review-holds-only-at-the-revision-it-looked-at) `MPRVM-B01`

- [Recording a review replaces the same gate's and keeps the others](layers/mapa.md#mprvm-b02--recording-a-review-replaces-the-same-gates-and-keeps-the-others) `MPRVM-B02`

- [A rebuild keeps the reviews whatever the revision](layers/mapa.md#mprvm-b03--a-rebuild-keeps-the-reviews-whatever-the-revision) `MPRVM-B03`

- [A node holds at most one review per gate](layers/mapa.md#mprvm-i01--a-node-holds-at-most-one-review-per-gate) `MPRVM-I01`

- [Who reviewed is kept as given](layers/mapa.md#mprvm-x01--who-reviewed-is-kept-as-given) `MPRVM-X01`

- [Only relations with both ends confronted are stamped](layers/mapa.md#edstd-b01--only-relations-with-both-ends-confronted-are-stamped) `EDSTD-B01`

- [The verdict is issue when an end failed and ok when both passed](layers/mapa.md#edstd-b02--the-verdict-is-issue-when-an-end-failed-and-ok-when-both-passed) `EDSTD-B02`

- [A waived stamp is kept as it was](layers/mapa.md#edstd-b03--a-waived-stamp-is-kept-as-it-was) `EDSTD-B03`

- [A stamp is fresh until an end moves](layers/mapa.md#edstd-b04--a-stamp-is-fresh-until-an-end-moves) `EDSTD-B04`

- [The date moves only when revisions or verdict change](layers/mapa.md#edstd-b05--the-date-moves-only-when-revisions-or-verdict-change) `EDSTD-B05`

- [An undated stamp takes today's date](layers/mapa.md#edstd-b06--an-undated-stamp-takes-todays-date) `EDSTD-B06`

- [One relation is stamped by its ends, a missing one answers false](layers/mapa.md#edstd-b07--one-relation-is-stamped-by-its-ends-a-missing-one-answers-false) `EDSTD-B07`

- [Stamping a relation by gate records the gate and a judgment](layers/mapa.md#edstd-b08--stamping-a-relation-by-gate-records-the-gate-and-a-judgment) `EDSTD-B08`

- [Stamping a node stamps every relation touching it](layers/mapa.md#edstd-b09--stamping-a-node-stamps-every-relation-touching-it) `EDSTD-B09`

- [A judgment holds only at the revisions it was given and only for its gate](layers/mapa.md#edstd-b10--a-judgment-holds-only-at-the-revisions-it-was-given-and-only-for-its-gate) `EDSTD-B10`

- [A judgment survives the next check round](layers/mapa.md#edstd-b11--a-judgment-survives-the-next-check-round) `EDSTD-B11`

- [One judgment per gate, its date kept when nothing changed](layers/mapa.md#edstd-b12--one-judgment-per-gate-its-date-kept-when-nothing-changed) `EDSTD-B12`

- [The stale relations are listed](layers/mapa.md#edstd-b13--the-stale-relations-are-listed) `EDSTD-B13`

- [Judging keeps a waiver another gate recorded, and the gate that waived replaces its own](layers/mapa.md#edstd-b14--judging-keeps-a-waiver-another-gate-recorded-and-the-gate-that-waived-replaces-its-own) `EDSTD-B14`

- [The same round on the same day gives the same stamps](layers/mapa.md#edstd-i01--the-same-round-on-the-same-day-gives-the-same-stamps) `EDSTD-I01`

- [A round carries only the stamps it changed to the map on disk](layers/mapa.md#edstd-b15--a-round-carries-only-the-stamps-it-changed-to-the-map-on-disk) `EDSTD-B15`

- [The stamp carries the caller's date](layers/mapa.md#edstd-x01--the-stamp-carries-the-callers-date) `EDSTD-X01`

- [A new revision that proves nothing new keeps what was measured](layers/mapa.md#edstd-b16--a-new-revision-that-proves-nothing-new-keeps-what-was-measured) `EDSTD-B16`

- [A declared change keeps what was proven, and the lines only when asked](layers/mapa.md#edstd-b17--a-declared-change-keeps-what-was-proven-and-the-lines-only-when-asked) `EDSTD-B17`

- [A repair carries only the evidence that held at the file's revision before it](layers/mapa.md#edstd-b18--a-repair-carries-only-the-evidence-that-held-at-the-files-revision-before-it) `EDSTD-B18`

- [A rebuild carries the evidence of a file whose evidence revision held](layers/mapa.md#edstd-b19--a-rebuild-carries-the-evidence-of-a-file-whose-evidence-revision-held) `EDSTD-B19`

- [A spec whose rules alone changed carries its evidence with those rules' scenarios stale](layers/mapa.md#edstd-b20--a-spec-whose-rules-alone-changed-carries-its-evidence-with-those-rules-scenarios-stale) `EDSTD-B20`

- [A stale scenario is fresh again when a run proves it, or the author keeps the evidence](layers/mapa.md#edstd-b21--a-stale-scenario-is-fresh-again-when-a-run-proves-it-or-the-author-keeps-the-evidence) `EDSTD-B21`

- [Advancing a node to its content carries the evidence its revisions show unchanged](layers/mapa.md#edstd-b22--advancing-a-node-to-its-content-carries-the-evidence-its-revisions-show-unchanged) `EDSTD-B22`

- [A moved file's old evidence is read again from the content at its revision](layers/mapa.md#edstd-b23--a-moved-files-old-evidence-is-read-again-from-the-content-at-its-revision) `EDSTD-B23`

- [A judgment holds only while its ruler is the same](layers/mapa.md#edstd-b28--a-judgment-holds-only-while-its-ruler-is-the-same) `EDSTD-B28`

- [A judgment on a node with no edge, and one about the configuration](layers/mapa.md#edstd-b24--a-judgment-on-a-node-with-no-edge-and-one-about-the-configuration) `EDSTD-B24`

- [A moved file keeps its evidence at its new path](layers/mapa.md#edstd-b25--a-moved-file-keeps-its-evidence-at-its-new-path) `EDSTD-B25`

- [A comment-only edit moves the coverage to the new line numbers, unless a coverage directive changed](layers/mapa.md#edstd-b26--a-comment-only-edit-moves-the-coverage-to-the-new-line-numbers-unless-a-coverage-directive-changed) `EDSTD-B26`

- [A recode carries the proofs to the new codes and the rewritten files' evidence](layers/mapa.md#edstd-b27--a-recode-carries-the-proofs-to-the-new-codes-and-the-rewritten-files-evidence) `EDSTD-B27`

- [A mention is judged at its places and the rules it cites](layers/mapa.md#edstd-b29--a-mention-is-judged-at-its-places-and-the-rules-it-cites) `EDSTD-B29`

- [A judgment per edge answers for every edge of its type](layers/mapa.md#edstd-b30--a-judgment-per-edge-answers-for-every-edge-of-its-type) `EDSTD-B30`

- [Saving stamps the current format and the running binary's release](layers/mapa.md#grprg-b01--saving-stamps-the-current-format-and-the-running-binarys-release) `GRPRG-B01`

- [The saved file starts with the fixed comment header](layers/mapa.md#grprg-b02--the-saved-file-starts-with-the-fixed-comment-header) `GRPRG-B02`

- [A save that changes only the writer's release leaves the file untouched](layers/mapa.md#grprg-b03--a-save-that-changes-only-the-writers-release-leaves-the-file-untouched) `GRPRG-B03`

- [A real change rewrites the file with the running release](layers/mapa.md#grprg-b04--a-real-change-rewrites-the-file-with-the-running-release) `GRPRG-B04`

- [A later release restamps an unchanged map, an earlier one does not](layers/mapa.md#grprg-b08--a-later-release-restamps-an-unchanged-map-an-earlier-one-does-not) `GRPRG-B08`

- [Loading a map in an unreadable format is refused](layers/mapa.md#grprg-b05--loading-a-map-in-an-unreadable-format-is-refused) `GRPRG-B05`

- [A saved graph loads back unchanged](layers/mapa.md#grprg-i01--a-saved-graph-loads-back-unchanged) `GRPRG-I01`

- [An unreadable map yields no graph at all](layers/mapa.md#grprg-x01--an-unreadable-map-yields-no-graph-at-all) `GRPRG-X01`

- [Loading a missing file returns the read error](layers/mapa.md#grprg-e01--loading-a-missing-file-returns-the-read-error) `GRPRG-E01`

- [Loading text that is not the map returns the parse error](layers/mapa.md#grprg-e02--loading-text-that-is-not-the-map-returns-the-parse-error) `GRPRG-E02`

- [Saving into a missing directory returns the write error](layers/mapa.md#grprg-e04--saving-into-a-missing-directory-returns-the-write-error) `GRPRG-E04`

- [A map read from bytes is read like one from disk](layers/mapa.md#grprg-b06--a-map-read-from-bytes-is-read-like-one-from-disk) `GRPRG-B06`

- [An empty signal loads as no signal](layers/mapa.md#grprg-b07--an-empty-signal-loads-as-no-signal) `GRPRG-B07`

- [The map is written a node and an edge at a time, in the very bytes the whole graph marshals to](layers/mapa.md#grprg-b09--the-map-is-written-a-node-and-an-edge-at-a-time-in-the-very-bytes-the-whole-graph-marshals-to) `GRPRG-B09`

- [The evidence is written to the signals file, a line per measured node, and the map holds none](layers/mapa.md#grprg-b10--the-evidence-is-written-to-the-signals-file-a-line-per-measured-node-and-the-map-holds-none) `GRPRG-B10`

- [The edges' ends and the files a closure read are named by key, and read back as paths](layers/mapa.md#grprg-b11--the-edges-ends-and-the-files-a-closure-read-are-named-by-key-and-read-back-as-paths) `GRPRG-B11`

- [Two paths with one key, or an edge's end that is another node's key, are refused naming both](layers/mapa.md#grprg-b12--two-paths-with-one-key-or-an-edges-end-that-is-another-nodes-key-are-refused-naming-both) `GRPRG-B12`

- [Merging the signals file keeps each node's side that ingested last, ours on a tie, with both sides' proofs set aside](layers/mapa.md#grprg-b13--merging-the-signals-file-keeps-each-nodes-side-that-ingested-last-ours-on-a-tie-with-both-sides-proofs-set-aside) `GRPRG-B13`

- [A map that still holds its evidence and its edges by path is read whole, and the next save moves the evidence out](layers/mapa.md#grprg-b14--a-map-that-still-holds-its-evidence-and-its-edges-by-path-is-read-whole-and-the-next-save-moves-the-evidence-out) `GRPRG-B14`

- [The map alone is read and written with no signals file, for the merge driver's temporary sides](layers/mapa.md#grprg-b15--the-map-alone-is-read-and-written-with-no-signals-file-for-the-merge-drivers-temporary-sides) `GRPRG-B15`

- [A rebuild refuses a map in a format it does not read](layers/mapa.md#grprg-b16--a-rebuild-refuses-a-map-in-a-format-it-does-not-read) `GRPRG-B16`

- [The deltas are laid over the base in the order of their names](layers/mapa.md#grprg-b17--the-deltas-are-laid-over-the-base-in-the-order-of-their-names) `GRPRG-B17`

- [A save writes the base for a project with none, and a delta of what changed otherwise](layers/mapa.md#grprg-b18--a-save-writes-the-base-for-a-project-with-none-and-a-delta-of-what-changed-otherwise) `GRPRG-B18`

- [Compacting folds the deltas into the base and removes them](layers/mapa.md#grprg-b19--compacting-folds-the-deltas-into-the-base-and-removes-them) `GRPRG-B19`

- [The base and every delta are the map's signals](layers/mapa.md#grprg-b20--the-base-and-every-delta-are-the-maps-signals) `GRPRG-B20`

- [A save keeps only what the evidence changed](layers/mapa.md#grprg-b21--a-save-keeps-only-what-the-evidence-changed) `GRPRG-B21`

- [A read map is kept in the machine state, and read from there while its sources stay as they were](layers/mapa.md#grprg-b22--a-read-map-is-kept-in-the-machine-state-and-read-from-there-while-its-sources-stay-as-they-were) `GRPRG-B22`

- [With code as the anchor a code file tests through its own name](layers/mapa.md#tsunt-b01--with-code-as-the-anchor-a-code-file-tests-through-its-own-name) `TSUNT-B01`

- [With the spec as the anchor the code path gives the variables](layers/mapa.md#tsunt-b02--with-the-spec-as-the-anchor-the-code-path-gives-the-variables) `TSUNT-B02`

- [An override of the code's layer places its test elsewhere](layers/mapa.md#tsunt-b03--an-override-of-the-codes-layer-places-its-test-elsewhere) `TSUNT-B03`

- [A glob test template matches the tests it covers, a code template is read literally](layers/mapa.md#tsunt-b04--a-glob-test-template-matches-the-tests-it-covers-a-code-template-is-read-literally) `TSUNT-B04`

- [Only the map's tests are answered, each unit once, in order](layers/mapa.md#tsunt-b05--only-the-maps-tests-are-answered-each-unit-once-in-order) `TSUNT-B05`

## mapx

- [A VR test captures its unit's code file and images](layers/mapx.md#cptrs-b01--a-vr-test-captures-its-units-code-file-and-images) `CPTRS-B01`

- [What captures nothing gets no edge](layers/mapx.md#cptrs-b02--what-captures-nothing-gets-no-edge) `CPTRS-B02`

- [The closure of a capture is one level](layers/mapx.md#cptrs-b03--the-closure-of-a-capture-is-one-level) `CPTRS-B03`

- [A VR code is read whole with its state](layers/mapx.md#cptrs-b04--a-vr-code-is-read-whole-with-its-state) `CPTRS-B04`

- [The screen's change stales its capture, a component's does not](layers/mapx.md#cptrs-i01--the-screens-change-stales-its-capture-a-components-does-not) `CPTRS-I01`

- [A contract test captures its API unit, its spec and the OpenAPI document](layers/mapx.md#cptrs-b05--a-contract-test-captures-its-api-unit-its-spec-and-the-openapi-document) `CPTRS-B05`

- [A capture's closure reaches the uncaptured dependencies, and stops at a captured one](layers/mapx.md#cptrs-b06--a-captures-closure-reaches-the-uncaptured-dependencies-and-stops-at-a-captured-one) `CPTRS-B06`

- [Parts Used names become composes edges](layers/mapx.md#cptrs-b07--parts-used-names-become-composes-edges) `CPTRS-B07`

- [The captures a changed file reaches](layers/mapx.md#cptrs-b08--the-captures-a-changed-file-reaches) `CPTRS-B08`

- [A dependency the code's flags declare reaches the capture's closure and the impact of a change, transitively](layers/mapx.md#cptrs-b09--a-dependency-the-codes-flags-declare-reaches-the-captures-closure-and-the-impact-of-a-change-transitively) `CPTRS-B09`

- [A test captures the states it names, and no code a comment mentions](layers/mapx.md#cptrs-b10--a-test-captures-the-states-it-names-and-no-code-a-comment-mentions) `CPTRS-B10`

- [A frozen unit covers its files, and nothing that only cites it](layers/mapx.md#frscf-b01--a-frozen-unit-covers-its-files-and-nothing-that-only-cites-it) `FRSCF-B01`

- [A frozen doctrine freezes the rules that realize it](layers/mapx.md#frscf-b02--a-frozen-doctrine-freezes-the-rules-that-realize-it) `FRSCF-B02`

- [A freeze reads with its reason](layers/mapx.md#frscf-b03--a-freeze-reads-with-its-reason) `FRSCF-B03`

- [The frozen parts of the project, and of one freeze](layers/mapx.md#frscf-b04--the-frozen-parts-of-the-project-and-of-one-freeze) `FRSCF-B04`

- [No mark, no freeze](layers/mapx.md#frscf-i01--no-mark-no-freeze) `FRSCF-I01`

- [A frozen folder freezes its files and the units it owns](layers/mapx.md#frscf-b05--a-frozen-folder-freezes-its-files-and-the-units-it-owns) `FRSCF-B05`

## migra

- [A four-character code is widened, keeping it as the prefix](layers/migra.md#flcds-b01--a-four-character-code-is-widened-keeping-it-as-the-prefix) `FLCDS-B01`

- [The files of one unit get different code names](layers/migra.md#flcds-b02--the-files-of-one-unit-get-different-code-names) `FLCDS-B02`

- [A file's code is new and of five characters](layers/migra.md#flcds-b03--a-files-code-is-new-and-of-five-characters) `FLCDS-B03`

- [Only a text file with a comment syntax carries the line](layers/migra.md#flcds-b04--only-a-text-file-with-a-comment-syntax-carries-the-line) `FLCDS-B04`

- [The line goes below the header's opener, or in a new header](layers/migra.md#flcds-b05--the-line-goes-below-the-headers-opener-or-in-a-new-header) `FLCDS-B05`

- [A header carrying its unit's code turns it into a ref beside a code of its own](layers/migra.md#flcds-b06--a-header-carrying-its-units-code-turns-it-into-a-ref-beside-a-code-of-its-own) `FLCDS-B06`

- [The renamed codes are read old to current, a code renamed twice to the last one](layers/migra.md#flcds-b07--the-renamed-codes-are-read-old-to-current-a-code-renamed-twice-to-the-last-one) `FLCDS-B07`

- [The header's updated_at is set to the day given, and only in the header](layers/migra.md#flcds-b08--the-headers-updated-at-is-set-to-the-day-given-and-only-in-the-header) `FLCDS-B08`

- [A generic file name climbs its folders, and a saturated one gets no code](layers/migra.md#flcds-b09--a-generic-file-name-climbs-its-folders-and-a-saturated-one-gets-no-code) `FLCDS-B09`

- [The comments of the examples covering the project's files are added](layers/migra.md#synta-b01--the-comments-of-the-examples-covering-the-projects-files-are-added) `SYNTA-B01`

- [The family's lexicon fills what the project left empty](layers/migra.md#synta-b02--the-familys-lexicon-fills-what-the-project-left-empty) `SYNTA-B02`

- [Inside the project's own tests only what the old binary filled is added](layers/migra.md#synta-b03--inside-the-projects-own-tests-only-what-the-old-binary-filled-is-added) `SYNTA-B03`

- [The gates' shapes are added for the gates that read them](layers/migra.md#synta-b04--the-gates-shapes-are-added-for-the-gates-that-read-them) `SYNTA-B04`

- [The additions are written at the end of each block, the rest kept](layers/migra.md#synta-b05--the-additions-are-written-at-the-end-of-each-block-the-rest-kept) `SYNTA-B05`

- [A missing section is written whole, a flow-style one refused](layers/migra.md#synta-b06--a-missing-section-is-written-whole-a-flow-style-one-refused) `SYNTA-B06`

- [The example runners the project's suites run with are added](layers/migra.md#synta-b07--the-example-runners-the-projects-suites-run-with-are-added) `SYNTA-B07`

- [A project of several dialects has nothing to keep](layers/migra.md#synta-b08--a-project-of-several-dialects-has-nothing-to-keep) `SYNTA-B08`

## scan

- [An architecture spec's header gives its C4 level, element and details, and its tables its containers, components and relationships](layers/scan.md#arspr-b01--an-architecture-specs-header-gives-its-c4-level-element-and-details-and-its-tables-its-containers-components-and-relationships) `ARSPR-B01`

- [A spec whose header declares no c4-level is no architecture spec](layers/scan.md#arspr-b02--a-spec-whose-header-declares-no-c4-level-is-no-architecture-spec) `ARSPR-B02`

- [The contract annotations are read from the file's comments, with the schema's count, partial and attributes, and a client call's version](layers/scan.md#cnmrc-b01--the-contract-annotations-are-read-from-the-files-comments-with-the-schemas-count-partial-and-attributes-and-a-client-calls-version) `CNMRC-B01`

- [Undeclared comments give no marks, and a count that is not a number is read as none](layers/scan.md#cnmrc-b02--undeclared-comments-give-no-marks-and-a-count-that-is-not-a-number-is-read-as-none) `CNMRC-B02`

- [The built-in directories are skipped when nothing is declared](layers/scan.md#scigs-b01--the-built-in-directories-are-skipped-when-nothing-is-declared) `SCIGS-B01`

- [A layer pointing inside a built-in directory re-enables it, a catch-all does not](layers/scan.md#scigs-b02--a-layer-pointing-inside-a-built-in-directory-re-enables-it-a-catch-all-does-not) `SCIGS-B02`

- [A gitignore negation re-enables a built-in directory](layers/scan.md#scigs-b03--a-gitignore-negation-re-enables-a-built-in-directory) `SCIGS-B03`

- [The records Anchors writes are never scanned](layers/scan.md#scigs-b04--the-records-anchors-writes-are-never-scanned) `SCIGS-B04`

- [Editor and system ephemera never become files to scan](layers/scan.md#scigs-b05--editor-and-system-ephemera-never-become-files-to-scan) `SCIGS-B05`

- [A slash anchors a gitignore pattern at the root, no slash matches at any depth](layers/scan.md#scigs-b06--a-slash-anchors-a-gitignore-pattern-at-the-root-no-slash-matches-at-any-depth) `SCIGS-B06`

- [A trailing slash ignores the directory and what is below it, but not a file of that name](layers/scan.md#scigs-b07--a-trailing-slash-ignores-the-directory-and-what-is-below-it-but-not-a-file-of-that-name) `SCIGS-B07`

- [The last matching gitignore rule decides](layers/scan.md#scigs-b08--the-last-matching-gitignore-rule-decides) `SCIGS-B08`

- [Without a loaded ignore set the fixed exclusions still hold](layers/scan.md#scigs-b09--without-a-loaded-ignore-set-the-fixed-exclusions-still-hold) `SCIGS-B09`

- [No declaration re-enables the machinery directories](layers/scan.md#scigs-i01--no-declaration-re-enables-the-machinery-directories) `SCIGS-I01`

- [A nested gitignore does not change what the scan sees](layers/scan.md#scigs-x01--a-nested-gitignore-does-not-change-what-the-scan-sees) `SCIGS-X01`

- [The layer's selectors find the artifact's items, each named, with its code, version and a revision of its own content](layers/scan.md#aritr-b01--the-layers-selectors-find-the-artifacts-items-each-named-with-its-code-version-and-a-revision-of-its-own-content) `ARITR-B01`

- [A layer's converter turns the file into JSON, read on stdin with the path as $1, and what it printed is kept for the same content](layers/scan.md#aritr-b02--a-layers-converter-turns-the-file-into-json-read-on-stdin-with-the-path-as-1-and-what-it-printed-is-kept-for-the-same-content) `ARITR-B02`

- [A converter that fails, or a content that is not YAML or JSON, gives no items and says why](layers/scan.md#aritr-e01--a-converter-that-fails-or-a-content-that-is-not-yaml-or-json-gives-no-items-and-says-why) `ARITR-E01`

- [A selector of every depth finds each map holding the leaf key, named by its path](layers/scan.md#aritr-b03--a-selector-of-every-depth-finds-each-map-holding-the-leaf-key-named-by-its-path) `ARITR-B03`

- [A measure and the forms of a trigger are read](layers/scan.md#msrse-b01--a-measure-and-the-forms-of-a-trigger-are-read) `MSRSE-B01`

- [The value comes from the report and meets the target](layers/scan.md#msrse-b02--the-value-comes-from-the-report-and-meets-the-target) `MSRSE-B02`

- [A decision's value is marked in the code](layers/scan.md#msrse-b03--a-decisions-value-is-marked-in-the-code) `MSRSE-B03`

- [An annotation that does not read says its problem](layers/scan.md#msrse-e01--an-annotation-that-does-not-read-says-its-problem) `MSRSE-E01`

- [A limit's headroom is read, and a misplaced one is a problem](layers/scan.md#msrse-b04--a-limits-headroom-is-read-and-a-misplaced-one-is-a-problem) `MSRSE-B04`

- [Only the progress suffix marks a progress file](layers/scan.md#prflp-b01--only-the-progress-suffix-marks-a-progress-file) `PRFLP-B01`

- [The companion path replaces the extension of the last segment](layers/scan.md#prflp-b02--the-companion-path-replaces-the-extension-of-the-last-segment) `PRFLP-B02`

- [Two sides ticking neighbouring items keep both ticks](layers/scan.md#prflp-b03--two-sides-ticking-neighbouring-items-keep-both-ticks) `PRFLP-B03`

- [An item only on their side is added after our last item](layers/scan.md#prflp-b04--an-item-only-on-their-side-is-added-after-our-last-item) `PRFLP-B04`

- [The lines that are not items survive the merge](layers/scan.md#prflp-b05--the-lines-that-are-not-items-survive-the-merge) `PRFLP-B05`

- [A promoted tick keeps our indentation](layers/scan.md#prflp-b06--a-promoted-tick-keeps-our-indentation) `PRFLP-B06`

- [The done count reads both tick letters at any indentation](layers/scan.md#prflp-b07--the-done-count-reads-both-tick-letters-at-any-indentation) `PRFLP-B07`

- [Merging a side with itself changes nothing](layers/scan.md#prflp-i01--merging-a-side-with-itself-changes-nothing) `PRFLP-I01`

- [A merge never unticks an item](layers/scan.md#prflp-i02--a-merge-never-unticks-an-item) `PRFLP-I02`

- [An item whose text differs between the sides is kept twice](layers/scan.md#prflp-x01--an-item-whose-text-differs-between-the-sides-is-kept-twice) `PRFLP-X01`

- [The project's progress file stays out of the map](layers/scan.md#prflp-b08--the-projects-progress-file-stays-out-of-the-map) `PRFLP-B08`

- [The board's state and events stay out of the map](layers/scan.md#prflp-b09--the-boards-state-and-events-stay-out-of-the-map) `PRFLP-B09`

- [An ADR's radar block is read, each mean computed, and the winner is the best one no criterion vetoes](layers/scan.md#dcmtd-b01--an-adrs-radar-block-is-read-each-mean-computed-and-the-winner-is-the-best-one-no-criterion-vetoes) `DCMTD-B01`

- [The derived table is written between the ADR's markers](layers/scan.md#dcmtd-b02--the-derived-table-is-written-between-the-adrs-markers) `DCMTD-B02`

- [A radar block that does not read, or has a field it lacks, is said](layers/scan.md#dcmtd-e01--a-radar-block-that-does-not-read-or-has-a-field-it-lacks-is-said) `DCMTD-E01`

- [The winner with equal weights and without the decisive criterion](layers/scan.md#dcmtd-b03--the-winner-with-equal-weights-and-without-the-decisive-criterion) `DCMTD-B03`

- [The chart of a radar](layers/scan.md#dcmtd-b04--the-chart-of-a-radar) `DCMTD-B04`

- [A log's rows whose first cell is a code are records, with the status in the project's words, the successor of a superseded one and why one is realised by no code](layers/scan.md#dcrcd-b01--a-logs-rows-whose-first-cell-is-a-code-are-records-with-the-status-in-the-projects-words-the-successor-of-a-superseded-one-and-why-one-is-realised-by-no-code) `DCRCD-B01`

- [A document whose title names a code is one record, its status and successor read from its text](layers/scan.md#dcrcd-b02--a-document-whose-title-names-a-code-is-one-record-its-status-and-successor-read-from-its-text) `DCRCD-B02`

- [The record codes a file names are its citations; a record file's own codes are not](layers/scan.md#dcrcd-b03--the-record-codes-a-file-names-are-its-citations-a-record-files-own-codes-are-not) `DCRCD-B03`

- [A layer that names its columns reads each field under its header](layers/scan.md#dcrcd-b04--a-layer-that-names-its-columns-reads-each-field-under-its-header) `DCRCD-B04`

- [Each kind of record has its own canonical statuses](layers/scan.md#dcrcd-b05--each-kind-of-record-has-its-own-canonical-statuses) `DCRCD-B05`

- [A nested region closes before the outer one](layers/scan.md#srrgs-b01--a-nested-region-closes-before-the-outer-one) `SRRGS-B01`

- [A deeply indented one-line region does not swallow the file](layers/scan.md#srrgs-b02--a-deeply-indented-one-line-region-does-not-swallow-the-file) `SRRGS-B02`

- [The region revision ignores changes outside it](layers/scan.md#srrgs-b03--the-region-revision-ignores-changes-outside-it) `SRRGS-B03`

- [A swapped close does not cascade into the following regions](layers/scan.md#srrgs-b04--a-swapped-close-does-not-cascade-into-the-following-regions) `SRRGS-B04`

- [A close without a code closes the open region](layers/scan.md#srrgs-b05--a-close-without-a-code-closes-the-open-region) `SRRGS-B05`

- [A file without regions has no defect](layers/scan.md#srrgs-b06--a-file-without-regions-has-no-defect) `SRRGS-B06`

- [Composition resolves relative to the script's directory](layers/scan.md#srrgs-b07--composition-resolves-relative-to-the-scripts-directory) `SRRGS-B07`

- [Duplicates and self-references are not dependencies](layers/scan.md#srrgs-b08--duplicates-and-self-references-are-not-dependencies) `SRRGS-B08`

- [A script with no composition has no dependency](layers/scan.md#srrgs-b09--a-script-with-no-composition-has-no-dependency) `SRRGS-B09`

- [One pairing defect is reported once](layers/scan.md#srrgs-i01--one-pairing-defect-is-reported-once) `SRRGS-I01`

- [Composition comes only from declared paths](layers/scan.md#srrgs-x01--composition-comes-only-from-declared-paths) `SRRGS-X01`

- [A region never closed is reported](layers/scan.md#srrgs-e01--a-region-never-closed-is-reported) `SRRGS-E01`

- [A close with no open region is reported](layers/scan.md#srrgs-e02--a-close-with-no-open-region-is-reported) `SRRGS-E02`

- [A close naming another code is reported](layers/scan.md#srrgs-e03--a-close-naming-another-code-is-reported) `SRRGS-E03`

- [Only files in a declared layer enter the scan](layers/scan.md#rpscr-b01--only-files-in-a-declared-layer-enter-the-scan) `RPSCR-B01`

- [What the ignore set excludes is not scanned](layers/scan.md#rpscr-b02--what-the-ignore-set-excludes-is-not-scanned) `RPSCR-B02`

- [A nested checkout is not scanned](layers/scan.md#rpscr-b03--a-nested-checkout-is-not-scanned) `RPSCR-B03`

- [A progress companion stays out of the map](layers/scan.md#rpscr-b04--a-progress-companion-stays-out-of-the-map) `RPSCR-B04`

- [An upstream workflow carries no codes](layers/scan.md#rpscr-b05--an-upstream-workflow-carries-no-codes) `RPSCR-B05`

- [The revision ignores line endings but not content](layers/scan.md#rpscr-b06--the-revision-ignores-line-endings-but-not-content) `RPSCR-B06`

- [Priority, then pattern length, then layer name decide the layer](layers/scan.md#rpscr-b07--priority-then-pattern-length-then-layer-name-decide-the-layer) `RPSCR-B07`

- [An exclusion removes a path from its layer](layers/scan.md#rpscr-b08--an-exclusion-removes-a-path-from-its-layer) `RPSCR-B08`

- [A Windows path is classified like its slash form](layers/scan.md#rpscr-b09--a-windows-path-is-classified-like-its-slash-form) `RPSCR-B09`

- [A heuristic decision is reported as an ambiguity, a declared priority is not](layers/scan.md#rpscr-b10--a-heuristic-decision-is-reported-as-an-ambiguity-a-declared-priority-is-not) `RPSCR-B10`

- [The unit's layer comes from the header before the path](layers/scan.md#rpscr-b11--the-units-layer-comes-from-the-header-before-the-path) `RPSCR-B11`

- [Codes cited in comments are not owned, and each code is listed once](layers/scan.md#rpscr-b12--codes-cited-in-comments-are-not-owned-and-each-code-is-listed-once) `RPSCR-B12`

- [The project's rule letters are recognised](layers/scan.md#rpscr-b13--the-projects-rule-letters-are-recognised) `RPSCR-B13`

- [The declared identity and the annotations are recorded](layers/scan.md#rpscr-b14--the-declared-identity-and-the-annotations-are-recorded) `RPSCR-B14`

- [The parent is read only inside the header](layers/scan.md#rpscr-b15--the-parent-is-read-only-inside-the-header) `RPSCR-B15`

- [Needs are plan paths for a plan and phase codes for a spec](layers/scan.md#rpscr-b16--needs-are-plan-paths-for-a-plan-and-phase-codes-for-a-spec) `RPSCR-B16`

- [Only a plan revises](layers/scan.md#rpscr-b17--only-a-plan-revises) `RPSCR-B17`

- [A non-spec file declares dependencies in its header](layers/scan.md#rpscr-b18--a-non-spec-file-declares-dependencies-in-its-header) `RPSCR-B18`

- [A YAML test script depends on the scripts it composes](layers/scan.md#rpscr-b19--a-yaml-test-script-depends-on-the-scripts-it-composes) `RPSCR-B19`

- [A spec's dependency table is read in any catalogue language](layers/scan.md#rpscr-b20--a-specs-dependency-table-is-read-in-any-catalogue-language) `RPSCR-B20`

- [A row with a malformed code is not a dependency](layers/scan.md#rpscr-b21--a-row-with-a-malformed-code-is-not-a-dependency) `RPSCR-B21`

- [The method keeps its backticks](layers/scan.md#rpscr-b22--the-method-keeps-its-backticks) `RPSCR-B22`

- [A declared file resolves through the src fallbacks](layers/scan.md#rpscr-b23--a-declared-file-resolves-through-the-src-fallbacks) `RPSCR-B23`

- [A realizes tag pairs with its rule in the three rule forms](layers/scan.md#rpscr-b24--a-realizes-tag-pairs-with-its-rule-in-the-three-rule-forms) `RPSCR-B24`

- [A tag after a blank line has no owning rule](layers/scan.md#rpscr-b25--a-tag-after-a-blank-line-has-no-owning-rule) `RPSCR-B25`

- [Only a spec declares rule tags](layers/scan.md#rpscr-b26--only-a-spec-declares-rule-tags) `RPSCR-B26`

- [A repeated pair is recorded once](layers/scan.md#rpscr-b27--a-repeated-pair-is-recorded-once) `RPSCR-B27`

- [A gated-by tag names only a flag scenario](layers/scan.md#rpscr-b28--a-gated-by-tag-names-only-a-flag-scenario) `RPSCR-B28`

- [A plan seeds only concrete spec and doctrine paths](layers/scan.md#rpscr-b29--a-plan-seeds-only-concrete-spec-and-doctrine-paths) `RPSCR-B29`

- [Header keys are read only inside the header](layers/scan.md#rpscr-b30--header-keys-are-read-only-inside-the-header) `RPSCR-B30`

- [The classification is stable across runs](layers/scan.md#rpscr-i01--the-classification-is-stable-across-runs) `RPSCR-I01`

- [A guide's dependencies table is not a dependency](layers/scan.md#rpscr-x01--a-guides-dependencies-table-is-not-a-dependency) `RPSCR-X01`

- [A spec does not read a dep header line](layers/scan.md#rpscr-x02--a-spec-does-not-read-a-dep-header-line) `RPSCR-X02`

- [A root that cannot be walked returns the error](layers/scan.md#rpscr-e01--a-root-that-cannot-be-walked-returns-the-error) `RPSCR-E01`

- [A layer file that cannot be read fails the walk](layers/scan.md#rpscr-e02--a-layer-file-that-cannot-be-read-fails-the-walk) `RPSCR-E02`

- [Rule tags follow the declared code length](layers/scan.md#rpscr-b31--rule-tags-follow-the-declared-code-length) `RPSCR-B31`

- [A file in its layer's support list is marked as support](layers/scan.md#rpscr-b32--a-file-in-its-layers-support-list-is-marked-as-support) `RPSCR-B32`

- [Only the given files are read, as the walk reads them](layers/scan.md#rpscr-b33--only-the-given-files-are-read-as-the-walk-reads-them) `RPSCR-B33`

- [The staged walk reads the index, not the tree](layers/scan.md#rpscr-b34--the-staged-walk-reads-the-index-not-the-tree) `RPSCR-B34`

- [The index reader reads what the commit records](layers/scan.md#rpscr-b35--the-index-reader-reads-what-the-commit-records) `RPSCR-B35`

- [The governed files where the tree and the index part](layers/scan.md#rpscr-b36--the-governed-files-where-the-tree-and-the-index-part) `RPSCR-B36`

- [The index reader confronts the tree at each read](layers/scan.md#rpscr-b37--the-index-reader-confronts-the-tree-at-each-read) `RPSCR-B37`

- [A rule is defined in any of the three forms](layers/scan.md#rpscr-b38--a-rule-is-defined-in-any-of-the-three-forms) `RPSCR-B38`

- [A spec's Parts Used names its components](layers/scan.md#rpscr-b39--a-specs-parts-used-names-its-components) `RPSCR-B39`

- [The header's ref names the units the file realizes](layers/scan.md#rpscr-b40--the-headers-ref-names-the-units-the-file-realizes) `RPSCR-B40`

- [The @dep and @no-dep flags of import lines are read, with the symbols each import brings](layers/scan.md#rpscr-b41--the-dep-and-no-dep-flags-of-import-lines-are-read-with-the-symbols-each-import-brings) `RPSCR-B41`

- [Each @used-by flag is read with the symbol declared below it](layers/scan.md#rpscr-b42--each-used-by-flag-is-read-with-the-symbol-declared-below-it) `RPSCR-B42`

- [Each @navigates and @no-nav flag is read with its screens, its rule and its call's line](layers/scan.md#rpscr-b43--each-navigates-and-no-nav-flag-is-read-with-its-screens-its-rule-and-its-calls-line) `RPSCR-B43`

- [A spec's Out rows are read by rule, each with a revision of the row alone](layers/scan.md#rpscr-b44--a-specs-out-rows-are-read-by-rule-each-with-a-revision-of-the-row-alone) `RPSCR-B44`

- [A spec's Dependencies table is no dependency of the map](layers/scan.md#rpscr-b45--a-specs-dependencies-table-is-no-dependency-of-the-map) `RPSCR-B45`

- [A kinded dependency is read with its kind and name](layers/scan.md#rpscr-b46--a-kinded-dependency-is-read-with-its-kind-and-name) `RPSCR-B46`

- [A dormant navigation flag is read with its reason](layers/scan.md#rpscr-b47--a-dormant-navigation-flag-is-read-with-its-reason) `RPSCR-B47`

- [A spec's evidence leaves out its header, navigation, history and spacing](layers/scan.md#rpscr-b48--a-specs-evidence-leaves-out-its-header-navigation-history-and-spacing) `RPSCR-B48`

- [A file's evidence leaves out its header and the chain's flags, and its line revision keeps the lines](layers/scan.md#rpscr-b49--a-files-evidence-leaves-out-its-header-and-the-chains-flags-and-its-line-revision-keeps-the-lines) `RPSCR-B49`

- [A type dependency is an import of types](layers/scan.md#rpscr-b50--a-type-dependency-is-an-import-of-types) `RPSCR-B50`

- [The project's sections with no side effect are left out of the evidence](layers/scan.md#rpscr-b51--the-projects-sections-with-no-side-effect-are-left-out-of-the-evidence) `RPSCR-B51`

- [A line that is only a comment is no evidence](layers/scan.md#rpscr-b52--a-line-that-is-only-a-comment-is-no-evidence) `RPSCR-B52`

- [A frozen header is read with its value](layers/scan.md#rpscr-b53--a-frozen-header-is-read-with-its-value) `RPSCR-B53`

- [Frozen rules are read from their lines and from frozen headings](layers/scan.md#rpscr-b54--frozen-rules-are-read-from-their-lines-and-from-frozen-headings) `RPSCR-B54`

- [A doctrine's freeze entries are read with their reasons](layers/scan.md#rpscr-b55--a-doctrines-freeze-entries-are-read-with-their-reasons) `RPSCR-B55`

- [The chain's flags are read in an OCaml comment](layers/scan.md#rpscr-b56--the-chains-flags-are-read-in-an-ocaml-comment) `RPSCR-B56`

- [An identifier the chain reads may hold letters of any script](layers/scan.md#rpscr-b57--an-identifier-the-chain-reads-may-hold-letters-of-any-script) `RPSCR-B57`

- [A test file's doubles are what mock_detect captures, outside the comments](layers/scan.md#rpscr-b58--a-test-files-doubles-are-what-mock-detect-captures-outside-the-comments) `RPSCR-B58`

- [A guide governs: reads from a URL enters the scan, by its URL, revised by its content](layers/scan.md#rpscr-b59--a-guide-governs-reads-from-a-url-enters-the-scan-by-its-url-revised-by-its-content) `RPSCR-B59`

- [A header's writes and reads are the data the file persists and consumes](layers/scan.md#rpscr-b60--a-headers-writes-and-reads-are-the-data-the-file-persists-and-consumes) `RPSCR-B60`

- [A block comment inside a line of code leaves the evidence as if never written](layers/scan.md#rpscr-b61--a-block-comment-inside-a-line-of-code-leaves-the-evidence-as-if-never-written) `RPSCR-B61`

- [The commit reader reads what a commit holds](layers/scan.md#rpscr-b62--the-commit-reader-reads-what-a-commit-holds) `RPSCR-B62`

- [A guide URL that answers nothing fails the walk](layers/scan.md#rpscr-e03--a-guide-url-that-answers-nothing-fails-the-walk) `RPSCR-E03`

- [The evidence lists the lines it reads and the coverage directives](layers/scan.md#rpscr-b63--the-evidence-lists-the-lines-it-reads-and-the-coverage-directives) `RPSCR-B63`

- [A header's caches is the data the file keeps a copy of](layers/scan.md#rpscr-b64--a-headers-caches-is-the-data-the-file-keeps-a-copy-of) `RPSCR-B64`

- [A line outside the rules that cites the spec's own rules moves their revisions, not the rest](layers/scan.md#rpscr-b65--a-line-outside-the-rules-that-cites-the-specs-own-rules-moves-their-revisions-not-the-rest) `RPSCR-B65`

- [A test file's doubles include the modules its member doubles' bindings come from](layers/scan.md#rpscr-b66--a-test-files-doubles-include-the-modules-its-member-doubles-bindings-come-from) `RPSCR-B66`

- [A mentions flag cites its paragraph, and the header the whole file](layers/scan.md#rpscr-b67--a-mentions-flag-cites-its-paragraph-and-the-header-the-whole-file) `RPSCR-B67`

- [A mention's place moves only with its paragraph](layers/scan.md#rpscr-b68--a-mentions-place-moves-only-with-its-paragraph) `RPSCR-B68`

- [A mention is no citation of the rule](layers/scan.md#rpscr-b69--a-mention-is-no-citation-of-the-rule) `RPSCR-B69`

- [Only a marked workflow is owned upstream](layers/scan.md#upowp-b01--only-a-marked-workflow-is-owned-upstream) `UPOWP-B01`

- [A Windows path under the workflow directory is recognised](layers/scan.md#upowp-b02--a-windows-path-under-the-workflow-directory-is-recognised) `UPOWP-B02`

- [The shared-code flag and prose do not open a header](layers/scan.md#upowp-b03--the-shared-code-flag-and-prose-do-not-open-a-header) `UPOWP-B03`

- [An HTML or block-comment header ends with its comment](layers/scan.md#upowp-b04--an-html-or-block-comment-header-ends-with-its-comment) `UPOWP-B04`

- [A line-comment header ends at the first line that is not a comment](layers/scan.md#upowp-b05--a-line-comment-header-ends-at-the-first-line-that-is-not-a-comment) `UPOWP-B05`

- [A header comment that never closes runs to the end of the file](layers/scan.md#upowp-b06--a-header-comment-that-never-closes-runs-to-the-end-of-the-file) `UPOWP-B06`

- [Nothing after the header's comment belongs to it](layers/scan.md#upowp-i01--nothing-after-the-headers-comment-belongs-to-it) `UPOWP-I01`

- [Only the marker and the directory decide ownership](layers/scan.md#upowp-x01--only-the-marker-and-the-directory-decide-ownership) `UPOWP-X01`

- [Only a header at the top is the header, unless it says why it stands lower](layers/scan.md#upowp-b07--only-a-header-at-the-top-is-the-header-unless-it-says-why-it-stands-lower) `UPOWP-B07`

- [Only a comment whose first word is @anchors opens the header](layers/scan.md#upowp-b08--only-a-comment-whose-first-word-is-anchors-opens-the-header) `UPOWP-B08`

- [An OCaml or dune header is read](layers/scan.md#upowp-b09--an-ocaml-or-dune-header-is-read) `UPOWP-B09`

## spec

- [The distance says each side's commits and the files their merge would conflict in](layers/spec.md#brdsb-b01--the-distance-says-each-sides-commits-and-the-files-their-merge-would-conflict-in) `BRDSB-B01`

- [When the conflicts cannot be told, the distance says why](layers/spec.md#brdsb-b02--when-the-conflicts-cannot-be-told-the-distance-says-why) `BRDSB-B02`

- [A stage's branch is measured against the branches the propagation ties it to](layers/spec.md#brdsb-b03--a-stages-branch-is-measured-against-the-branches-the-propagation-ties-it-to) `BRDSB-B03`

- [The stage's report says the distance, and goes to the step summary](layers/spec.md#brdsb-b04--the-stages-report-says-the-distance-and-goes-to-the-step-summary) `BRDSB-B04`

- [A stage's can-run reports its branch's distance](layers/spec.md#brdsb-b05--a-stages-can-run-reports-its-branchs-distance) `BRDSB-B05`

- [The merge in memory runs outside the work tree](layers/spec.md#brdsb-b06--the-merge-in-memory-runs-outside-the-work-tree) `BRDSB-B06`

- [Each pair says what the destination lacks, since when, and whether it is overdue](layers/spec.md#brprb-b01--each-pair-says-what-the-destination-lacks-since-when-and-whether-it-is-overdue) `BRPRB-B01`

- [A branch the copy does not have leaves its pair unconfronted](layers/spec.md#brprb-b02--a-branch-the-copy-does-not-have-leaves-its-pair-unconfronted) `BRPRB-B02`

- [Overdue work that does not hold the source is refused, saying what to do](layers/spec.md#brprb-b03--overdue-work-that-does-not-hold-the-source-is-refused-saying-what-to-do) `BRPRB-B03`

- [Work that holds the source passes](layers/spec.md#brprb-b04--work-that-holds-the-source-passes) `BRPRB-B04`

- [Within the window the missing commits inform](layers/spec.md#brprb-b05--within-the-window-the-missing-commits-inform) `BRPRB-B05`

- [The pre-push confronts each commit pushed, and a deletion pushes nothing](layers/spec.md#brprb-b06--the-pre-push-confronts-each-commit-pushed-and-a-deletion-pushes-nothing) `BRPRB-B06`

- [A pull request is confronted with what its merge will hold](layers/spec.md#brprb-b07--a-pull-request-is-confronted-with-what-its-merge-will-hold) `BRPRB-B07`

- [The report for a person says each pair's state](layers/spec.md#brprb-b08--the-report-for-a-person-says-each-pairs-state) `BRPRB-B08`

- [The pre-push hook hands the refs to the propagation step](layers/spec.md#brprb-b09--the-pre-push-hook-hands-the-refs-to-the-propagation-step) `BRPRB-B09`

- [With --conflicts each pair says the files its merge would conflict in](layers/spec.md#brprb-b10--with---conflicts-each-pair-says-the-files-its-merge-would-conflict-in) `BRPRB-B10`

- [An entry in mode warn informs whatever the wait, and never refuses](layers/spec.md#brprb-b11--an-entry-in-mode-warn-informs-whatever-the-wait-and-never-refuses) `BRPRB-B11`

- [A pattern names the branches it matches, carried by their commits or by their content](layers/spec.md#brprb-b12--a-pattern-names-the-branches-it-matches-carried-by-their-commits-or-by-their-content) `BRPRB-B12`

- [The pairs not come back are one line each, said by check and the doctor](layers/spec.md#brprb-b13--the-pairs-not-come-back-are-one-line-each-said-by-check-and-the-doctor) `BRPRB-B13`

- [A pattern fetches the branches under it and prunes the ones the remote deleted](layers/spec.md#brprb-b14--a-pattern-fetches-the-branches-under-it-and-prunes-the-ones-the-remote-deleted) `BRPRB-B14`

- [Whether a commit carries a branch content is asked of git once per pair of commits, and kept](layers/spec.md#brprb-b15--whether-a-commit-carries-a-branch-content-is-asked-of-git-once-per-pair-of-commits-and-kept) `BRPRB-B15`

- [--dry lists each wrong code with the code that replaces it, and what no rule fixes apart, writing nothing](layers/spec.md#cdfxc-b01----dry-lists-each-wrong-code-with-the-code-that-replaces-it-and-what-no-rule-fixes-apart-writing-nothing) `CDFXC-B01`

- [Without --dry every fix is written and the map is rebuilt](layers/spec.md#cdfxc-b02--without---dry-every-fix-is-written-and-the-map-is-rebuilt) `CDFXC-B02`

- [--only fixes only what it names and --skip leaves what it names](layers/spec.md#cdfxc-b03----only-fixes-only-what-it-names-and---skip-leaves-what-it-names) `CDFXC-B03`

- [--json writes the report as anchors.codefix/v1](layers/spec.md#cdfxc-b04----json-writes-the-report-as-anchorscodefixv1) `CDFXC-B04`

- [A project whose codes all follow the rules is said so](layers/spec.md#cdfxc-b05--a-project-whose-codes-all-follow-the-rules-is-said-so) `CDFXC-B05`

- [A renamed code follows into the configuration and the tracked files the map does not govern, never into an untracked one](layers/spec.md#cdfxc-b06--a-renamed-code-follows-into-the-configuration-and-the-tracked-files-the-map-does-not-govern-never-into-an-untracked-one) `CDFXC-B06`

- [With no map the command says to build it](layers/spec.md#cdfxc-e01--with-no-map-the-command-says-to-build-it) `CDFXC-E01`

- [An applied fix keeps the proofs and the evidence](layers/spec.md#cdfxc-b07--an-applied-fix-keeps-the-proofs-and-the-evidence) `CDFXC-B07`

- [A file --skip names and the history are never written, and their mentions are listed, in --dry too](layers/spec.md#cdfxc-b08--a-file---skip-names-and-the-history-are-never-written-and-their-mentions-are-listed-in---dry-too) `CDFXC-B08`

- [The report lists the files the fix writes, in --dry too](layers/spec.md#cdfxc-b09--the-report-lists-the-files-the-fix-writes-in---dry-too) `CDFXC-B09`

- [The plan prints the section to write, numbered after the last leg](layers/spec.md#flplf-b01--the-plan-prints-the-section-to-write-numbered-after-the-last-leg) `FLPLF-B01`

- [A flow with nothing to add says so](layers/spec.md#flplf-b02--a-flow-with-nothing-to-add-says-so) `FLPLF-B02`

- [The entry defaults to the first entry route](layers/spec.md#flplf-b03--the-entry-defaults-to-the-first-entry-route) `FLPLF-B03`

- [No entry, or an unreadable doctrine, fails](layers/spec.md#flplf-e01--no-entry-or-an-unreadable-doctrine-fails) `FLPLF-E01`

- [The tree command draws a doctrine's flows](layers/spec.md#flplf-b04--the-tree-command-draws-a-doctrines-flows) `FLPLF-B04`

- [Open combinations are proposed as rows to decide](layers/spec.md#jrplj-b01--open-combinations-are-proposed-as-rows-to-decide) `JRPLJ-B01`

- [A journey with nothing open says so](layers/spec.md#jrplj-b02--a-journey-with-nothing-open-says-so) `JRPLJ-B02`

- [A document with no journey says so](layers/spec.md#jrplj-b03--a-document-with-no-journey-says-so) `JRPLJ-B03`

- [A doctrine that cannot be read fails](layers/spec.md#jrplj-e01--a-doctrine-that-cannot-be-read-fails) `JRPLJ-E01`

- [An own code the generator gives for one of the file's names passes, and any other fails naming what it gives](layers/spec.md#cdcnc-b01--an-own-code-the-generator-gives-for-one-of-the-files-names-passes-and-any-other-fails-naming-what-it-gives) `CDCNC-B01`

- [A renamed file keeps the code it was born with](layers/spec.md#cdcnc-b02--a-renamed-file-keeps-the-code-it-was-born-with) `CDCNC-B02`

- [@code-chosen with a reason waives the own code, and with none waives nothing](layers/spec.md#cdcnc-b03--code-chosen-with-a-reason-waives-the-own-code-and-with-none-waives-nothing) `CDCNC-B03`

- [A code of no declared shape is header-valid's, and a file with no header still has its sub-codes read](layers/spec.md#cdcnc-b04--a-code-of-no-declared-shape-is-header-valids-and-a-file-with-no-header-still-has-its-sub-codes-read) `CDCNC-B04`

- [A sub-code of a unit out of the grammar fails, naming it, its line and what leaves](layers/spec.md#cdcnc-b05--a-sub-code-of-a-unit-out-of-the-grammar-fails-naming-it-its-line-and-what-leaves) `CDCNC-B05`

- [A spec defining a rule under another unit's code fails, naming it and its own unit](layers/spec.md#cdcnc-b06--a-spec-defining-a-rule-under-another-units-code-fails-naming-it-and-its-own-unit) `CDCNC-B06`

- [A binary file leaves without a verdict](layers/spec.md#cdcnc-b07--a-binary-file-leaves-without-a-verdict) `CDCNC-B07`

- [The gate runs undeclared, from the catalog](layers/spec.md#cdcnc-b08--the-gate-runs-undeclared-from-the-catalog) `CDCNC-B08`

- [An own code is given the generator's code for the file now, unique, and an owner's fix is the unit's](layers/spec.md#cdcnc-b09--an-own-code-is-given-the-generators-code-for-the-file-now-unique-and-an-owners-fix-is-the-units) `CDCNC-B09`

- [A malformed sub-code is given the code it stands for](layers/spec.md#cdcnc-b10--a-malformed-sub-code-is-given-the-code-it-stands-for) `CDCNC-B10`

- [What no rule can fix is given no code, with what a person decides](layers/spec.md#cdcnc-b11--what-no-rule-can-fix-is-given-no-code-with-what-a-person-decides) `CDCNC-B11`

- [RewriteSubCodes rewrites only the tokens it is given](layers/spec.md#cdcnc-b12--rewritesubcodes-rewrites-only-the-tokens-it-is-given) `CDCNC-B12`

- [An incremental check judges only the files the change edited](layers/spec.md#cdcnc-b13--an-incremental-check-judges-only-the-files-the-change-edited) `CDCNC-B13`

- [A file anchors docs build generated is not judged](layers/spec.md#cdcnc-b14--a-file-anchors-docs-build-generated-is-not-judged) `CDCNC-B14`

- [A link's destination is not read for codes](layers/spec.md#cdcnc-b15--a-links-destination-is-not-read-for-codes) `CDCNC-B15`

- [A generic file name passes with a code of the climb, and the fix climbs too](layers/spec.md#cdcnc-b16--a-generic-file-name-passes-with-a-code-of-the-climb-and-the-fix-climbs-too) `CDCNC-B16`

- [A changed file is charged only for the codes the change wrote](layers/spec.md#cdcnc-b17--a-changed-file-is-charged-only-for-the-codes-the-change-wrote) `CDCNC-B17`

- [The codes offered are free: not another file's, and not the unit's to a file of a unit with a spec](layers/spec.md#cdcnc-b18--the-codes-offered-are-free-not-another-files-and-not-the-units-to-a-file-of-a-unit-with-a-spec) `CDCNC-B18`

- [A code in stem form conforms](layers/spec.md#cdcnc-b19--a-code-in-stem-form-conforms) `CDCNC-B19`

- [The fix gives each unit a stem of its own](layers/spec.md#cdcnc-b20--the-fix-gives-each-unit-a-stem-of-its-own) `CDCNC-B20`

- [With codes.unique_stem, a stem another unit keeps diverges and the fix rewrites it](layers/spec.md#cdcnc-b21--with-codesunique-stem-a-stem-another-unit-keeps-diverges-and-the-fix-rewrites-it) `CDCNC-B21`

- [An outcome with no answer fails, named with its provider](layers/spec.md#flotf-b01--an-outcome-with-no-answer-fails-named-with-its-provider) `FLOTF-B01`

- [Outcomes answered by name and by the provider's wildcard pass](layers/spec.md#flotf-b02--outcomes-answered-by-name-and-by-the-providers-wildcard-pass) `FLOTF-B02`

- [A wildcard with no reason answers nothing](layers/spec.md#flotf-b03--a-wildcard-with-no-reason-answers-nothing) `FLOTF-B03`

- [An answer to an outcome the provider does not declare is drift](layers/spec.md#flotf-b04--an-answer-to-an-outcome-the-provider-does-not-declare-is-drift) `FLOTF-B04`

- [A resilient failure of the provider asks no answer](layers/spec.md#flotf-b05--a-resilient-failure-of-the-provider-asks-no-answer) `FLOTF-B05`

- [The providers are the units the specified code imports](layers/spec.md#flotf-b06--the-providers-are-the-units-the-specified-code-imports) `FLOTF-B06`

- [Outside a spec, or with no map, there is no verdict](layers/spec.md#flotf-b07--outside-a-spec-or-with-no-map-there-is-no-verdict) `FLOTF-B07`

- [An answer is no cross-unit citation](layers/spec.md#flotf-b08--an-answer-is-no-cross-unit-citation) `FLOTF-B08`

- [The catalog holds the gate for specs, informative](layers/spec.md#flotf-b09--the-catalog-holds-the-gate-for-specs-informative) `FLOTF-B09`

- [A journey's section is read into dimensions and rows](layers/spec.md#jrnyo-b01--a-journeys-section-is-read-into-dimensions-and-rows) `JRNYO-B01`

- [The required combinations are the pairs, and the critical dimensions whole](layers/spec.md#jrnyo-b02--the-required-combinations-are-the-pairs-and-the-critical-dimensions-whole) `JRNYO-B02`

- [A decided row holds what it leaves free, an impossible one only what it fixes](layers/spec.md#jrnyo-b03--a-decided-row-holds-what-it-leaves-free-an-impossible-one-only-what-it-fixes) `JRNYO-B03`

- [Open combinations fail, named](layers/spec.md#jrnyo-b04--open-combinations-fail-named) `JRNYO-B04`

- [An undecided row, an undeclared value and a missing rule fail](layers/spec.md#jrnyo-b05--an-undecided-row-an-undeclared-value-and-a-missing-rule-fail) `JRNYO-B05`

- [A decided row asks a scenario tagged with its code](layers/spec.md#jrnyo-b06--a-decided-row-asks-a-scenario-tagged-with-its-code) `JRNYO-B06`

- [No journey, no verdict; no map, pending](layers/spec.md#jrnyo-b07--no-journey-no-verdict-no-map-pending) `JRNYO-B07`

- [The plan's rows leave nothing open, and avoid what is impossible](layers/spec.md#jrnyo-b08--the-plans-rows-leave-nothing-open-and-avoid-what-is-impossible) `JRNYO-B08`

- [A journey's rows realize no doctrine and use no field](layers/spec.md#jrnyo-b09--a-journeys-rows-realize-no-doctrine-and-use-no-field) `JRNYO-B09`

- [The catalog holds both gates for product doctrines](layers/spec.md#jrnyo-b10--the-catalog-holds-both-gates-for-product-doctrines) `JRNYO-B10`

- [A journey's row may be decided by a product flow's leg](layers/spec.md#jrnyo-b11--a-journeys-row-may-be-decided-by-a-product-flows-leg) `JRNYO-B11`

- [A survivor with no conclusion fails, naming its lines and the ways out](layers/spec.md#mtcnm-b01--a-survivor-with-no-conclusion-fails-naming-its-lines-and-the-ways-out) `MTCNM-B01`

- [A survivor marked equivalent is concluded](layers/spec.md#mtcnm-b02--a-survivor-marked-equivalent-is-concluded) `MTCNM-B02`

- [A survivor marked as a spec gap waits for the spec](layers/spec.md#mtcnm-b03--a-survivor-marked-as-a-spec-gap-waits-for-the-spec) `MTCNM-B03`

- [A mark with no reason concludes nothing](layers/spec.md#mtcnm-b04--a-mark-with-no-reason-concludes-nothing) `MTCNM-B04`

- [A file with no survivor passes](layers/spec.md#mtcnm-b05--a-file-with-no-survivor-passes) `MTCNM-B05`

- [What has no current run leaves without a verdict](layers/spec.md#mtcnm-b06--what-has-no-current-run-leaves-without-a-verdict) `MTCNM-B06`

- [The catalog holds the gate, informative, waiting for an ingested signal](layers/spec.md#mtcnm-b07--the-catalog-holds-the-gate-informative-waiting-for-an-ingested-signal) `MTCNM-B07`

- [The survivors are read by the current scope, not by the last run](layers/spec.md#mtcnm-b08--the-survivors-are-read-by-the-current-scope-not-by-the-last-run) `MTCNM-B08`

- [A flow's section is read into its entry, the screens aside and its legs](layers/spec.md#prfla-b01--a-flows-section-is-read-into-its-entry-the-screens-aside-and-its-legs) `PRFLA-B01`

- [A step that is no unit and a leg with no navigation fail flow-linked](layers/spec.md#prfla-b02--a-step-that-is-no-unit-and-a-leg-with-no-navigation-fail-flow-linked) `PRFLA-B02`

- [Undecided legs and missing rules fail, a rule passed through and not named diverges](layers/spec.md#prfla-b03--undecided-legs-and-missing-rules-fail-a-rule-passed-through-and-not-named-diverges) `PRFLA-B03`

- [No end, a dead end, an unreached leg and an untaken navigation fail flow-complete](layers/spec.md#prfla-b04--no-end-a-dead-end-an-unreached-leg-and-an-untaken-navigation-fail-flow-complete) `PRFLA-B04`

- [A leg with no tagged scenario fails flow-proven](layers/spec.md#prfla-b05--a-leg-with-no-tagged-scenario-fails-flow-proven) `PRFLA-B05`

- [No flow, no verdict; no map, pending](layers/spec.md#prfla-b06--no-flow-no-verdict-no-map-pending) `PRFLA-B06`

- [A leg realizes no doctrine](layers/spec.md#prfla-b07--a-leg-realizes-no-doctrine) `PRFLA-B07`

- [The catalog holds the five flow gates](layers/spec.md#prfla-b08--the-catalog-holds-the-five-flow-gates) `PRFLA-B08`

- [The plan walks the navigation from the entry and proposes the legs](layers/spec.md#prfla-b09--the-plan-walks-the-navigation-from-the-entry-and-proposes-the-legs) `PRFLA-B09`

- [A doctrine's own rule decides a leg](layers/spec.md#prfla-b10--a-doctrines-own-rule-decides-a-leg) `PRFLA-B10`

- [A leg goes on in another flow](layers/spec.md#prfla-b11--a-leg-goes-on-in-another-flow) `PRFLA-B11`

- [Every error of a step's spec is a leg out of it](layers/spec.md#prfla-b12--every-error-of-a-steps-spec-is-a-leg-out-of-it) `PRFLA-B12`

- [The plan proposes a leg for each error left open](layers/spec.md#prfla-b13--the-plan-proposes-a-leg-for-each-error-left-open) `PRFLA-B13`

- [The tree draws every way, the exceptions, the splices and the cycles](layers/spec.md#prfla-b14--the-tree-draws-every-way-the-exceptions-the-splices-and-the-cycles) `PRFLA-B14`

- [A leg back to its own step needs no navigation](layers/spec.md#prfla-b15--a-leg-back-to-its-own-step-needs-no-navigation) `PRFLA-B15`

- [A tagged leg needs a run that proved it](layers/spec.md#prfla-b16--a-tagged-leg-needs-a-run-that-proved-it) `PRFLA-B16`

- [Data written by two units with no product rule fails](layers/spec.md#shsts-b01--data-written-by-two-units-with-no-product-rule-fails) `SHSTS-B01`

- [A ruled data the unit does not realize fails](layers/spec.md#shsts-b02--a-ruled-data-the-unit-does-not-realize-fails) `SHSTS-B02`

- [What only one unit writes passes, and what is out of scope has no verdict](layers/spec.md#shsts-b03--what-only-one-unit-writes-passes-and-what-is-out-of-scope-has-no-verdict) `SHSTS-B03`

- [A copy with no rule for the item already gone fails](layers/spec.md#shsts-b04--a-copy-with-no-rule-for-the-item-already-gone-fails) `SHSTS-B04`

- [A copy decided passes, and what is out of scope has no verdict](layers/spec.md#shsts-b05--a-copy-decided-passes-and-what-is-out-of-scope-has-no-verdict) `SHSTS-B05`

- [The catalog holds both gates, informative](layers/spec.md#shsts-b06--the-catalog-holds-both-gates-informative) `SHSTS-B06`

- [A declared flow no CI runs is warned](layers/spec.md#bfebr-b01--a-declared-flow-no-ci-runs-is-warned) `BFEBR-B01`

- [A flow a CI runs, or no flow, leaves no finding](layers/spec.md#bfebr-b02--a-flow-a-ci-runs-or-no-flow-leaves-no-finding) `BFEBR-B02`

