// @anchors
//   code: BMCBR
//   ref: BRMRB

package flow

import (
	"fmt"
	"os"

	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/spf13/cobra"
)

func newBoardStateMergeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "merge-board-state <base> <ours> <theirs>",
		Short: "Board state merge driver: a card one side changed keeps it, a card both moved keeps the latest move",
		Long: `Resolves the merge of anchors.board.yaml — the board's state — card by card over the common
base: a card only one side added or changed keeps that side; a card both sides moved keeps the
move made last, with the stays of both joined; a card one side removed and the other did not
change goes.

Not meant to be run by hand: ` + "`anchors install-hooks`" + ` registers it. The result is written to
<ours>, which is what git expects.`,
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			read := func(p string) (*cardstate.File, error) {
				b, err := os.ReadFile(p)
				if err != nil || len(b) == 0 {
					return &cardstate.File{Version: cardstate.Version}, nil
				}
				return cardstate.Parse(b)
			}
			base, err := read(args[0])
			if err != nil {
				return err
			}
			ours, err := read(args[1])
			if err != nil {
				return err
			}
			theirs, err := read(args[2])
			if err != nil {
				return err
			}
			b, err := cardstate.Render(cardstate.Merge(base, ours, theirs))
			if err != nil {
				return err
			}
			if err := os.WriteFile(args[1], b, 0o644); err != nil {
				return fmt.Errorf("write the result: %w", err)
			}
			fmt.Fprintln(os.Stderr, "anchors: anchors.board.yaml merged card by card")
			return nil
		},
	}
}
