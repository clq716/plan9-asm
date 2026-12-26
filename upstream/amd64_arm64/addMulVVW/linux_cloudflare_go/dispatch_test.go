//go:build amd64

package big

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
	saved0 := support_adx
	defer func() { support_adx = saved0 }()
	for _, path := range []struct {
		name, requires string
		enable         func()
	}{
		{"baseline", "", func() { support_adx = false }},
		{"bmi2_adx", "bmi2 adx", func() { support_adx = true }},
	} {
		t.Run(path.name, func(t *testing.T) {
			for _, feature := range strings.Fields(path.requires) {
				if !available[feature] {
					t.Skipf("missing CPU feature %s", feature)
				}
			}
			path.enable()
			TestImplementation(t)
		})
	}
}
