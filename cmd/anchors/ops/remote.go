// @anchors
//   code: RMCMA
//   ref: RMTEO

package ops

import (
	"fmt"
	"io"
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
var transportFor = func(m remote.Machine) remote.Transport { return remote.For(m) }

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
				if out, err := transportFor(m).Exec("anchors --version", nil); err == nil {
					state = strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%-16s %-10s %-28s %s\n", m.Name, m.Role, m.SSH, state)
			}
			return nil
		},
	}
}

func newRemoteRunCmd() *cobra.Command {
	var root, role string
	var sync, bring bool
	var bringFiles []string
	cmd := &cobra.Command{
		Use:   "run [<machine>] -- <anchors args>",
		Short: "Send HEAD to a machine, run an anchors command there, and bring its reports back",
		Long: `Sends HEAD to the machine (or, with --role, to the machine of that role with the most CPUs free,
as its own load queue says), runs the anchors command there detached, follows its output — a
dropped connection is said and tried again, the run going on there —, and brings back the reports
the project declares that the run changed, with the command that ingests each at the commit sent.

Then it says what else the run left there: the commits it made and what it left uncommitted (git
mode), or the tracked files it changed (files mode). --bring fetches the commits back under
refs/remotes/<machine>/<id>, or, in files mode, copies the changed files --bring-files names under
.anchors/remote/<id>/files/: nothing is written into this tree. In files mode a workspace that
differs from this one refuses the run, unless --sync sends this tree's version of each file.`,
		Args: cobra.MinimumNArgs(1),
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
			out := cmd.OutOrStdout()
			var m remote.Machine
			command := args
			if role != "" {
				if m, err = remote.Choose(machines, role, transportFor, out); err != nil {
					return err
				}
				fmt.Fprintf(out, "→ %s\n", m.Name)
			} else {
				if m, err = remote.Find(machines, args[0]); err != nil {
					return err
				}
				command = args[1:]
			}
			if len(command) == 0 {
				return fmt.Errorf("name the anchors command to run there, after --")
			}
			branch, _ := exec.Command("git", "-C", absRoot, "symbolic-ref", "--short", "-q", "HEAD").Output()
			req := remote.Request{
				Root: absRoot, Project: filepath.Base(absRoot), Branch: strings.TrimSpace(string(branch)),
				Version: common.Version, Args: command, Reports: declaredReports(cfg), Out: out,
				Sync: sync, Bring: bring || len(bringFiles) > 0, BringOut: bringFiles,
			}
			if req.Branch == "" {
				req.Branch = "detached"
			}
			exit, brought, arrival, err := remote.Run(m, transportFor(m), req)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "%s: ended with %d\n", m.Name, exit)
			for _, line := range ingestLines(cfg, absRoot, brought) {
				fmt.Fprintln(out, line)
			}
			if len(brought) == 0 {
				fmt.Fprintln(out, "  no declared report changed there")
			}
			printArrival(out, m, absRoot, arrival)
			if exit != 0 {
				return fmt.Errorf("%s: %s ended with %d", m.Name, strings.Join(command, " "), exit)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&role, "role", "", "run on the machine of this role with the most CPUs free, instead of naming one")
	cmd.Flags().BoolVar(&sync, "sync", false, "files mode: send this tree's version of each file the workspace differs in")
	cmd.Flags().BoolVar(&bring, "bring", false, "git mode: fetch the commits the run made back under refs/remotes/<machine>/<id>")
	cmd.Flags().StringSliceVar(&bringFiles, "bring-files", nil, "files mode: copy back the changed files these globs name, under .anchors/remote/<id>/files/")
	return cmd
}

// printArrival says what the run left on the machine beyond its reports, and where what was
// brought back is.
func printArrival(out io.Writer, m remote.Machine, root string, a remote.Arrival) {
	if len(a.Commits) > 0 {
		fmt.Fprintf(out, "  the run committed there:\n    %s\n", strings.Join(a.Commits, "\n    "))
		if a.FetchedRef != "" {
			fmt.Fprintf(out, "  fetched under %s — merge or cherry-pick what you take\n", a.FetchedRef)
		} else {
			fmt.Fprintln(out, "  bring them back with --bring")
		}
	}
	if len(a.Uncommitted) > 0 {
		fmt.Fprintf(out, "  left uncommitted there:\n    %s\n", strings.Join(a.Uncommitted, "\n    "))
	}
	if len(a.Changed) > 0 {
		fmt.Fprintf(out, "  the run changed there:\n    %s\n", strings.Join(a.Changed, "\n    "))
		if a.FilesDir != "" {
			fmt.Fprintf(out, "  copied back under %s\n", rel(root, a.FilesDir))
		}
	}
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

// ingestLines are the reports brought back, each with the command that ingests it. A suite's
// lcov goes in with its JUnit, which says whether the run was the whole suite; brought alone, it
// goes in as a partial run, since by hand nothing else says (NGSTI-B36).
func ingestLines(cfg *config.Config, absRoot string, brought []remote.Brought) []string {
	local := map[string]string{}
	for _, b := range brought {
		local[b.Report] = rel(absRoot, b.Local)
	}
	junitOf := map[string]string{}
	lcovOf := map[string]string{}
	for _, s := range cfg.Tests {
		if s.JUnit != "" && s.Lcov != "" {
			junitOf[filepath.ToSlash(s.Lcov)] = filepath.ToSlash(s.JUnit)
			lcovOf[filepath.ToSlash(s.JUnit)] = filepath.ToSlash(s.Lcov)
		}
	}
	var out []string
	for _, b := range brought {
		l := rel(absRoot, b.Local)
		out = append(out, fmt.Sprintf("  %s → %s", b.Report, l))
		flag := ingestFlag(cfg, b.Report)
		switch {
		case flag == "--junit" && local[lcovOf[b.Report]] != "":
			out = append(out, fmt.Sprintf("    anchors ingest --junit %s --lcov %s --ran-at %s", l, local[lcovOf[b.Report]], b.SHA))
		case flag == "--lcov" && local[junitOf[b.Report]] != "":
			out = append(out, "    (ingested with its suite's --junit)")
		case flag == "--lcov":
			out = append(out, fmt.Sprintf("    anchors ingest --lcov %s --ran-at %s --partial   (--whole if the run was the whole suite)", l, b.SHA))
		default:
			out = append(out, fmt.Sprintf("    anchors ingest %s %s --ran-at %s", flag, l, b.SHA))
		}
	}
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
