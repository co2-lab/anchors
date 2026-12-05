// @anchors
//   code: ARTSB
//   ref: ARSPR

package scan

import (
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

const systemSpec = "<!-- @anchors\n  code: ARQSY\n  c4-level: 1-2\n  c4-element: software-system\n-->\n# Arquitetura\n\n" +
	"## Containers (nível 2)\n\n| Container | Tecnologia | Camadas | Dados que possui |\n| --- | --- | --- | --- |\n| app | React Native | screen, component | — |\n| backend | Lambda | `backend-code` | dynamodb:Credits, s3:uploads |\n\n" +
	"## Componentes\n\n| Container | Componente | Spec |\n| --- | --- | --- |\n| backend | créditos | GCRSC |\n\n" +
	"## Relações\n\n| De | Para | Protocolo | Operação |\n| --- | --- | --- | --- |\n| app | backend | HTTPS | getCredits, postCredits |\n"

func TestExtractArchitecture(t *testing.T) {
	cs := &config.Comments{Block: []config.Delims{{Open: "<!--", Close: "-->"}}}
	t.Run("ARSPR-B01: An architecture spec's header gives its C4 level, element and details, and its tables its containers, components and relationships, in English or Portuguese", func(t *testing.T) {
		a := extractArchitecture([]byte(systemSpec), cs, &config.Config{})
		if a == nil || a.Level != "1-2" || a.Element != "software-system" {
			t.Fatalf("%+v", a)
		}
		if len(a.Containers) != 2 || a.Containers[1].Name != "backend" || len(a.Containers[1].Layers) != 1 || a.Containers[1].Layers[0] != "backend-code" || len(a.Containers[1].Data) != 2 || len(a.Containers[0].Data) != 0 {
			t.Errorf("containers, their layers and their data, a dash for none: %+v", a.Containers)
		}
		if len(a.Components) != 1 || a.Components[0].Name != "créditos" || a.Components[0].Container != "backend" || a.Components[0].Spec != "GCRSC" {
			t.Errorf("components: %+v", a.Components)
		}
		if len(a.Relations) != 1 || a.Relations[0].Protocol != "HTTPS" || a.Relations[0].Operation != "getCredits, postCredits" {
			t.Errorf("relationships: %+v", a.Relations)
		}
		child := extractArchitecture([]byte("<!-- @anchors\n  code: ARQBK\n  parent: ARQSY\n  c4-level: 3\n  c4-element: container\n  details: backend\n-->\n# Backend\n"), cs, &config.Config{})
		if child == nil || child.Details != "backend" || child.Element != "container" {
			t.Errorf("a child's details: %+v", child)
		}
	})
	t.Run("ARSPR-B02: A spec whose header declares no c4-level is no architecture spec", func(t *testing.T) {
		if a := extractArchitecture([]byte("<!-- @anchors\n  code: LOGIN\n-->\n# Login\n\n## Containers\n\n| Container |\n| --- |\n| x |\n"), cs, &config.Config{}); a != nil {
			t.Errorf("%+v", a)
		}
	})
}
