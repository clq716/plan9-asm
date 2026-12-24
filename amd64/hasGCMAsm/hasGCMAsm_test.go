package aes

import (
	"os"
	"strings"
	"testing"
)

// cpuFlags extracts the CPU feature flags from /proc/cpuinfo.
func cpuFlags() map[string]bool {
	m := map[string]bool{}
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return m
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "flags") {
			for _, f := range strings.Fields(line) {
				m[f] = true
			}
			break
		}
	}
	return m
}

// TestHasGCMAsm: the asm returns leaf-1 ECX bit 25 (PCLMUL) & bit 1 (AES-NI).
// Expectation is derived from the same bits in /proc/cpuinfo.
func TestHasGCMAsm(t *testing.T) {
	f := cpuFlags()
	want := f["aes"] && f["pclmulqdq"]
	got := hasGCMAsm()
	if got != want {
		t.Fatalf("hasGCMAsm = %v, want %v (cpuinfo aes=%v pclmulqdq=%v)", got, want, f["aes"], f["pclmulqdq"])
	}
}

func BenchmarkHasGCMAsm(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = hasGCMAsm()
	}
}
