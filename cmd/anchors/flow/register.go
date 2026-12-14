// @anchors
//   code: RGCMR
//   ref: FLRGF

package flow

import "github.com/spf13/cobra"

// Register adds flow domain commands to root.
func Register(root *cobra.Command) {
	root.AddCommand(newWorkCmd())
	root.AddCommand(newWatchCmd())
	root.AddCommand(newMonitorCmd())
	root.AddCommand(newProgressTrackCmd())
	root.AddCommand(newQueueCmd())
	root.AddCommand(newNextCmd())
	root.AddCommand(newDoneCmd())
	root.AddCommand(newDropCmd())
	root.AddCommand(newTransitionCmd())
	root.AddCommand(newAnswerCmd())
	root.AddCommand(newWorkflowGuardCmd())
	root.AddCommand(newReleaseCmd())
	root.AddCommand(newEscalateCmd())
	root.AddCommand(newReportBugCmd())
	root.AddCommand(newDecidedCmd())
	root.AddCommand(newTaskStatusCmd())
	root.AddCommand(newUnblockCmd())
	root.AddCommand(newBackfillLabelsCmd())
	root.AddCommand(newDiscardCmd())
	root.AddCommand(newReclaimCmd())
	root.AddCommand(newDeliverCmd())
	root.AddCommand(newProgressMergeCmd())
	root.AddCommand(newBoardStateMergeCmd())
	root.AddCommand(newPRBodyCmd())
}
