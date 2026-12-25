// @anchors
//   code: RDTRT
//   ref: RTDCL

package gate

import (
	"github.com/co2-lab/anchors/internal/config"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
)

func TestRouteDeclared(t *testing.T) {
	t.Run("RTDCL-B01: An artifact that is not a screen leaves without a verdict, and says why", func(t *testing.T) {})
	t.Run("RTDCL-B02: a screen with no named route fails", func(t *testing.T) {})
	t.Run("RTDCL-B03: a navigation row carrying a generic term fails", func(t *testing.T) {})
	t.Run("RTDCL-B04: a screen with a named route and concrete neighbours passes", func(t *testing.T) {})
	t.Run("RTDCL-B05: route and navigation are recognised in either declared language", func(t *testing.T) {})
	screen := func(body string) string {
		return "<!-- @anchors\n  code: HOMEX\n  layer: screen\n-->\n" + body
	}
	cases := []struct {
		name    string
		content string
		want    Verdict
	}{
		{
			"RTDCL-B04: screen with route and concrete navigation",
			screen("> **Rota**: `Home`\n\n### Entrada\n| Origem | Tela |\n| --- | --- |\n| MainTabs | HomeScreen |\n"),
			Pass,
		},
		{
			"RTDCL-B02: screen with no route",
			screen("## Visão Geral\nsem linha de rota\n"),
			Fail,
		},
		{
			"RTDCL-B03: screen with route but generic navigation",
			screen("> **Rota**: `Home`\n\n### Saída\n| Destino | Tela |\n| --- | --- |\n| botão | Próxima tela |\n"),
			Fail,
		},
		{
			// Every navigation section is confronted, not only the first: a clean entry
			// table does not vouch for the exit table further down.
			"RTDCL-B03: generic term in a later navigation section",
			screen("> **Rota**: `Home`\n\n### Entrada\n| Origem | Tela |\n| --- | --- |\n| MainTabs | HomeScreen |\n\n### Notas\ntexto\n\n### Saída\n| Destino | Tela |\n| --- | --- |\n| botão | Próxima tela |\n"),
			Fail,
		},
		{
			// ADJACENT sections: the exit table right after the entry table is read too.
			// One regex ending at `\n###` consumed the next heading and skipped it.
			"RTDCL-B03: generic term in the navigation section right after another",
			screen("> **Rota**: `Home`\n\n### Entrada\n| Origem | Tela |\n| --- | --- |\n| MainTabs | HomeScreen |\n### Saída\n| Destino | Tela |\n| --- | --- |\n| botão | Próxima tela |\n"),
			Fail,
		},
		{
			// A heading that only STARTS with In/Out is not a navigation section.
			"RTDCL-B03: a section named Integração is not navigation",
			screen("> **Rota**: `Home`\n\n### Integração\n| Destino | Tela |\n| --- | --- |\n| botão | Próxima tela |\n"),
			Pass,
		},
		{
			"hook is skipped (Skip)",
			"<!-- @anchors\n  layer: hook\n-->\n## useAuth\nsem rota, tudo bem\n",
			Skip,
		},
		{
			"business-logic is skipped (Skip)",
			"<!-- @anchors\n  layer: business-logic\n-->\n### FOO-B01\n",
			Skip,
		},
		{
			"RTDCL-B05: English screen with route and concrete navigation",
			screen("> **Route**: `Home`\n\n### In\n| Origin | Screen |\n| --- | --- |\n| MainTabs | HomeScreen |\n"),
			Pass,
		},
		{
			"RTDCL-B05: English screen with route but generic navigation",
			screen("> **Route**: `Home`\n\n### Out\n| Target | Screen |\n| --- | --- |\n| button | Next screen |\n"),
			Fail,
		},
	}
	for _, c := range cases {
		got, _ := checkRouteDeclared(c.content, mapx.Node{})
		if got != c.want {
			t.Errorf("%s: checkRouteDeclared = %v, quer %v", c.name, got, c.want)
		}
	}
}

// RTDCL-I01: the header's declared layer is the source of truth of identity; the node's
// tags are only the fallback. The header is what the author wrote on purpose.
func TestLayerOf_headerWinsOverTags(t *testing.T) {
	t.Run("RTDCL-I01: the header's declared layer wins over the node's tags", func(t *testing.T) {})
	content := "<!-- @anchors\n  layer: screen\n-->\n"
	if got := layerOf(mapx.Node{Tags: []string{"hook"}}, content); got != "screen" {
		t.Errorf("layerOf = %q, quer screen (header manda)", got)
	}
	// header omisso → cai nas tags do nó
	if got := layerOf(mapx.Node{Tags: []string{"screen"}}, "sem header\n"); got != "screen" {
		t.Errorf("layerOf (fallback tag) = %q, quer screen", got)
	}
}

