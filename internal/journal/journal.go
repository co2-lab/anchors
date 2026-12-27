// @anchors
//   code: JRNLO
//   ref: JRNLA

// Package journal keeps one event for each Anchors command run in a project: which command,
// at which step of the process, on which files, with what result, in which session. A reader
// that shows the work — a board, a canvas of the sessions running — reads them in order with
// `anchors journal --since <cursor>` and keeps its own history; the journal keeps only the
// latest, and only summaries: no file content, no message, no flag value.
package journal

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/flowx"
)

// Protocol is the contract of one event.
const Protocol = "anchors.run/v1"

// ListProtocol is the contract of what `anchors journal --json` prints.
const ListProtocol = "anchors.journal/v1"

// Run is one command run, as the journal keeps it.
type Run struct {
	Protocol   string         `json:"protocol"`
	ID         string         `json:"id"`               // also the cursor: ids sort in the order the runs started
	Parent     string         `json:"parent,omitempty"` // the run that started this one: a hook's verify, for its check
	Command    string         `json:"command"`
	Worktree   string         `json:"worktree,omitempty"` // the root the command ran in: worktrees share one journal
	Flags      []string       `json:"flags,omitempty"`    // the flags given, by name, never their values
	Files      []string       `json:"files,omitempty"`    // the arguments that name a file of the project
	Steps      []string       `json:"steps,omitempty"`    // the process steps this command is the work of
	Ref        string         `json:"ref,omitempty"`
	Commit     string         `json:"commit,omitempty"`
	Exit       int            `json:"exit"`
	Result     string         `json:"result"` // ok | failed
	Findings   []GateFindings `json:"findings,omitempty"`
	Waivers    []string       `json:"waivers,omitempty"`
	Marks      []string       `json:"marks,omitempty"` // what a commit message declared: spec-follows-code@<CODE>, fix-turn
	StartedAt  time.Time      `json:"startedAt"`
	DurationMs int64          `json:"durationMs"`
	Session    Session        `json:"session"`
}

// GateFindings are what one gate found in the run, by kind.
type GateFindings struct {
	Gate        string `json:"gate"`
	Failures    int    `json:"failures,omitempty"`
	Divergences int    `json:"divergences,omitempty"`
	Pending     int    `json:"pending,omitempty"`
	Blocking    int    `json:"blocking,omitempty"`
}

// Session says who ran the command: the Anchors session (`ANCHORS_SESSION`), the session of
// whoever hosts the agent, read from the variable the project names, and the machine.
type Session struct {
	Anchors  string `json:"anchors,omitempty"`
	External string `json:"external,omitempty"`
	Host     string `json:"host,omitempty"`
}

// Settings are what the project says of its journal.
type Settings struct {
	Off        bool
	SessionEnv string        // the variable that holds the hosting session's id
	Keep       int           // how many runs are kept; the oldest go first
	MaxAge     time.Duration // a run older than this goes
}

// Defaults: the latest 2000 runs, none older than 30 days.
const (
	DefaultKeep   = 2000
	DefaultMaxAge = 30 * 24 * time.Hour
)

// Dir is where the journal of the project at root lives: inside git's common folder, so
// every worktree writes to the same journal and none of it is in the tree; outside git, in
// the user's cache, by the project's path.
func Dir(root string) string {
	if d := strings.TrimSpace(os.Getenv(DirEnv)); d != "" {
		return d
	}
	if out, err := exec.Command("git", "-C", root, "rev-parse", "--git-common-dir").Output(); err == nil {
		if d := strings.TrimSpace(string(out)); d != "" {
			if !filepath.IsAbs(d) {
				d = filepath.Join(root, d)
			}
			return filepath.Join(d, "anchors", "journal")
		}
	}
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(base, "anchors", "journal", hex.EncodeToString(sum[:8]))
}

// ExternalSessionEnv holds the hosting session's id itself, read when `journal.session_env`
// names no variable or one this environment lacks: a host that opens the agent's session sets it,
// and the repositories need no change.
const ExternalSessionEnv = "ANCHORS_EXTERNAL_SESSION"

// DirEnv names a folder for the journal in place of the usual one: a test, or a machine
// whose git folder is read-only.
const DirEnv = "ANCHORS_JOURNAL_DIR"

