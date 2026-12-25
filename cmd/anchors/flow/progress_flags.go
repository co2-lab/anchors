// @anchors
//   code: PRFLG
//   ref: LDCML

package flow

import (
	"fmt"
	"io"
	"strings"

	"github.com/co2-lab/anchors/internal/progress"
	"github.com/spf13/cobra"
)

// The flags of anchors.progress.md: labels put on demands, stages and tasks for a view to
// filter the work by, listed in the file with their descriptions.

// progressFlagCmds are `flag`, `unflag` and `flags`; change and read are the progress
// command's own — one change under the file's lock, one read.
func progressFlagCmds(change func(*cobra.Command, []string, func(*progress.File) (string, error)) error, read func() (*progress.File, error)) []*cobra.Command {
	var describe string
	flag := &cobra.Command{
		Use:   "flag <flag> [demand|stage|task]... [--describe <text>]",
		Short: "Put a flag on work — a label to filter it by (admin, site); the file lists every flag, with its description",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			described := c.Flags().Changed("describe")
			return change(c, args[1:], func(f *progress.File) (string, error) {
				var d *string
				if described {
					d = &describe
				}
				isNew, err := f.DeclareFlag(args[0], d)
				if err != nil {
					return "", err
				}
				said := "⚑ " + args[0]
				if isNew {
					said += " listed"
				}
				if described {
					said += " · " + orNoDescription(describe)
				}
				if len(args) > 1 {
					changed, err := f.FlagItems(args[0], args[1:]...)
					if err != nil {
						return "", err
					}
					if len(changed) == 0 {
						said += " · already on " + strings.Join(args[1:], ", ")
					} else {
						said += " on " + strings.Join(changed, ", ")
					}
				}
				return said, nil
			})
		},
	}
	flag.Flags().StringVar(&describe, "describe", "", "what the flag is for, shown beside it in the list (empty clears it)")
	unflag := &cobra.Command{
		Use: "unflag <flag> <demand|stage|task>...", Short: "Take a flag off work; the flag stays listed (`drop <flag>` removes it)", Args: cobra.MinimumNArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args[1:], func(f *progress.File) (string, error) {
				changed, err := f.UnflagItems(args[0], args[1:]...)
				return "⚐ " + args[0] + " off " + strings.Join(changed, ", "), err
			})
		},
	}
	var asJSON bool
	flags := &cobra.Command{
		Use: "flags [flag] [--json]", Short: "Every flag with its description and progress; with a flag, the tasks it falls on — its own, and those of the stages and demands it is on", Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			f, err := read()
			if err != nil {
				return err
			}
			if len(args) == 1 && f.Flag(args[0]) == nil {
				return fmt.Errorf("no flag %s — `anchors progress flags` lists them", args[0])
			}
			return printFlags(c.OutOrStdout(), f, args, asJSON)
		},
	}
	flags.Flags().BoolVar(&asJSON, "json", false, "print JSON (the flags of anchors.progress/v1)")
	return []*cobra.Command{flag, unflag, flags}
}

func orNoDescription(s string) string {
	if strings.TrimSpace(s) == "" {
		return "no description"
	}
	return s
}

// printFlags prints each flag with its progress, or one flag and the tasks it falls on.
func printFlags(w io.Writer, f *progress.File, only []string, asJSON bool) error {
	all := progress.Tree(f).Flags
	var rows []progress.TreeFlag
	for _, x := range all {
		if len(only) == 0 || x.Name == only[0] {
			rows = append(rows, x)
		}
	}
	if asJSON {
		if rows == nil {
			rows = []progress.TreeFlag{}
		}
		return writeJSON(w, rows)
	}
	if len(rows) == 0 {
		fmt.Fprintln(w, "no flag — `anchors progress flag <flag> <item>...` puts one on work, `--describe` says what it is for")
		return nil
	}
	for _, x := range rows {
		desc := ""
		if x.Description != "" {
			desc = " — " + x.Description
		}
		extra := fmt.Sprintf("%d open", x.Open)
		if x.Doing > 0 {
			extra += fmt.Sprintf(", %d in progress", x.Doing)
		}
		fmt.Fprintf(w, "⚑ %s%s — %s (%s/%s) · %s\n", x.Name, desc, x.Percent, num(x.Done), num(x.Total), extra)
		if len(only) == 0 {
			continue
		}
		for _, t := range x.Tasks {
			where := t.Demand
			if t.Stage != "" {
				where = t.Stage
			}
			fmt.Fprintf(w, "  - [%s] %s — %s · %s · %s\n", string(t.State), t.ID, t.Title, num(t.Weight), where)
		}
	}
	return nil
}
