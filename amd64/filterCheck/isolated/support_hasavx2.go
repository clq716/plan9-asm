//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

import (
	"os"
	"strings"
)

// hasAVX2 mirrors upstream block_amd64.go var hasAVX2 = cpu.X86.HasAVX2,
// detected here from Linux /proc/cpuinfo so the test package has no external
// dependency. Tests flip it to exercise both the AVX2 and fallback branches.
var hasAVX2 = detectAVX2()

func detectAVX2() bool {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		for _, f := range strings.Fields(line) {
			if f == "avx2" {
				return true
			}
		}
		return false
	}
	return false
}