// ParentEnv carries, to a command an Anchors command starts, the id of the run that started
// it.
const ParentEnv = "ANCHORS_JOURNAL_PARENT"

// CurrentID is the id of the run under way; empty with none.
func CurrentID() string {
	mu.Lock()
	defer mu.Unlock()
	if current == nil {
		return ""
	}
	return current.ID
}

// current is the run under way in this process, which commands add to.
var (
	mu      sync.Mutex
	current *Run
	curRoot string
	curSet  Settings
)

// Begin opens the run of a command. Nothing is written until End.
func Begin(root, command string, flags, files, steps []string, set Settings, now time.Time) {
	mu.Lock()
	defer mu.Unlock()
	if set.Off {
		current = nil
		return
	}
	host, _ := os.Hostname()
	s := Session{Anchors: strings.TrimSpace(os.Getenv("ANCHORS_SESSION")), Host: host}
	if set.SessionEnv != "" {
		s.External = strings.TrimSpace(os.Getenv(set.SessionEnv))
	}
	if s.External == "" {
		s.External = strings.TrimSpace(os.Getenv(ExternalSessionEnv))
	}
	current = &Run{Protocol: Protocol, ID: newID(now), Parent: strings.TrimSpace(os.Getenv(ParentEnv)), Command: command, Flags: flags, Files: files, Steps: steps,
		StartedAt: now.UTC(), Session: s}
	current.Worktree = root
	curRoot, curSet = root, set
}

// AddFindings records what a gate found in the run under way; nothing without one.
func AddFindings(f GateFindings) {
	mu.Lock()
	defer mu.Unlock()
	if current == nil {
		return
	}
	for i := range current.Findings {
		if current.Findings[i].Gate == f.Gate {
			g := &current.Findings[i]
			g.Failures += f.Failures
			g.Divergences += f.Divergences
			g.Pending += f.Pending
			g.Blocking += f.Blocking
			return
		}
	}
	current.Findings = append(current.Findings, f)
}

// AddWaivers records the gates a run waived, by name.
func AddWaivers(gates ...string) {
	mu.Lock()
	defer mu.Unlock()
	if current == nil {
		return
	}
	current.Waivers = append(current.Waivers, gates...)
}

// AddMarks records what the run's commit message declared, by kind and code.
func AddMarks(marks ...string) {
	mu.Lock()
	defer mu.Unlock()
	if current == nil {
		return
	}
	current.Marks = append(current.Marks, marks...)
}

// End closes the run under way with its exit code and writes it; the journal is then
// trimmed to what the project keeps. A journal that cannot be written costs the command
// nothing: the run is lost, the command's answer is not.
func End(exit int, now time.Time) {
	mu.Lock()
	r, root, set := current, curRoot, curSet
	current = nil
	mu.Unlock()
	if r == nil {
		return
	}
	r.Exit = exit
	r.Result = "ok"
	if exit != 0 {
		r.Result = "failed"
	}
	r.DurationMs = now.Sub(r.StartedAt).Milliseconds()
	if out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD", "--abbrev-ref", "HEAD").Output(); err == nil {
		// The options apply to what follows them: the first HEAD is the commit, the second
		// the branch.
		lines := strings.Fields(string(out))
		if len(lines) == 2 {
			r.Commit, r.Ref = lines[0], lines[1]
		}
	}
	_ = Write(Dir(root), r)
	_ = Trim(Dir(root), set, now)
}

func newID(now time.Time) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return now.UTC().Format("20060102T150405.000000000Z") + "-" + hex.EncodeToString(b)
}

// Write puts one run in the journal folder, as one file of its own: two commands ending at
// once never write the same file.
func Write(dir string, r *Run) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "."+r.ID+".tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, r.ID+".json"))
}

// ids are the runs in the folder, oldest first.
func ids(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() && strings.HasSuffix(n, ".json") && !strings.HasPrefix(n, ".") {
			out = append(out, strings.TrimSuffix(n, ".json"))
		}
	}
	sort.Strings(out)
	return out
}

