// @anchors
//   code: CLSSL
//   ref: LDQUS

package load

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"gopkg.in/yaml.v3"
)

// Classes are the kinds of command the machine's queue tells apart: a class's commands take
// its slots, whatever project runs them.
var Classes = []string{"check", "map-build", "test", "mutation", "verify", "board", "tool"}

// The modes of a class: `always` takes a slot before it starts; `auto` starts at once and
// takes the slot once it turns heavy — past its time, CPU or memory —; `never` (the default)
// does not queue.
const (
	ModeAlways = "always"
	ModeAuto   = "auto"
	ModeNever  = "never"
)

// ClassRule is what the machine says of one class.
type ClassRule struct {
	Mode  string `yaml:"mode,omitempty" json:"mode"`
	Slots int    `yaml:"slots,omitempty" json:"slots,omitempty"`
	// After, CPU and Memory turn an `auto` run heavy: running longer than After (`2m`), its
	// process tree above CPU (`400%`, four cores) or above Memory (`4GB`).
	After  string `yaml:"after,omitempty" json:"after,omitempty"`
	CPU    string `yaml:"cpu,omitempty" json:"cpu,omitempty"`
	Memory string `yaml:"memory,omitempty" json:"memory,omitempty"`
}

// MachineConfig is ~/.anchors/machine.yaml: what this machine, not a project, says of its runs.
type MachineConfig struct {
	Queue struct {
		Classes map[string]ClassRule `yaml:"classes,omitempty" json:"classes"`
	} `yaml:"queue" json:"queue"`
}

// MachineFile is where the machine's configuration lives: beside the leases' folder.
func MachineFile() string { return filepath.Join(filepath.Dir(Dir()), "machine.yaml") }

// LoadMachine reads the machine's configuration; empty when there is none. A file that does
// not read, or says what the queue does not know, is an error that names it.
func LoadMachine() (MachineConfig, error) {
	var mc MachineConfig
	b, err := os.ReadFile(MachineFile())
	if errors.Is(err, fs.ErrNotExist) {
		return mc, nil
	}
	if err != nil {
		return mc, err
	}
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&mc); err != nil && !errors.Is(err, io.EOF) {
		return MachineConfig{}, fmt.Errorf("%s: %w", MachineFile(), err)
	}
	for name, r := range mc.Queue.Classes {
		if err := r.validate(name); err != nil {
			return MachineConfig{}, fmt.Errorf("%s: %w", MachineFile(), err)
		}
	}
	return mc, nil
}

// SaveMachine writes the machine's configuration whole.
func SaveMachine(mc MachineConfig) error {
	for name, r := range mc.Queue.Classes {
		if err := r.validate(name); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(MachineFile()), 0o755); err != nil {
		return err
	}
	b, err := yaml.Marshal(mc)
	if err != nil {
		return err
	}
	tmp := MachineFile() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, MachineFile())
}

// Rule is the class's rule with its defaults: `never` when the machine says nothing, one
// slot when it gives none.
func (mc MachineConfig) Rule(class string) ClassRule {
	r := mc.Queue.Classes[class]
	if r.Mode == "" {
		r.Mode = ModeNever
	}
	if r.Slots <= 0 {
		r.Slots = 1
	}
	return r
}

func (r ClassRule) validate(class string) error {
	if !slices.Contains(Classes, class) {
		return fmt.Errorf("queue.classes: %q is no class the queue tells apart (%s)", class, strings.Join(Classes, ", "))
	}
	switch r.Mode {
	case "", ModeAlways, ModeAuto, ModeNever:
	default:
		return fmt.Errorf("queue.classes.%s.mode: %q — write always, auto or never", class, r.Mode)
	}
	if r.Slots < 0 {
		return fmt.Errorf("queue.classes.%s.slots: %d — at least 1", class, r.Slots)
	}
	if _, _, _, err := r.Thresholds(); err != nil {
		return fmt.Errorf("queue.classes.%s: %w", class, err)
	}
	if r.Mode == ModeAuto && r.After == "" && r.CPU == "" && r.Memory == "" {
		return fmt.Errorf("queue.classes.%s: an auto class turns heavy past after, cpu or memory — give at least one", class)
	}
	return nil
}

