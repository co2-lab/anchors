// @anchors
//   code: LDTSC
//   ref: LDQUS

package load

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/machine"
)

const gb = int64(1) << 30

func lease(id string, cpu float64, mem int64, since time.Time, limit time.Duration) Lease {
	return Lease{ID: id, PID: os.Getpid(), Cost: Cost{CPU: cpu, Memory: mem}, Since: since, Limit: limit.Seconds()}
}

func TestAdmit(t *testing.T) {
	t.Run("LDQUS-B01: A run starts when its cost fits in CPU and memory beside the leases; nothing running admits any cost", func(t *testing.T) {
		now := time.Now()
		capacity := Capacity{CPU: 8, Memory: 16 * gb}
		running := State{Leases: []Lease{lease("a", 4, 6*gb, now, 0)}}
		for _, c := range []struct {
			me   Lease
			want bool
		}{
			{lease("b", 4, 6*gb, now, time.Minute), true},
			{lease("c", 5, 1*gb, now, time.Minute), false},
			{lease("d", 1, 11*gb, now, time.Minute), false},
		} {
			if got := Admit(running, capacity, c.me, now); got != c.want {
				t.Errorf("%s: %v, want %v", c.me.ID, got, c.want)
			}
		}
		if !Admit(State{}, capacity, lease("huge", 32, 64*gb, now, time.Minute), now) {
			t.Errorf("a run costlier than the machine runs alone")
		}
		if !Admit(running, Capacity{CPU: 8}, lease("e", 4, 100*gb, now, time.Minute), now) {
			t.Errorf("an unread memory does not bound the queue")
		}
	})
	t.Run("LDQUS-B02: A run that waited past its limit stops the admission of every run that came after it, until it fits", func(t *testing.T) {
		now := time.Now()
		capacity := Capacity{CPU: 8, Memory: 16 * gb}
		heavy := lease("heavy", 6, 8*gb, now.Add(-10*time.Minute), 5*time.Minute)
		st := State{Leases: []Lease{lease("a", 4, 2*gb, now, 0)}, Waiters: []Lease{heavy}}
		light := lease("light", 1, 1*gb, now.Add(-time.Second), 5*time.Minute)
		if Admit(st, capacity, light, now) {
			t.Errorf("a light run that came after a heavy one past its limit waits")
		}
		heavy.Limit = (time.Hour).Seconds()
		st.Waiters = []Lease{heavy}
		if !Admit(st, capacity, light, now) {
			t.Errorf("within its limit, the heavy run does not hold the others")
		}
		st.Leases = nil
		heavy.Limit = 0
		st.Waiters = []Lease{heavy}
		if !Admit(st, capacity, heavy, now) {
			t.Errorf("the run past its limit starts once it fits")
		}
	})
}

func TestEnabled(t *testing.T) {
	t.Run("LDQUS-B03: The queue admits a project that declares load:, unless $ANCHORS_LOAD turns it off or the run is in CI and load.ci is not set", func(t *testing.T) {
		t.Setenv("CI", "")
		t.Setenv("GITHUB_ACTIONS", "")
		t.Setenv("ANCHORS_LOAD", "")
		w := &config.Workload{}
		if Enabled(nil) || !Enabled(w) {
			t.Errorf("declared or not")
		}
		t.Setenv("ANCHORS_LOAD", "off")
		if Enabled(w) {
			t.Errorf("turned off")
		}
		t.Setenv("ANCHORS_LOAD", "")
		t.Setenv("GITHUB_ACTIONS", "true")
		if Enabled(w) || !Enabled(&config.Workload{CI: true}) {
			t.Errorf("in CI only when asked")
		}
	})
}

func TestCapacity(t *testing.T) {
	t.Run("LDQUS-B04: The capacity is the machine's CPUs and memory minus a reserve, or what $ANCHORS_LOAD_CAPACITY says", func(t *testing.T) {
		t.Setenv("ANCHORS_LOAD_CAPACITY", "")
		c := MachineCapacity()
		if c.CPU < 1 || (machine.TotalMemory() > 0 && (c.Memory <= 0 || c.Memory >= machine.TotalMemory())) {
			t.Errorf("detected: %+v of %d", c, machine.TotalMemory())
		}
		t.Setenv("ANCHORS_LOAD_CAPACITY", "cpu=3,memory=4GB")
		if c := MachineCapacity(); c.CPU != 3 || c.Memory != 4*gb {
			t.Errorf("set: %+v", c)
		}
		if _, err := ParseCapacity("cores=3"); err == nil {
			t.Errorf("an unknown part is refused")
		}
		if Size(6*gb) != "6GB" || Size(3*gb/2) != "1.5GB" || Size(0) != "—" {
			t.Errorf("sizes: %s %s %s", Size(6*gb), Size(3*gb/2), Size(0))
		}
	})
}

