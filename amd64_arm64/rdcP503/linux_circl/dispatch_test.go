//go:build amd64

package p503

import (
	"os"
	"strings"
	"testing"
)

// TestDispatchPaths runs the same checks once per CPU dispatch path of the assembly.
// The switches below are read by the assembly and are otherwise never enabled in this package.
func TestDispatchPaths(t *testing.T) {
	info, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Skip("cannot determine CPU capabilities")
	}
	first, _, _ := strings.Cut(string(info), "\n\n")
	available := map[string]bool{}
	for _, feature := range strings.Fields(first) {
		available[feature] = true
	}
	saved0, saved1 := HasBMI2, HasADXandBMI2
	defer func() { HasBMI2, HasADXandBMI2 = saved0, saved1 }()
	for _, path := range []struct {
		name, requires string
		enable         func()
	}{
		{"baseline", "", func() { HasBMI2, HasADXandBMI2 = false, false }},
		{"bmi2", "bmi2", func() { HasBMI2, HasADXandBMI2 = true, false }},
		{"bmi2_adx", "bmi2 adx", func() { HasBMI2, HasADXandBMI2 = true, true }},
	} {
		t.Run(path.name, func(t *testing.T) {
			for _, feature := range strings.Fields(path.requires) {
				if !available[feature] {
					t.Skipf("missing CPU feature %s", feature)
				}
			}
			path.enable()
			TestBoundaryInputs(t)
		})
	}
}
