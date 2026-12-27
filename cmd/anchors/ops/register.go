// @anchors
//   code: RGCMC
//   ref: OPRGP

package ops

import "github.com/spf13/cobra"

// Register adds ops domain commands to root.
func Register(root *cobra.Command) {
	root.AddCommand(newInitCmd())
	root.AddCommand(newMachineCmd())
	root.AddCommand(newMCPCmd())
	root.AddCommand(newCloseCmd())
	root.AddCommand(newNewCmd())
	root.AddCommand(newMigrateCmd())
	root.AddCommand(newFreezeCmd())
	root.AddCommand(newThawCmd())
	root.AddCommand(newJournalCmd())
	root.AddCommand(newSettingsCmd())
	root.AddCommand(newInstallHooksCmd())
	root.AddCommand(newCommitMsgCmd())
	root.AddCommand(newBoardCmd())
	root.AddCommand(newDocsCmd())
	root.AddCommand(newChangelogCmd())
	root.AddCommand(newVersionCmd())
	root.AddCommand(newSuggestCmd())
	root.AddCommand(newSynthesizeCmd())
	root.AddCommand(newCodeCmd())
	root.AddCommand(newJourneyCmd())
	root.AddCommand(newProductFlowCmd())
	root.AddCommand(newGeneratedPathsCmd())
	root.AddCommand(newBranchCmd())
	root.AddCommand(newPipelineCmd())
	root.AddCommand(newLoadCmd())
	root.AddCommand(newRemoteCmd())
	root.AddCommand(newRadarCmd())
	root.AddCommand(newModuleCmd())
	root.AddCommand(newRoadmapCmd())
	root.AddCommand(newWorkflowCmd())
	root.AddCommand(newAgentGuardCmd())
	root.AddCommand(newSnapshotCmd())
}
