// @anchors
//   code: AICRT
//   ref: ARITR

package scan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/shell"
	"gopkg.in/yaml.v3"
)

// An artifact of another tool — an API contract, a data model, an architecture workspace, a
// set of design tokens — holds many things a spec answers for, each with its own code and
// version: an operation, a schema, a table. Anchors reads none of their syntaxes. A layer
// names, as paths of keys, where its items are in the file read as YAML or JSON — or in the
// JSON its `converter` prints for a format that is neither —, and each item becomes part of
// the file's node, with the code, the version and a revision of its own.

// Item is one thing an artifact holds: its code, its version, and the revision of its content
// alone — the subtree the selector found, in a canonical form.
type Item struct {
	Code    string `yaml:"code,omitempty"`
	Version string `yaml:"version,omitempty"`
	Rev     string `yaml:"rev"`
	// Fields are the keys of the item's map its selector names (`fields: properties`), sorted.
	Fields []string `yaml:"fields,omitempty,flow"`
	// Payload is the revision of the item's content without its code, its version and the
	// `x-anchors-` fields: what a client of it sees. A bump of its version moves Rev, not this.
	Payload string `yaml:"payload,omitempty"`
	// Refs are the items it points to (`$ref: '#/components/schemas/Credits'` → `Credits`),
	// sorted: an operation's payload changes with the schemas it carries.
	Refs []string `yaml:"refs,omitempty,flow"`
	// Serves are the older versions it still answers (the selector's `serves:` field).
	Serves []string `yaml:"serves,omitempty,flow"`
	// Twin is the kind of the contract's items this one is a twin of (the selector's `twin:`).
	Twin string `yaml:"twin,omitempty"`
}

// itemsOf reads the items a layer's selectors find in a file, keyed `<kind>:<name>`, or why
// they could not be read.
func itemsOf(root, rel string, content []byte, l config.Layer) (map[string]Item, string) {
	if len(l.Items) == 0 {
		return nil, ""
	}
	data := content
	if strings.TrimSpace(l.Converter) != "" {
		out, err := convert(root, rel, content, l.Converter)
		if err != nil {
			return nil, err.Error()
		}
		data = out
	}
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Sprintf("not YAML or JSON: %v", err)
	}
	items := map[string]Item{}
	for _, s := range l.Items {
		found := selectPath(doc, strings.Split(s.Select, "."), "")
		if s.Select == "**" {
			found = leaves(doc, s.Leaf, "")
		}
		for _, m := range found {
			name := m.key
			if s.Name != "" && s.Name != "$key" {
				if v, ok := field(m.value, s.Name); ok {
					name = v
				}
			}
			if name == "" {
				continue
			}
			code, _ := field(m.value, s.Code)
			version, _ := field(m.value, s.Version)
			canon, _ := yaml.Marshal(m.value)
			payload, _ := yaml.Marshal(withoutMeta(m.value, s))
			items[s.Kind+":"+name] = Item{Code: code, Version: version, Rev: shortHash(canon), Fields: keysOf(m.value, s.Fields),
				Payload: shortHash(payload), Refs: refsOf(m.value), Serves: listOf(m.value, s.Serves), Twin: s.Twin}
		}
	}
	return items, ""
}

// leaves are the maps at any depth that hold the key leaf — a design token's `$value` —, each
// keyed by its path of keys joined by dots, in sorted order.
func leaves(v any, leaf, path string) []match {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	if _, isLeaf := m[leaf]; isLeaf && leaf != "" && path != "" {
		return []match{{key: path, value: m}}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []match
	for _, k := range keys {
		next := k
		if path != "" {
			next = path + "." + k
		}
		out = append(out, leaves(m[k], leaf, next)...)
	}
	return out
}

// match is a value a selector found, and the last key on its way.
type match struct {
	key   string
	value any
}

// selectPath walks a path of keys, `*` standing for every key of a map or every element of a
// list, in sorted order.
func selectPath(v any, path []string, key string) []match {
	if len(path) == 0 {
		return []match{{key: key, value: v}}
	}
	seg := path[0]
	var out []match
	switch t := v.(type) {
	case map[string]any:
		if seg != "*" {
			if next, ok := t[seg]; ok {
				out = append(out, selectPath(next, path[1:], seg)...)
			}
			return out
		}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, selectPath(t[k], path[1:], k)...)
		}
	case []any:
		if seg != "*" {
			return nil
		}
		for i, e := range t {
			out = append(out, selectPath(e, path[1:], fmt.Sprint(i))...)
		}
	}
	return out
}

// withoutMeta is the item's content without its code, its version, the older versions it
// serves and every `x-anchors-` field, at any depth.
func withoutMeta(v any, s config.ItemSelector) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			if strings.HasPrefix(k, "x-anchors-") || k == s.Code || k == s.Version || k == s.Serves {
				continue
			}
			out[k] = withoutMeta(e, s)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = withoutMeta(e, s)
		}
		return out
	}
	return v
}

// refsOf are the names the item's `$ref`s point to — the last segment of each —, sorted and
// once each.
func refsOf(v any) []string {
	seen := map[string]bool{}
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			if r, ok := t["$ref"].(string); ok {
				seen[r[strings.LastIndex(r, "/")+1:]] = true
			}
			for _, e := range t {
				walk(e)
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	out := make([]string, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return nil
	}
	return out
}

// listOf is a list field of the item, as text; none when it has no such list.
func listOf(v any, name string) []string {
	m, ok := v.(map[string]any)
	if !ok || name == "" {
		return nil
	}
	l, ok := m[name].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(l))
	for _, e := range l {
		out = append(out, fmt.Sprint(e))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ItemsOf is itemsOf, for the gates that read an artifact at another revision.
func ItemsOf(root, rel string, content []byte, l config.Layer) (map[string]Item, string) {
	return itemsOf(root, rel, content, l)
}

// keysOf are the keys of a map field of the item, sorted; none when it has no such map.
func keysOf(v any, name string) []string {
	m, ok := v.(map[string]any)
	if !ok || name == "" {
		return nil
	}
	f, ok := m[name].(map[string]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(f))
	for k := range f {
		out = append(out, k)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return nil
	}
	return out
}

// field is a scalar field of a map, as text.
func field(v any, name string) (string, bool) {
	m, ok := v.(map[string]any)
	if !ok || name == "" {
		return "", false
	}
	f, ok := m[name]
	if !ok || f == nil {
		return "", false
	}
	switch f.(type) {
	case map[string]any, []any:
		return "", false
	}
	return fmt.Sprint(f), true
}

// convert runs a layer's converter over a file — its content on stdin, its path as `$1` —
// and keeps what it printed, by the converter and the content, so a file read again does not
// run it again.
func convert(root, rel string, content []byte, converter string) ([]byte, error) {
	sum := sha256.Sum256(append(append([]byte(converter), 0), content...))
	cache := filepath.Join(root, ".anchors", "cache", "converter", hex.EncodeToString(sum[:])[:16]+".json")
	if b, err := os.ReadFile(cache); err == nil {
		return b, nil
	}
	c, err := shell.Command(converter, "converter", rel)
	if err != nil {
		return nil, err
	}
	c.Dir = root
	c.Stdin = bytes.NewReader(content)
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("converter %q: %s", converter, strings.TrimSpace(err.Error()+" "+strings.TrimSpace(stderr.String())))
	}
	if os.MkdirAll(filepath.Dir(cache), 0o755) == nil {
		_ = os.WriteFile(cache, out, 0o644)
	}
	return out, nil
}
