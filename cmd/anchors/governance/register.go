// @anchors
//   code: RGCMA
//   ref: GVGDG

package governance

import (
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/spf13/cobra"
)

// Register adds governance domain commands to root.
func Register(root *cobra.Command) {
	root.AddCommand(newGuideCmd())
	root.AddCommand(newAuditCmd())
	root.AddCommand(newGovernsCmd())
	root.AddCommand(newComplianceCmd())
	gate.SetEmbeddedGuides(EmbeddedGuides())
}

// EmbeddedGuides are the Anchors guides by the name `anchors guide <name>` prints them under:
// a judgment whose question names one is asked again when the guide changes in a new version.
func EmbeddedGuides() map[string]string {
	return map[string]string{
		"changelog": changelogGuide, "code": codeGuide, "codes": codesGuide, "evidence": evidenceGuide,
		"merge": mergeGuide, "plugin": pluginGuide, "units": unitsGuide, "waivers": waiversGuide, "disk": diskGuide, "feature": featureGuide,
		"flag": flagGuide, "process": flowGuide, "guidance": guidanceGuide, "guide": guideGuide,
		"header": headerGuide, "journal": journalGuide, "journey": journeyGuide, "measure": measureGuide, "monitor": monitorGuide,
		"navigation": navigationGuide, "plan": planGuide, "processes": processesGuide, "query": queryGuide,
		"product": productGuide, "project": projectGuide, "report-bug": reportBugGuide,
		"review": reviewGuide, "spec": specGuide, "test": testGuide, "work": WorkGuide, "workflow": workflowGuide,
	}
}
