// @anchors
//   code: CMTCN
//   ref: CNMRC

package scan

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

var tsComments = &config.Comments{Line: []string{"//"}, Block: []config.Delims{{Open: "/*", Close: "*/"}}, Strings: []string{`"`, "'", "`"}}

func TestContractMarks_readFromComments(t *testing.T) {
	t.Run("CNMRC-B01: The contract annotations are read from the file's comments, with the schema's count, partial and attributes, and a client call's version", func(t *testing.T) {})
	src := `// @schema: OrgCredits properties=2 x-anchors-store=dynamodb:Credits
export interface OrgCredits {
  orgId: string        // @property: orgId
  balance: number      // @property: balance
}
// @schema-end: OrgCredits
/* @schema: Summary properties=1 partial */
const label = "@property: notAMark"
// @operationId: getOrgCredits
// @operationId: getOrgCredits@1.1.0
`
	marks := extractContractMarks([]byte(src), tsComments)
	if len(marks) != 7 {
		t.Fatalf("seven marks, none from the string: %+v", marks)
	}
	s := marks[0]
	if s.Kind != "schema" || s.Name != "OrgCredits" || s.Properties != 2 || s.Partial || s.Attrs["x-anchors-store"] != "dynamodb:Credits" || s.Line != 1 {
		t.Errorf("the schema with its count and attributes: %+v", s)
	}
	if p := marks[1]; p.Kind != "property" || p.Name != "orgId" || p.Line != 3 {
		t.Errorf("a property on its line: %+v", p)
	}
	if e := marks[3]; e.Kind != "schema-end" || e.Name != "OrgCredits" {
		t.Errorf("the close: %+v", e)
	}
	if b := marks[4]; b.Kind != "schema" || !b.Partial || b.Properties != 1 {
		t.Errorf("a block comment's schema, partial: %+v", b)
	}
	if h, c := marks[5], marks[6]; h.Kind != "operation" || h.Version != "" || c.Name != "getOrgCredits" || c.Version != "1.1.0" {
		t.Errorf("a handler, and a client call with its version: %+v %+v", h, c)
	}
	uses := contractUses(append(marks, ContractMark{Kind: "property", Name: "Other.field"}, ContractMark{Kind: "property", Name: "loose"}))
	if strings.Join(uses, ",") != "client:getOrgCredits@1.1.0,operation:getOrgCredits,schema:OrgCredits,schema:Other,schema:Summary" {
		t.Errorf("the items they bind, a qualified property's schema, sorted and once each: %v", uses)
	}
}

func TestContractMarks_unreadable(t *testing.T) {
	t.Run("CNMRC-B02: Undeclared comments give no marks, and a count that is not a number is read as none", func(t *testing.T) {})
	if extractContractMarks([]byte("// @schema: A properties=1\n"), nil) != nil {
		t.Error("a file whose comments nobody declared has none")
	}
	if m := extractContractMarks([]byte("// @schema: A properties=abc\n"), tsComments); len(m) != 1 || m[0].Properties != -1 {
		t.Errorf("a count that is not a number is none: %+v", m)
	}
}
