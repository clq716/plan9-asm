//go:build amd64

package bytealg

import (
	"os"
	"strings"
	"testing"
)

func TestCPUFlagOffset(t *testing.T) {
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
		want = has["sse4_2"]
		break
	}
	if got := cpuFlagByte(); got != want {
		t.Fatalf("internal/cpu.X86+97 byte = %v, Linux cpuinfo sse4_2 = %v (Go internal/cpu layout mismatch?)", got, want)
	}
}