func TestAcquire(t *testing.T) {
	t.Run("LDQUS-B05: Runs share the machine's leases: a run that does not fit waits, saying for what, until a lease is released", func(t *testing.T) {
		t.Setenv("ANCHORS_LOAD_DIR", t.TempDir())
		t.Setenv("ANCHORS_LOAD_CAPACITY", "cpu=4,memory=8GB")
		prev := pollEvery
		pollEvery = 20 * time.Millisecond
		t.Cleanup(func() { pollEvery = prev })
		first, err := Acquire(Request{Project: "/p/app", Task: "test unit", Level: "heavy", Cost: Cost{CPU: 3, Memory: 6 * gb}, WaitLimit: time.Minute})
		if err != nil {
			t.Fatal(err)
		}
		st, _ := Read()
		if len(st.Leases) != 1 || st.Leases[0].Task != "test unit" {
			t.Fatalf("the lease is recorded: %+v", st)
		}
		said := make(chan string, 1)
		done := make(chan struct{})
		go func() {
			second, _ := Acquire(Request{Project: "/p/web", Task: "mutation unit", Level: "medium", Cost: Cost{CPU: 2, Memory: 2 * gb}, WaitLimit: time.Minute,
				Notify: func(s string) {
					select {
					case said <- s:
					default:
					}
				}})
			second()
			close(done)
		}()
		select {
		case s := <-said:
			if !strings.Contains(s, "web mutation unit (medium") || !strings.Contains(s, "held by app test unit (heavy") {
				t.Errorf("the wait says for what: %s", s)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the second run should wait")
		}
		if st, _ := Read(); len(st.Waiters) != 1 {
			t.Errorf("the waiting run is recorded: %+v", st)
		}
		first()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("the released lease admits the waiting run")
		}
		if st, _ := Read(); len(st.Leases)+len(st.Waiters) != 0 {
			t.Errorf("everything released: %+v", st)
		}
	})
	t.Run("LDQUS-B06: A lease whose process died is reclaimed", func(t *testing.T) {
		t.Setenv("ANCHORS_LOAD_DIR", t.TempDir())
		t.Setenv("ANCHORS_LOAD_CAPACITY", "cpu=4,memory=8GB")
		dead := Lease{ID: "x", PID: 999999, Cost: Cost{CPU: 4, Memory: 8 * gb}, Since: time.Now()}
		if err := update(func(st *State) { st.Leases = append(st.Leases, dead) }); err != nil {
			t.Fatal(err)
		}
		release, err := Acquire(Request{Task: "test", Cost: Cost{CPU: 4, Memory: 8 * gb}, WaitLimit: time.Minute})
		if err != nil {
			t.Fatal(err)
		}
		release()
	})
}