// Trim drops the runs past what the project keeps: beyond the newest Keep, or older than
// MaxAge.
func Trim(dir string, set Settings, now time.Time) error {
	keep, age := set.Keep, set.MaxAge
	if keep <= 0 {
		keep = DefaultKeep
	}
	if age <= 0 {
		age = DefaultMaxAge
	}
	all := ids(dir)
	cut := now.UTC().Add(-age).Format("20060102T150405.000000000Z")
	for i, id := range all {
		if len(all)-i > keep || id < cut {
			if err := os.Remove(filepath.Join(dir, id+".json")); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

// List is what `anchors journal` answers: the runs after the cursor, oldest first, at most
// limit (0 for all), and the cursor to ask from next time. A cursor older than the oldest
// run kept says some were trimmed before the reader came back: Gap.
type List struct {
	Protocol string `json:"protocol"`
	Cursor   string `json:"cursor"`
	Gap      bool   `json:"gap,omitempty"`
	// Unreadable are the runs whose file does not read as a run: passed over, so one broken
	// file never holds the reader at the same cursor.
	Unreadable []string `json:"unreadable,omitempty"`
	Runs       []Run    `json:"runs"`
}

// Read lists the runs after the cursor ("" for all).
func Read(dir, since string, limit int) (List, error) {
	l := List{Protocol: ListProtocol, Cursor: since, Runs: []Run{}}
	all := ids(dir)
	if since != "" && len(all) > 0 && since < all[0] {
		l.Gap = true
	}
	for _, id := range all {
		if id <= since {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, id+".json"))
		if err != nil {
			if os.IsNotExist(err) {
				continue // trimmed while we read
			}
			return l, err
		}
		var r Run
		if err := json.Unmarshal(b, &r); err != nil {
			l.Unreadable = append(l.Unreadable, id)
			l.Cursor = id
			continue
		}
		l.Runs = append(l.Runs, r)
		l.Cursor = id
		if limit > 0 && len(l.Runs) >= limit {
			break
		}
	}
	return l, nil
}

// Open starts the run of a command in the project at root, reading what the project says of
// its journal: the steps the command is the work of come from the process (`anchors.process/v1`),
// and the files are the arguments and flag values that name a file of the project. A folder
// with no anchors.yaml is no project, and keeps no journal.
func Open(root, command string, flags, values []string, now time.Time) {
	cfg, err := config.Load(filepath.Join(root, config.DefaultFile))
	if err != nil || cfg == nil {
		return
	}
	set := SettingsOf(cfg)
	if set.Off {
		return
	}
	var files []string
	seen := map[string]bool{}
	for _, v := range values {
		if v == "" || strings.HasPrefix(v, "-") {
			continue
		}
		p := v
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		rel, err := filepath.Rel(root, p)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() && !seen[rel] {
			seen[rel] = true
			files = append(files, filepath.ToSlash(rel))
		}
	}
	Begin(root, command, flags, files, StepsOf(root, cfg, command), set, now)
}

// SettingsOf reads the `journal:` block over the defaults.
func SettingsOf(cfg *config.Config) Settings {
	set := Settings{Off: cfg.JournalOff(), Keep: DefaultKeep, MaxAge: DefaultMaxAge}
	if cfg == nil {
		return set
	}
	if j := cfg.Journal; j != nil {
		set.SessionEnv = j.SessionEnv
		if j.Keep > 0 {
			set.Keep = j.Keep
		}
		if d, err := time.ParseDuration(j.MaxAge); err == nil && d > 0 {
			set.MaxAge = d
		}
	}
	return set
}

// StepsOf are the process steps a command is the work of: the steps that fit an action whose
// command, up to its first flag or placeholder, is this one.
func StepsOf(root string, cfg *config.Config, command string) []string {
	r, err := flowx.Read(root, flowx.Options{BeforePlan: cfg.BeforePlanFlows()})
	if err != nil {
		return nil
	}
	var out []string
	for _, c := range flowx.Describe(r).Commands {
		if commandWords(c.Command) == command {
			out = append(out, c.Steps...)
		}
	}
	return out
}

// commandWords is a command line up to its first flag, placeholder or option.
func commandWords(line string) string {
	var words []string
	for _, w := range strings.Fields(line) {
		if strings.HasPrefix(w, "-") || strings.HasPrefix(w, "<") || strings.HasPrefix(w, "[") {
			break
		}
		words = append(words, w)
	}
	return strings.Join(words, " ")
}
