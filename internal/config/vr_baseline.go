// @anchors
//   code: VBCVR
//   ref: VRBSN

package config

import (
	"fmt"
	"path"
	"strings"
)

// DefaultVRBaseline is the name of a visual baseline when the project declares none:
// `Button.BUTTN-VR-S01.png` beside `Button.tsx`.
const DefaultVRBaseline = "{unit}.{code}-VR-{state}"

// VRBaselineTemplate is the name the project gives its visual baselines
// (`derived.vr_baseline`), or the default. The tool that writes them decides the name: one
// test runner turns the dot into a hyphen unless the name is handed as an array (reported
// from a project), and the project says which form it keeps.
func (c *Config) VRBaselineTemplate() string {
	if c == nil || c.Derived == nil || strings.TrimSpace(c.Derived.VRBaseline) == "" {
		return DefaultVRBaseline
	}
	return c.Derived.VRBaseline
}

// BaselineStem is the name a baseline of a state starts with, beside the unit: the unit's
// path without its extension (`src/Button`), its code and the state. A variant and the image
// extension follow it (`-dark.png`). With no state, it is the prefix every state's baseline
// shares — the template up to `{state}`, without the separator before it.
func (c *Config) BaselineStem(unitStem, code, state string) string {
	t := c.VRBaselineTemplate()
	if state == "" {
		t = strings.TrimRight(strings.TrimSuffix(t, "{state}"), "-._")
	}
	name := strings.NewReplacer("{unit}", path.Base(unitStem), "{code}", code, "{state}", state).Replace(t)
	if dir := path.Dir(unitStem); dir != "." {
		return dir + "/" + name
	}
	return name
}

// validateVRBaseline refuses a name the gates could not read a baseline's state from: each
// placeholder once, `{state}` last — a variant and the extension follow it —, and no folder,
// since the baseline lives beside its unit.
func validateVRBaseline(t string) error {
	if strings.TrimSpace(t) == "" {
		return nil
	}
	for _, p := range []string{"{unit}", "{code}", "{state}"} {
		if strings.Count(t, p) != 1 {
			return fmt.Errorf("`derived.vr_baseline` %q must hold %s once: the gates read the unit, the code and the state from a baseline's name (default %q)", t, p, DefaultVRBaseline)
		}
	}
	if !strings.HasSuffix(t, "{state}") {
		return fmt.Errorf("`derived.vr_baseline` %q must end with {state}: a variant and the image extension follow it (default %q)", t, DefaultVRBaseline)
	}
	if strings.ContainsAny(strings.NewReplacer("{unit}", "", "{code}", "", "{state}", "").Replace(t), "/\\*?[]{},") {
		return fmt.Errorf("`derived.vr_baseline` %q may hold no folder and no glob character: the baseline lives beside its unit (default %q)", t, DefaultVRBaseline)
	}
	return nil
}
