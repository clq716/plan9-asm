//go:build amd64

package sm4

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
	saved0, saved1 := useAVX2, useGFNI
	defer func() { useAVX2, useGFNI = saved0, saved1 }()
	for _, path := range []struct {
		name, requires string
		enable         func()
	}{
		{"sse", "sse4_1 pclmulqdq aes", func() { useAVX2, useGFNI = false, false }},
		{"avx2", "avx2 pclmulqdq aes", func() { useAVX2, useGFNI = true, false }},
		{"sse_gfni", "sse4_1 pclmulqdq aes gfni", func() { useAVX2, useGFNI = false, true }},
		{"avx2_gfni", "avx2 pclmulqdq aes gfni", func() { useAVX2, useGFNI = true, true }},
	} {
		t.Run(path.name, func(t *testing.T) {
			for _, feature := range strings.Fields(path.requires) {
				if !available[feature] {
					t.Skipf("missing CPU feature %s", feature)
				}
			}
			path.enable()
			TestBoundaryInputs(t)
			TestEncryptSm4EcbVector(t)
			TestEncryptSm4EcbBlocks(t)
		})
	}
}