// Thresholds are the rule's limits read: a duration, a CPU in percent of one core, bytes; 0
// for a limit not given.
func (r ClassRule) Thresholds() (after time.Duration, cpu float64, memory int64, err error) {
	if r.After != "" {
		if after, err = time.ParseDuration(r.After); err != nil || after <= 0 {
			return 0, 0, 0, fmt.Errorf("after: %q — a duration like 90s or 2m", r.After)
		}
	}
	if r.CPU != "" {
		v := strings.TrimSuffix(strings.TrimSpace(r.CPU), "%")
		if cpu, err = strconv.ParseFloat(v, 64); err != nil || cpu <= 0 {
			return 0, 0, 0, fmt.Errorf("cpu: %q — a percent of one core, like 400%%", r.CPU)
		}
	}
	if r.Memory != "" {
		if memory, err = config.ParseBytes(r.Memory); err != nil || memory <= 0 {
			return 0, 0, 0, fmt.Errorf("memory: %q — a size like 4GB", r.Memory)
		}
	}
	return after, cpu, memory, nil
}

// heldEnv lists the classes a process and its ancestors hold: a command a held command runs
// — `close` running `test`, `verify` running a tool — is not made to wait for its own parent.
const heldEnv = "ANCHORS_QUEUE_HELD"

func held(class string) bool {
	return slices.Contains(strings.Split(os.Getenv(heldEnv), ","), class)
}

func markHeld(class string) {
	cur := os.Getenv(heldEnv)
	if cur == "" {
		_ = os.Setenv(heldEnv, class)
		return
	}
	_ = os.Setenv(heldEnv, cur+","+class)
}

// QueueMode is how a run meets a full class: `wait` (the default), `try` — leave at once,
// saying who holds it (ErrFull) —, or `off` — run at once, holding its slot all the same, as
// the commit hook does. $ANCHORS_LOAD gives it.
func QueueMode() string {
	switch strings.ToLower(os.Getenv("ANCHORS_LOAD")) {
	case "off", "0", "false":
		return "off"
	case "try":
		return "try"
	}
	return "wait"
}

// Full is what a run in `try` mode says when its class has no slot: the class, the run holding
// it, and how many wait.
type Full struct {
	Queue   string `json:"anchors:queue"`
	Class   string `json:"class"`
	Holder  Holder `json:"holder"`
	Waiting int    `json:"waiting"`
}

// Holder is a run holding a class's slot.
type Holder struct {
	Project string    `json:"project"`
	Command string    `json:"command"`
	PID     int       `json:"pid"`
	Since   time.Time `json:"since"`
}

// ErrFull is the error of a run in `try` mode whose class is full.
type ErrFull struct{ Full Full }

func (e ErrFull) Error() string {
	b, _ := json.Marshal(e.Full)
	return string(b)
}

// ExitFull is the exit code of a run that left a full class: EX_TEMPFAIL, try again later.
const ExitFull = 75

// ClassRequest is a command asking for its class's slot.
type ClassRequest struct {
	Class, Project, Command string
	// Inner is a slot taken inside a command that already runs — a gate's tool —: `try` waits
	// there, since leaving would abandon the command half done.
	Inner bool
	// Notify says, while the run waits and when it turns heavy, what happens; nil says nothing.
	Notify func(string)
}

// pollTree is how often an `auto` run measures its process tree.
var pollTree = 2 * time.Second

// AcquireClass takes the class's slot as the machine's rule says, and returns what releases
// it. A class the machine does not queue, one a parent already holds, or a queue that cannot
// be read lets the command run at once.
func AcquireClass(r ClassRequest) (release func(), err error) {
	none := func() {}
	if held(r.Class) {
		return none, nil
	}
	mc, err := LoadMachine()
	if err != nil {
		return none, err
	}
	rule := mc.Rule(r.Class)
	if rule.Mode == ModeNever {
		return none, nil
	}
	mode := QueueMode()
	if mode == "try" && r.Inner {
		mode = "wait"
	}
	me := Lease{
		ID:      fmt.Sprintf("%d-c%d", os.Getpid(), seq.Add(1)),
		PID:     os.Getpid(),
		Project: r.Project, Task: r.Command, Class: r.Class,
		Heavy: rule.Mode == ModeAlways, Since: time.Now(),
	}
	var told time.Time
	for {
		admitted, full, err := tryClass(me, rule, mode == "off", mode == "try")
		if err != nil {
			return none, nil
		}
		if admitted {
			break
		}
		if mode == "try" {
			return none, ErrFull{Full: full}
		}
		if r.Notify != nil && time.Since(told) > 30*time.Second {
			r.Notify(waitingLine(full))
			told = time.Now()
		}
		time.Sleep(pollEvery)
	}
	markHeld(r.Class)
	stop := make(chan struct{})
	if rule.Mode == ModeAuto {
		go watchHeavy(me, rule, r.Notify, stop)
	}
	return func() {
		close(stop)
		_ = update(func(st *State) { st.Leases = without(st.Leases, me.ID) })
	}, nil
}

