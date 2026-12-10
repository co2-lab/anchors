// @anchors
//   code: LMTSL
//   ref: LMTSI

package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func readLimit(t *testing.T, src string) Limit {
	t.Helper()
	var v struct {
		L Limit `yaml:"l"`
	}
	if err := yaml.Unmarshal([]byte(src), &v); err != nil {
		t.Fatal(err)
	}
	return v.L
}

const tiered = "l:\n  - when: {cpus: \"<=2\"}\n    value: 1\n  - when: {cpus: \">6\"}\n    value: 4\n  - value: 2\n"

func TestLimit_readsAndWrites(t *testing.T) {
	t.Run("LMTSI-B01: A limit reads as one value or as tiers, and writes back as written", func(t *testing.T) {})
	one := readLimit(t, "l: 4GB\n")
	if out, _ := yaml.Marshal(struct {
		L Limit `yaml:"l"`
	}{one}); strings.TrimSpace(string(out)) != "l: 4GB" {
		t.Errorf("one value back as one value: %s", out)
	}
	tiers := readLimit(t, tiered)
	out, _ := yaml.Marshal(struct {
		L Limit `yaml:"l"`
	}{tiers})
	if len(tiers.Tiers) != 3 || !strings.Contains(string(out), "cpus: <=2") || !strings.Contains(string(out), "value: \"4\"") {
		t.Errorf("tiers back as tiers: %s", out)
	}
}

func TestLimit_picksTheTier(t *testing.T) {
	t.Run("LMTSI-B02: The first tier that holds for the machine is the one", func(t *testing.T) {})
	l := readLimit(t, tiered)
	for _, c := range []struct {
		cpus float64
		want float64
		tier string
	}{{2, 1, "cpus <=2"}, {4, 2, "default"}, {8, 4, "cpus >6"}} {
		got, tier, ok := l.Count(Machine{CPUs: c.cpus}, c.cpus)
		if !ok || got != c.want || tier != c.tier {
			t.Errorf("%v CPUs: %v %q %v, want %v %q", c.cpus, got, tier, ok, c.want, c.tier)
		}
	}
	none := readLimit(t, "l:\n  - when: {memory: \">=64GB\"}\n    value: 3\n")
	if _, _, ok := none.Count(Machine{CPUs: 4, Memory: 16 << 30}, 4); ok {
		t.Error("no tier for this machine: not set here")
	}
}

func TestLimit_values(t *testing.T) {
	t.Run("LMTSI-B03: A value reads as a count or as bytes, plainly or as a share", func(t *testing.T) {})
	m := Machine{CPUs: 8, Memory: 16 << 30}
	if v, _, _ := Single("2").Count(m, m.CPUs); v != 2 {
		t.Errorf("2 is 2: %v", v)
	}
	if v, _, _ := Single("50%").Count(m, m.CPUs); v != 4 {
		t.Errorf("50%% of 8 CPUs is 4: %v", v)
	}
	if v, _, _ := Single("4GB").Bytes(m, m.Memory); v != 4<<30 {
		t.Errorf("4GB: %v", v)
	}
	if v, _, _ := Single("25%").Bytes(m, m.Memory); v != 4<<30 {
		t.Errorf("25%% of 16 GB is 4 GB: %v", v)
	}
}

func TestLimit_refused(t *testing.T) {
	t.Run("LMTSI-E01: A limit that does not read refuses the configuration", func(t *testing.T) {})
	for _, src := range []string{
		"l:\n  - when: {cpus: \">2\"}\n",
		"l: half%\n",
		"l:\n  - when: {}\n    value: 1\n",
		"l:\n  - when: {cpus: \">many\"}\n    value: 1\n",
	} {
		if err := validateLimit("x", readLimit(t, src), "count"); err == nil {
			t.Errorf("%q must be refused", src)
		}
	}
	var v struct {
		L Limit `yaml:"l"`
	}
	if err := yaml.Unmarshal([]byte("l: {a: 1}\n"), &v); err == nil {
		t.Error("a mapping is neither a value nor tiers")
	}
}
