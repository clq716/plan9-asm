package bytestreamsplit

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
	saved0 := decodeDoubleHasAVX512
	defer func() { decodeDoubleHasAVX512 = saved0 }()
	for _, path := range []struct {
		name, requires string
		enable         func()
	}{
		{"baseline", "", func() { decodeDoubleHasAVX512 = false }},
		{"avx512", "avx512vbmi avx512f avx512vl avx512bw avx512dq", func() { decodeDoubleHasAVX512 = true }},
	} {
		t.Run(path.name, func(t *testing.T) {
			for _, feature := range strings.Fields(path.requires) {
				if !available[feature] {
					t.Skipf("missing CPU feature %s", feature)
				}
			}
			path.enable()
			TestDecodeDouble(t)
		})
	}
}
