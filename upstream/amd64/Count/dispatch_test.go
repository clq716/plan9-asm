package bytealg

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
	saved0, saved1 := hasAVX2, hasAVX512Count
	defer func() { hasAVX2, hasAVX512Count = saved0, saved1 }()
	for _, path := range []struct {
		name, requires string
		enable         func()
	}{
		{"baseline", "", func() { hasAVX2, hasAVX512Count = false, false }},
		{"avx2", "avx2", func() { hasAVX2, hasAVX512Count = true, false }},
		{"avx512", "avx2 avx512f avx512vl avx512bw avx512dq", func() { hasAVX2, hasAVX512Count = true, true }},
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
