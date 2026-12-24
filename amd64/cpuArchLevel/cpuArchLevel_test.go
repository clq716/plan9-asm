package cpu

import (
	"os"
	"strings"
	"testing"
)

// vendorID reads the CPU vendor from /proc/cpuinfo (Linux remote hosts).
func vendorID() string {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "vendor_id") {
			f := strings.Fields(line)
			if len(f) >= 3 {
				return f[2]
			}
		}
	}
	return ""
}

// TestCpuArchLevel: the assembly gates on the GenuineIntel vendor id
// (0x756e6547/0x49656e69/0x6c65746e). Non-Intel CPUs must return 0;
// Intel CPUs must return a level in [1,4] and be stable across calls.
func TestCpuArchLevel(t *testing.T) {
	got := cpuArchLevel()
	if vendorID() != "GenuineIntel" {
		if got != 0 {
			t.Fatalf("vendor %q: cpuArchLevel = %d, want 0", vendorID(), got)
		}
		return
	}
	if got < 1 || got > 4 {
		t.Fatalf("Intel CPU: cpuArchLevel = %d, want 1..4", got)
	}
	if again := cpuArchLevel(); again != got {
		t.Fatalf("cpuArchLevel not stable: %d then %d", got, again)
	}
}

func BenchmarkCpuArchLevel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = cpuArchLevel()
	}
}