// tryClass admits the run when its class has a slot — or records it at once when force says
// so —, else records it as waiting and says who holds the class.
func tryClass(me Lease, rule ClassRule, force, try bool) (bool, Full, error) {
	admitted := false
	var full Full
	err := update(func(st *State) {
		if force || AdmitClass(*st, rule, me) {
			st.Waiters = without(st.Waiters, me.ID)
			st.Leases = append(st.Leases, me)
			admitted = true
			return
		}
		if !try && !has(st.Waiters, me.ID) {
			st.Waiters = append(st.Waiters, me)
		}
		full = fullOf(*st, me)
	})
	return admitted, full, err
}

// AdmitClass says whether a run of a class may start: the class's heavy runs and the runs of
// the class that waited longer leave a slot.
func AdmitClass(st State, rule ClassRule, me Lease) bool {
	taken := 0
	for _, l := range st.Leases {
		if l.Class == me.Class && l.Heavy {
			taken++
		}
	}
	for _, w := range st.Waiters {
		if w.Class == me.Class && w.ID != me.ID && w.Since.Before(me.Since) {
			taken++
		}
	}
	return taken < max(rule.Slots, 1)
}

// fullOf is who holds a full class: its oldest heavy run, and how many wait for it.
func fullOf(st State, me Lease) Full {
	f := Full{Queue: "full", Class: me.Class}
	var oldest *Lease
	for i, l := range st.Leases {
		if l.Class == me.Class && l.Heavy && (oldest == nil || l.Since.Before(oldest.Since)) {
			oldest = &st.Leases[i]
		}
	}
	if oldest != nil {
		f.Holder = Holder{Project: oldest.Project, Command: oldest.Task, PID: oldest.PID, Since: oldest.Since}
	}
	for _, w := range st.Waiters {
		if w.Class == me.Class && w.ID != me.ID {
			f.Waiting++
		}
	}
	return f
}

// waitingLine is what a waiting run says, every 30 seconds.
func waitingLine(f Full) string {
	return fmt.Sprintf("load: waiting for %s — held by %s `%s` since %s (pid %d); %d more waiting",
		f.Class, filepath.Base(f.Holder.Project), f.Holder.Command, f.Holder.Since.Local().Format("15:04"), f.Holder.PID, f.Waiting)
}

// watchHeavy measures an `auto` run until it turns heavy or ends: once past its time, CPU or
// memory, its lease takes the class's slot and the next runs of the class wait behind it.
func watchHeavy(me Lease, rule ClassRule, notify func(string), stop <-chan struct{}) {
	after, cpu, memory, _ := rule.Thresholds()
	tick := time.NewTicker(pollTree)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		why := heavyBecause(time.Since(me.Since), after, cpu, memory, me.PID)
		if why == "" {
			continue
		}
		_ = update(func(st *State) {
			for i := range st.Leases {
				if st.Leases[i].ID == me.ID {
					st.Leases[i].Heavy = true
				}
			}
		})
		if notify != nil {
			notify(fmt.Sprintf("load: %s `%s` turned heavy (%s): the next %s runs wait behind it", me.Class, me.Task, why, me.Class))
		}
		return
	}
}

// heavyBecause says why a run is heavy — past its time, its tree's CPU or memory —, or "".
func heavyBecause(elapsed, after time.Duration, cpu float64, memory int64, pid int) string {
	if after > 0 && elapsed > after {
		return "running " + elapsed.Round(time.Second).String()
	}
	if cpu == 0 && memory == 0 {
		return ""
	}
	c, m, ok := treeUsage(pid)
	if !ok {
		return ""
	}
	if cpu > 0 && c > cpu {
		return fmt.Sprintf("%.0f%% CPU", c)
	}
	if memory > 0 && m > memory {
		return Size(m) + " of memory"
	}
	return ""
}
