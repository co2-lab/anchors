// @anchors
//   code: RGCMD
//   ref: QLCMQ

package quality

import "github.com/spf13/cobra"

// Register adds quality domain commands to root.
func Register(root *cobra.Command) {
	root.AddCommand(newCheckCmd())
	root.AddCommand(newReadyCmd())
	root.AddCommand(newBriefCmd())
	root.AddCommand(newPositionCmd())
	root.AddCommand(newWhereCmd(), newRefsCmd(), newUnitCmd(), newRuleCmd(), newQueryCmd())
	root.AddCommand(newVerifyCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newStatusCmd())
	root.AddCommand(newStaleCmd())
	root.AddCommand(newDriftCmd())
	root.AddCommand(newHistoryCmd())
	root.AddCommand(newAffectedTestsCmd())
	root.AddCommand(newCoverageCmd())
	root.AddCommand(newReportCmd())
	root.AddCommand(newTestCmd())
	root.AddCommand(newMutationCmd())
	root.AddCommand(newStampCmd())
	root.AddCommand(newTouchCmd())
	root.AddCommand(newReadCmd())
	root.AddCommand(newWriteCmd())
	root.AddCommand(newEditCmd())
	root.AddCommand(newKeepEvidenceCmd())
	root.AddCommand(newPushReviewCmd())
}
