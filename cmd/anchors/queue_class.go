// @anchors
//   code: QCLCM
//   ref: LDQUS

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/load"
	"github.com/spf13/cobra"
)

// classOfCommand is the machine queue's class of a command, by its path under `anchors`; ""
// for a command the queue leaves alone.
func classOfCommand(cmd *cobra.Command) string {
	path := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
	switch path {
	case "check":
		return "check"
	case "map build":
		return "map-build"
	case "test":
		return "test"
	case "mutation":
		return "mutation"
	case "verify":
		return "verify"
	case "board", "panel":
		return "board"
	}
	return ""
}

// releaseQueue gives the command's slot back; main calls it once the command ended.
var releaseQueue = func() {}

// takeQueueSlot takes, before a command runs, its class's slot on the machine's queue: it
// waits for it, leaves at once with `--queue try` (exit 75 and one JSON line on stderr), or
// runs at once holding it with `--queue off` — which the commit hook's commands are given, so
// a commit never waits.
func takeQueueSlot(cmd *cobra.Command, args []string) error {
	if f := cmd.Flags().Lookup("queue"); f != nil && f.Changed {
		switch v := f.Value.String(); v {
		case "wait", "try", "off":
			_ = os.Setenv("ANCHORS_LOAD", v)
		default:
			return fmt.Errorf("--queue %q: write wait, try or off", v)
		}
	}
	class := classOfCommand(cmd)
	if class == "" {
		return nil
	}
	if inHook(cmd) {
		_ = os.Setenv("ANCHORS_LOAD", "off")
	}
	root := "."
	if f := cmd.Flags().Lookup("root"); f != nil && f.Value.String() != "" {
		root = f.Value.String()
	}
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	command := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
	if len(args) > 0 {
		command += " " + strings.Join(args, " ")
	}
	if len(command) > 80 {
		command = command[:77] + "…"
	}
	release, err := load.AcquireClass(load.ClassRequest{Class: class, Project: root, Command: command,
		Notify: func(s string) { fmt.Fprintln(os.Stderr, s) }})
	var full load.ErrFull
	switch {
	case asFull(err, &full):
		fmt.Fprintln(os.Stderr, full.Error())
		return common.ExitCode{Code: load.ExitFull}
	case err != nil:
		fmt.Fprintf(os.Stderr, "load: the machine's queue could not be read (%v): the command runs at once\n", err)
	}
	releaseQueue = release
	return nil
}

func asFull(err error, full *load.ErrFull) bool {
	f, ok := err.(load.ErrFull)
	if ok {
		*full = f
	}
	return ok
}

// inHook says whether the command is the commit hook's: a check of the index, or a verify of
// the pre-commit phase.
func inHook(cmd *cobra.Command) bool {
	if f := cmd.Flags().Lookup("index"); f != nil && f.Value.String() == "true" {
		return true
	}
	if f := cmd.Flags().Lookup("phase"); f != nil && f.Value.String() == "pre-commit" {
		return true
	}
	return false
}