func TestMachineConfig(t *testing.T) {
	t.Run("LDQUS-B07: The machine says, per class of command, how it queues", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	var mc MachineConfig
	mc.Queue.Classes = map[string]ClassRule{"check": {Mode: ModeAuto, After: "2m", CPU: "400%", Memory: "4GB"}}
	if err := SaveMachine(mc); err != nil {
		t.Fatal(err)
	}
	back, err := LoadMachine()
	if err != nil {
		t.Fatal(err)
	}
	if r := back.Rule("check"); r.Mode != ModeAuto || r.Slots != 1 {
		t.Errorf("auto, one slot: %+v", r)
	}
	if after, cpu, mem, _ := back.Rule("check").Thresholds(); after != 2*time.Minute || cpu != 400 || mem != 4*gb {
		t.Errorf("thresholds: %v %v %v", after, cpu, mem)
	}
	if r := back.Rule("test"); r.Mode != ModeNever || r.Slots != 1 {
		t.Errorf("not given: never, one slot: %+v", r)
	}
	for body, want := range map[string]string{
		"queue:\n  classes:\n    lint: {mode: always}\n":           `"lint" is no class`,
		"queue:\n  classes:\n    check: {mode: soon}\n":            "write always, auto or never",
		"queue:\n  classes:\n    check: {mode: auto}\n":            "give at least one",
		"queue:\n  classes:\n    check: {mode: auto, cpu: lots}\n": "cpu",
		"queue:\n  other: 1\n":                                     "other",
	} {
		if err := os.WriteFile(MachineFile(), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadMachine(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", body, err, want)
		}
	}
}

func TestAlwaysWaits(t *testing.T) {
	t.Run("LDQUS-B08: A class that always queues waits for its slot", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	t.Setenv("ANCHORS_LOAD", "")
	t.Setenv(heldEnv, "")
	pollEvery = 10 * time.Millisecond
	var mc MachineConfig
	mc.Queue.Classes = map[string]ClassRule{"map-build": {Mode: ModeAlways}}
	_ = SaveMachine(mc)
	release, err := AcquireClass(ClassRequest{Class: "map-build", Project: "/p/a", Command: "map build"})
	if err != nil {
		t.Fatal(err)
	}
	_ = os.Setenv(heldEnv, "") // a second process: it holds nothing
	st, _ := Read()
	if len(st.Leases) != 1 || !st.Leases[0].Heavy || st.Leases[0].Class != "map-build" {
		t.Fatalf("the slot is held: %+v", st.Leases)
	}
	now := time.Now()
	other := Lease{ID: "x", Class: "map-build", Since: now}
	if AdmitClass(st, mc.Rule("map-build"), other) {
		t.Error("a full class admits no one")
	}
	early := State{Waiters: []Lease{{ID: "w", Class: "map-build", Since: now.Add(-time.Second)}}}
	if AdmitClass(early, mc.Rule("map-build"), other) {
		t.Error("a run that waited longer goes first")
	}
	f := fullOf(st, other)
	if line := waitingLine(f); !strings.Contains(line, "waiting for map-build") || !strings.Contains(line, "a `map build`") {
		t.Errorf("says who holds it: %q", line)
	}
	done := make(chan []string)
	go func() {
		var said []string
		r2, _ := AcquireClass(ClassRequest{Class: "map-build", Project: "/p/b", Command: "map build", Notify: func(s string) { said = append(said, s) }})
		r2()
		done <- said
	}()
	time.Sleep(100 * time.Millisecond)
	if st, _ := Read(); len(st.Waiters) != 1 {
		t.Errorf("recorded as waiting: %+v", st.Waiters)
	}
	release()
	select {
	case said := <-done:
		if len(said) == 0 || !strings.Contains(said[0], "held by a") {
			t.Errorf("it said who held the class: %v", said)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a released slot admits the waiter")
	}
}

func TestAutoTurnsHeavy(t *testing.T) {
	t.Run("LDQUS-B09: An auto class takes its slot once a run turns heavy", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	t.Setenv("ANCHORS_LOAD", "")
	t.Setenv(heldEnv, "")
	pollTree = 20 * time.Millisecond
	var mc MachineConfig
	mc.Queue.Classes = map[string]ClassRule{"check": {Mode: ModeAuto, After: "50ms"}}
	_ = SaveMachine(mc)
	said := make(chan string, 1)
	release, err := AcquireClass(ClassRequest{Class: "check", Project: "/p/a", Command: "check --all", Notify: func(s string) { said <- s }})
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if st, _ := Read(); len(st.Leases) != 1 || st.Leases[0].Heavy {
		t.Fatalf("starts light: %+v", st.Leases)
	}
	select {
	case s := <-said:
		if !strings.Contains(s, "turned heavy") {
			t.Errorf("says it: %q", s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("past its time it turns heavy")
	}
	st, _ := Read()
	if !st.Leases[0].Heavy || AdmitClass(st, mc.Rule("check"), Lease{ID: "n", Class: "check", Since: time.Now()}) {
		t.Errorf("heavy, it holds the slot: %+v", st.Leases)
	}
	ps := "  10     1  50.0  1024\n  11    10  120.5  2048\n  12    11  10.0  1024\n  13     1  300.0  9999\n"
	if cpu, mem := sumTree(ps, 10); cpu != 180.5 || mem != 4096*1024 {
		t.Errorf("the tree of 10: %v %v", cpu, mem)
	}
	if why := heavyBecause(time.Second, 0, 0, 0, os.Getpid()); why != "" {
		t.Errorf("no limit, never heavy: %q", why)
	}
}

func TestTryAndOff(t *testing.T) {
	t.Run("LDQUS-B10: A run can leave a full class at once, or run holding its slot", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	t.Setenv(heldEnv, "")
	t.Setenv("ANCHORS_LOAD", "")
	var mc MachineConfig
	mc.Queue.Classes = map[string]ClassRule{"check": {Mode: ModeAlways}}
	_ = SaveMachine(mc)
	release, _ := AcquireClass(ClassRequest{Class: "check", Project: "/p/a", Command: "check --all"})
	defer release()
	if !held("check") {
		t.Error("the holder's children see the class held")
	}
	if r, err := AcquireClass(ClassRequest{Class: "check", Project: "/p/a", Command: "check"}); err != nil {
		t.Errorf("a child does not wait for its parent: %v", err)
	} else {
		r()
	}
	_ = os.Setenv(heldEnv, "")
	t.Setenv("ANCHORS_LOAD", "try")
	_, err := AcquireClass(ClassRequest{Class: "check", Project: "/p/b", Command: "check"})
	full, ok := err.(ErrFull)
	if !ok || full.Full.Class != "check" || full.Full.Holder.Command != "check --all" || !strings.Contains(err.Error(), `"anchors:queue":"full"`) {
		t.Fatalf("try leaves, naming the holder: %v", err)
	}
	if st, _ := Read(); len(st.Waiters) != 0 {
		t.Errorf("try records no waiter: %+v", st.Waiters)
	}
	if ExitFull != 75 {
		t.Error("EX_TEMPFAIL")
	}
	t.Setenv("ANCHORS_LOAD", "off")
	r, err := AcquireClass(ClassRequest{Class: "check", Project: "/p/c", Command: "check --index"})
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := Read(); len(st.Leases) != 2 {
		t.Errorf("off runs at once, holding its slot: %+v", st.Leases)
	}
	r()
	if r, err := AcquireClass(ClassRequest{Class: "test", Project: "/p/c", Command: "test"}); err != nil {
		t.Errorf("a never class: %v", err)
	} else {
		r()
	}
}