// RTDCL-I02: only TABLE ROWS of the navigation sections declare edges. A sentence
// mentioning a generic destination is the author writing, not an edge being declared —
// accusing it would charge prose for the shape of a table.
func TestRouteDeclared_I02_genericTermInProseIsNotAccused(t *testing.T) {
	t.Run("RTDCL-I02: a generic term in prose is not accused", func(t *testing.T) {})
	content := "<!-- @anchors\n  code: HOMEX\n  layer: screen\n-->\n" +
		"> **Route**: `Home`\n\n### Out\n" +
		"The user reaches the next screen from here, once the form is valid.\n\n" +
		"| Target | Screen |\n| --- | --- |\n| button | DetailScreen |\n"
	if v, msg := checkRouteDeclared(content, mapx.Node{}); v != Pass {
		t.Errorf("a generic term in prose must not be accused; got %v (%s)", v, msg)
	}
}

// RTDCL-X01: no layer other than `screen` is charged for a route. This was the legacy
// validator's vice — it knew only screen and component, so every non-component was
// treated as a screen and every unit that legitimately has no route was accused.
func TestRouteDeclared_X01_onlyScreenIsCharged(t *testing.T) {
	t.Run("RTDCL-X01: no layer other than screen is charged for a route", func(t *testing.T) {})
	for _, layer := range []string{"hook", "business-logic", "store", "dao", "component", "gate"} {
		content := "<!-- @anchors\n  layer: " + layer + "\n-->\n## no route here, on purpose\n"
		v, msg := checkRouteDeclared(content, mapx.Node{})
		if v != Skip {
			t.Errorf("layer %q: expected Skip, got %v (%s)", layer, v, msg)
		}
		if msg == "" {
			t.Errorf("layer %q: the Skip must state its reason", layer)
		}
	}
}

// RTDCL-X02: the ruler is the spec's INTERNAL coherence — a route is named and the
// neighbours are concrete. Confronting that name against the real routing table is a
// different confrontation, over a different artifact.
func TestRouteDeclared_X02_routeIsNotConfrontedAgainstRouter(t *testing.T) {
	t.Run("RTDCL-X02: the declared route is not confronted against the real router", func(t *testing.T) {})
	content := "<!-- @anchors\n  code: HOMEX\n  layer: screen\n-->\n" +
		"> **Route**: `ARouteNoRouterDefines`\n\n### In\n| Origin | Screen |\n| --- | --- |\n| MainTabs | HomeScreen |\n"
	if v, msg := checkRouteDeclared(content, mapx.Node{}); v != Pass {
		t.Errorf("the gate must not confront the route against the router; got %v (%s)", v, msg)
	}
}

// Reported from a project: PlanLimitScreen's Saída named each origin of its goBack, and the rule
// "devolve à tela de origem" in the `## Ações Permitidas` after it failed the screen.
func TestRouteDeclared_sectionEndsAtAnyHeading(t *testing.T) {
	t.Run("RTDCL-B06: A navigation section ends at any heading", func(t *testing.T) {})
	screen := "<!-- @anchors\n  code: PLIMP\n  layer: screen\n-->\n# PlanLimitScreen\n\n> **Rota**: `PlanLimit`\n\n## Navegação\n\n### Saída\n\n" +
		"| Regra | Destino | Ação |\n| --- | --- | --- |\n| `PLIMP-A02` | BudgetsScreen | Voltar (`goBack` à origem) |\n| `PLIMP-A02` | GoalsScreen | Voltar (`goBack` à origem) |\n\n" +
		"## Ações Permitidas\n\n| Ação | Descrição |\n| --- | --- |\n| `PLIMP-A02` | Voltar: fecha o bloqueio e devolve à tela de origem. |\n"
	if v, d := checkRouteDeclared(screen, mapx.Node{}); v != Pass {
		t.Errorf("the actions after the navigation are not navigation: %v %s", v, d)
	}
	generic := strings.Replace(screen, "| `PLIMP-A02` | GoalsScreen |", "| `PLIMP-A02` | Tela de planos |", 1)
	if v, d := checkRouteDeclared(generic, mapx.Node{}); v != Fail || !strings.Contains(d, "Tela de") || !strings.Contains(d, "Tela de planos") {
		t.Errorf("a generic term in navigation fails, named with its row: %v %s", v, d)
	}
}

func TestRouteDeclared_screenLayerByTag(t *testing.T) {
	t.Run("RTDCL-B07: A spec whose header names a layer tagged screen is a screen", func(t *testing.T) {})
	prev := screenLayers
	t.Cleanup(func() { screenLayers = prev })
	screenLayers = (&config.Config{Layers: map[string]config.Layer{
		"mobile-screen": {Kind: "code", Tags: []string{"code", "mobile", "screen"}},
		"mobile-hook":   {Kind: "code", Tags: []string{"code", "mobile"}},
	}}).ScreenLayers()
	spec := func(layer string) string {
		return "<!-- @anchors\n  code: WLCME\n  layer: " + layer + "\n-->\n# Welcome\n"
	}
	if v, _ := checkRouteDeclared(spec("mobile-screen"), mapx.Node{}); v != Fail {
		t.Errorf("a screen by its layer's tag is asked its route: %v", v)
	}
	if v, _ := checkRouteDeclared(spec("mobile-hook"), mapx.Node{}); v != Skip {
		t.Errorf("a layer without the tag is no screen: %v", v)
	}
	if v, _ := checkRouteDeclared(spec("screen"), mapx.Node{}); v != Fail {
		t.Errorf("the layer named screen stays a screen: %v", v)
	}
}
