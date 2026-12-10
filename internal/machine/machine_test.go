// @anchors
//   code: MCTSM
//   ref: MCHNA

package machine

import "testing"

func TestFreeMemory(t *testing.T) {
	t.Run("MCHNA-B01: The machine's free memory is read", func(t *testing.T) {})
	vm := "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free:                               10.\nPages active:                            999.\nPages inactive:                           20.\nPages speculative:                         2.\n"
	if got := parseVMStat(vm); got != 32*16384 {
		t.Errorf("free, inactive and speculative pages: %d", got)
	}
	if got := parseMeminfo("MemTotal:       16000000 kB\nMemFree:         1000 kB\nMemAvailable:    2048 kB\n"); got != 2048*1024 {
		t.Errorf("MemAvailable in bytes: %d", got)
	}
	if free, ok := FreeMemory(); ok && (free <= 0 || (TotalMemory() > 0 && free > TotalMemory())) {
		t.Errorf("this machine: %d free of %d", free, TotalMemory())
	}
}

func TestThis(t *testing.T) {
	t.Run("MCHNA-B02: The machine is its CPUs and memory", func(t *testing.T) {})
	if m := This(); m.CPUs < 1 || m.Memory != TotalMemory() {
		t.Errorf("this machine: %+v", m)
	}
}

func TestUnreadMemory(t *testing.T) {
	t.Run("MCHNA-E01: Memory the system does not say reads as nothing", func(t *testing.T) {})
	if parseVMStat("nothing here") != 0 || parseMeminfo("MemTotal: 1 kB") != 0 {
		t.Error("no memory lines read as 0")
	}
}
