// @anchors
//   code: CMCCN
//   ref: CNMRC

package scan

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// The code says which part of the contract it is with annotations in its comments, named after
// the contract's own fields, and Anchors reads no syntax of the language: an object opens with
// `@schema: <Name> properties=<N>`, each property it binds is marked `@property: <name>`, and
// `@schema-end: <Name>` closes it — the count and the close bound the object twice, since
// without a parser Anchors cannot tell where it ends. A handler is marked
// `@operationId: <id>`, and a client call `@operationId: <id>@<version>`.

// ContractMark is one contract annotation of a file.
type ContractMark struct {
	// Kind is `schema`, `schema-end`, `property` or `operation`.
	Kind string
	// Name is the schema, the property (`Schema.name` when qualified) or the operation.
	Name string
	// Version is the version a client call accepts (`@operationId: id@1.1.0`).
	Version string
	// Properties is the count a schema declares (`properties=N`); -1 when it declares none.
	Properties int
	// Partial says the object binds a subset of the schema's properties (`partial`).
	Partial bool
	// Attrs are the schema's other attributes (`x-anchors-store=dynamodb:Table`).
	Attrs map[string]string
	// Line is the line of the annotation, from 1.
	Line int
}

var (
	schemaMarkRE    = regexp.MustCompile(`@schema:\s*([A-Za-z_][\w.-]*)((?:\s+[\w-]+(?:=\S+)?)*)`)
	schemaEndMarkRE = regexp.MustCompile(`@schema-end:\s*([A-Za-z_][\w.-]*)`)
	propertyMarkRE  = regexp.MustCompile(`@property:\s*([A-Za-z_$][\w.$-]*)`)
	operationMarkRE = regexp.MustCompile(`@operationId:\s*([A-Za-z_][\w.-]*)(?:@(\S+))?`)
	digitsRE        = regexp.MustCompile(`^\d{1,6}$`)
)

// ExtractContractMarks is extractContractMarks, for the gates that read a file's content.
func ExtractContractMarks(content []byte, cs *config.Comments) []ContractMark {
	return extractContractMarks(content, cs)
}

// extractContractMarks reads a file's contract annotations, in order, from its comments as its
// dialect declares them; a file whose comments nobody declared has none.
func extractContractMarks(content []byte, cs *config.Comments) []ContractMark {
	src := string(content)
	if cs == nil || !strings.Contains(src, "@schema") && !strings.Contains(src, "@property:") && !strings.Contains(src, "@operationId:") {
		return nil
	}
	var out []ContractMark
	for _, sp := range cs.Spans(src) {
		text := src[sp[0]:sp[1]]
		offset := sp[0]
		for _, line := range strings.SplitAfter(text, "\n") {
			at := config.LineOf(src, offset)
			offset += len(line)
			switch {
			case schemaEndMarkRE.MatchString(line):
				m := schemaEndMarkRE.FindStringSubmatch(line)
				out = append(out, ContractMark{Kind: "schema-end", Name: m[1], Properties: -1, Line: at})
			case schemaMarkRE.MatchString(line):
				m := schemaMarkRE.FindStringSubmatch(line)
				mark := ContractMark{Kind: "schema", Name: m[1], Properties: -1, Attrs: map[string]string{}, Line: at}
				for _, attr := range strings.Fields(m[2]) {
					k, v, _ := strings.Cut(attr, "=")
					switch k {
					case "properties":
						// A count that is not a number is none: schema-bound says so.
						if digitsRE.MatchString(v) {
							mark.Properties, _ = strconv.Atoi(v)
						}
					case "partial":
						mark.Partial = true
					default:
						mark.Attrs[k] = v
					}
				}
				out = append(out, mark)
			case propertyMarkRE.MatchString(line):
				m := propertyMarkRE.FindStringSubmatch(line)
				out = append(out, ContractMark{Kind: "property", Name: m[1], Properties: -1, Line: at})
			case operationMarkRE.MatchString(line):
				m := operationMarkRE.FindStringSubmatch(line)
				out = append(out, ContractMark{Kind: "operation", Name: m[1], Version: m[2], Properties: -1, Line: at})
			}
		}
	}
	return out
}

// contractUses are the contract items a file's annotations bind, sorted and once each.
func contractUses(marks []ContractMark) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, m := range marks {
		switch m.Kind {
		case "schema":
			add("schema:" + m.Name)
		case "property":
			if schema, _, ok := strings.Cut(m.Name, "."); ok {
				add("schema:" + schema)
			}
		case "operation":
			if m.Version != "" {
				add("client:" + m.Name + "@" + m.Version)
			} else {
				add("operation:" + m.Name)
			}
		}
	}
	sort.Strings(out)
	return out
}
