//go:build amd64

package bytealg

import (
	"os"
	"strings"
	"testing"
)

func TestCPUAVX2FlagOffset(t *testing.T) {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	want := false
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		has := map[string]bool{}
		for _, f := range strings.Fields(line) {
			has[f] = true
		}
		want = has["avx2"] && has["avx"] && has["xsave"]
		break
	}
	if got := cpuAVX2Flag(); got != want {
		t.Fatalf("internal/cpu.X86+%d byte = %v, Linux cpuinfo AVX2 = %v (Go internal/cpu layout mismatch?)", offsetX86HasAVX2, got, want)
	}
}
