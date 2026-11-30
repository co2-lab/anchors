// @anchors
//   code: RCCRM
//   ref: RMCMR

package ops

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/remote"
	"github.com/spf13/cobra"
)

// A run sent to another machine by hand — a bundle, the run there, the reports copied back with
// their paths rewritten by hand — went wrong more than once. `anchors remote run` does it in one
// step, against the machines the user declares (RMRNR).

// transportFor reaches a machine; a variable so the tests reach a folder instead.
var transportFor = func(m remote.Machine) remote.Transport { return remote.SSH{Dest: m.SSH} }

func newRemoteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remote",
		Short: "Run a project's command on another machine you keep, and bring its reports back",
		Long: `The machines are yours, not the project's: ~/.anchors/machines.yaml ($ANCHORS_MACHINES).

  machines:
    - name: ec2-mutation
      ssh: ubuntu@203.0.113.10     # any ssh destination, or an alias of ~/.ssh/config
      path: ~/work/{project}       # the auxiliary workspace there
      role: mutation               # agent | tests | mutation
      session: ec2-1               # the ANCHORS_SESSION its runs take

anchors remote list                              each machine, reachable or not, and its Anchors
anchors remote run <machine> -- <anchors args>   send HEAD, run there, bring the reports back

The machine needs ssh by key, git, and the same Anchors version as here. Its workspace must have
no changes of its own. The run is detached there — a dropped connection does not end it — and the
reports the project declares (tests and mutation: junit, lcov, report) that the run changed come
back under .anchors/remote/<id>/, the machine's paths rewritten to this one's, with the command
that ingests each at the commit sent.`,
	}
	cmd.AddCommand(newRemoteListCmd(), newRemoteRunCmd())
	return cmd
}

func newRemoteListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List your machines, whether each is reachable, and its Anchors version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			machines, err := remote.Load(remote.File())
			if err != nil {
				return err
			}
			if len(machines) == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "no machine declared — write %s\n", remote.File())
				return nil
			}
			for _, m := range machines {
				state := "unreachable"
				if out, err := transportFor(m).Run("anchors --version"); err == nil {
					state = strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%-16s %-10s %-28s %s\n", m.Name, m.Role, m.SSH, state)
			}
			return nil
		},
	}
}

func newRemoteRunCmd() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "run <machine> -- <anchors args>",
		Short: "Send HEAD to a machine, run an anchors command there, and bring its reports back",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			machines, err := remote.Load(remote.File())
			if err != nil {
				return err
			}
			m, err := remote.Find(machines, args[0])
			if err != nil {
				return err
			}
			branch, _ := exec.Command("git", "-C", absRoot, "symbolic-ref", "--short", "-q", "HEAD").Output()
			req := remote.Request{
				Root: absRoot, Project: filepath.Base(absRoot), Branch: strings.TrimSpace(string(branch)),
				Version: common.Version, Args: args[1:], Reports: declaredReports(cfg), Out: cmd.OutOrStdout(),
			}
			if req.Branch == "" {
				req.Branch = "detached"
			}
			exit, brought, err := remote.Run(m, transportFor(m), req)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "%s: ended with %d\n", m.Name, exit)
			for _, b := range brought {
				fmt.Fprintf(out, "  %s → %s\n    anchors ingest %s %s --ran-at %s\n", b.Report, rel(absRoot, b.Local), ingestFlag(cfg, b.Report), rel(absRoot, b.Local), b.SHA)
			}
			if len(brought) == 0 {
				fmt.Fprintln(out, "  no declared report changed there")
			}
			if exit != 0 {
				return fmt.Errorf("%s: %s ended with %d", m.Name, strings.Join(args[1:], " "), exit)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	return cmd
}

// declaredReports are the reports the project's suites write, once each, sorted.
func declaredReports(cfg *config.Config) []string {
	seen := map[string]bool{}
	for _, s := range append(append([]config.Suite{}, cfg.Tests...), cfg.Mutation...) {
		for _, r := range []string{s.JUnit, s.Lcov, s.Report} {
			if r != "" {
				seen[filepath.ToSlash(r)] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// ingestFlag is the ingest flag a report of the project goes in by.
func ingestFlag(cfg *config.Config, report string) string {
	for _, s := range cfg.Tests {
		switch report {
		case filepath.ToSlash(s.JUnit):
			return "--junit"
		case filepath.ToSlash(s.Lcov):
			return "--lcov"
		}
	}
	return "--mutation"
}

func rel(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return filepath.ToSlash(r)
	}
	return p
}
