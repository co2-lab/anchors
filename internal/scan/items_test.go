// @anchors
//   code: ITTST
//   ref: ARITR

package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

const contract = `openapi: 3.1.0
paths:
  /credits:
    get:
      operationId: getCredits
      x-anchors-code: CRDTS
      x-anchors-version: 1.1.0
    post:
      summary: no operationId
components:
  schemas:
    Credits:
      x-anchors-code: CRDTS
      x-anchors-version: 1.0.0
      properties: { balance: { type: number } }
`

var contractLayer = config.Layer{Kind: "contract", Items: []config.ItemSelector{
	{Kind: "operation", Select: "paths.*.*", Name: "operationId", Code: "x-anchors-code", Version: "x-anchors-version"},
	{Kind: "schema", Select: "components.schemas.*", Name: "$key", Code: "x-anchors-code", Version: "x-anchors-version", Fields: "properties"},
}}

func TestItemsOf_selectors(t *testing.T) {
	t.Run("ARITR-B01: The layer's selectors find the artifact's items, each named, with its code, version and a revision of its own content", func(t *testing.T) {})
	items, why := itemsOf(t.TempDir(), "api.openapi.yaml", []byte(contract), contractLayer)
	if why != "" || len(items) != 3 {
		t.Fatalf("%q %+v", why, items)
	}
	op, sc := items["operation:getCredits"], items["schema:Credits"]
	if op.Code != "CRDTS" || op.Version != "1.1.0" || sc.Code != "CRDTS" || sc.Version != "1.0.0" || op.Rev == "" || sc.Rev == op.Rev {
		t.Errorf("named by its field or its key, with code, version and revision: %+v %+v", op, sc)
	}
	bumped, _ := itemsOf(t.TempDir(), "api.openapi.yaml", []byte(strings.Replace(contract, "x-anchors-version: 1.0.0", "x-anchors-version: 2.0.0", 1)), contractLayer)
	if bumped["schema:Credits"].Payload != sc.Payload || bumped["schema:Credits"].Rev == sc.Rev || sc.Payload == "" {
		t.Errorf("a version bump moves the revision, not the payload: %+v %+v", sc, bumped["schema:Credits"])
	}
	if strings.Join(sc.Fields, ",") != "balance" || op.Fields != nil {
		t.Errorf("the schema's fields are the keys of its properties: %+v", sc)
	}
	if _, ok := items["operation:post"]; !ok {
		t.Errorf("an item with no name field is named by its key: %+v", items)
	}
	changed, _ := itemsOf(t.TempDir(), "api.openapi.yaml", []byte(strings.Replace(contract, "type: number", "type: string", 1)), contractLayer)
	if changed["schema:Credits"].Rev == sc.Rev || changed["operation:getCredits"].Rev != op.Rev {
		t.Errorf("an item's revision moves with its own content alone: %+v", changed)
	}
}

func TestItemsOf_converter(t *testing.T) {
	t.Run("ARITR-B02: A layer's converter turns the file into JSON, read on stdin with the path as $1, and what it printed is kept for the same content", func(t *testing.T) {})
	root := t.TempDir()
	l := config.Layer{Kind: "schema", Converter: `cat >/dev/null; echo run >> runs.txt; echo '{"tables":[{"name":"'"$1"'"}]}'`, Items: []config.ItemSelector{{Kind: "table", Select: "tables.*", Name: "name"}}}
	for range 2 {
		items, why := itemsOf(root, "db/a.dbml", []byte("Table a {}\n"), l)
		if why != "" || len(items) != 1 {
			t.Fatalf("%q %+v", why, items)
		}
		if _, ok := items["table:db/a.dbml"]; !ok {
			t.Errorf("the converter reads the path as $1: %+v", items)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(root, "runs.txt")); strings.Count(string(b), "run") != 1 {
		t.Errorf("the same converter and content run once: %q", b)
	}
}

func TestItemsOf_unreadable(t *testing.T) {
	t.Run("ARITR-E01: A converter that fails, or a content that is not YAML or JSON, gives no items and says why", func(t *testing.T) {})
	l := config.Layer{Kind: "schema", Converter: "echo broken >&2; exit 3", Items: []config.ItemSelector{{Kind: "table", Select: "tables.*"}}}
	if items, why := itemsOf(t.TempDir(), "a.dbml", []byte("x"), l); items != nil || !strings.Contains(why, "broken") {
		t.Errorf("the converter's failure, with what it said: %q", why)
	}
	if items, why := itemsOf(t.TempDir(), "a.yaml", []byte("a: [unclosed"), contractLayer); items != nil || !strings.Contains(why, "not YAML or JSON") {
		t.Errorf("a content that does not read: %q", why)
	}
}

func TestItemsOf_deepLeaves(t *testing.T) {
	t.Run("ARITR-B03: A selector of every depth finds each map holding the leaf key — a design token's $value —, named by its path", func(t *testing.T) {})
	tokens := `{"color": {"bg": {"app": {"$value": "#fff", "$type": "color"}, "card": {"$value": "#eee"}}}, "space": {"md": {"$value": "16px"}}}`
	l := config.Layer{Kind: "design", Items: []config.ItemSelector{{Kind: "token", Select: "**", Leaf: "$value"}}}
	items, why := itemsOf(t.TempDir(), "tokens.json", []byte(tokens), l)
	if why != "" || len(items) != 3 {
		t.Fatalf("%q %+v", why, items)
	}
	for _, k := range []string{"token:color.bg.app", "token:color.bg.card", "token:space.md"} {
		if _, ok := items[k]; !ok {
			t.Errorf("missing %s in %+v", k, items)
		}
	}
}
