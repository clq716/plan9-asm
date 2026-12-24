package roaring

import (
	"os"
	"strings"
	"testing"
)

// cpuHasAVX2FromProc is an independent Linux-side check of the feature the
// target reports; it reads /proc/cpuinfo rather than calling the target again.
func cpuHasAVX2FromProc(t *testing.T) bool {
	t.Helper()
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		fields := strings.Fields(line)
		has := map[string]bool{}
		for _, f := range fields {
			has[f] = true
		}
		// Linux reports avx/avx2 only after the kernel has enabled the XMM/YMM
		// XCR0 state; xsave is the corresponding cpuinfo flag here (this CPU
		// does not print a separate "osxsave" flag).
		return has["avx2"] && has["avx"] && has["xsave"]
	}
	t.Fatalf("no flags line in /proc/cpuinfo")
	return false
}

func TestHasAVX2(t *testing.T) {
	got := _hasAVX2()
	want := cpuHasAVX2FromProc(t)
	if got != want {
		t.Fatalf("_hasAVX2() = %v, independent /proc/cpuinfo detection = %v", got, want)
	}
	// Repeated calls must be stable (pure CPUID/XGETBV query).
	for i := 0; i < 3; i++ {
		if v := _hasAVX2(); v != got {
			t.Fatalf("call %d: _hasAVX2() = %v, want %v", i, v, got)
		}
	}
}

func BenchmarkHasAVX2(b *testing.B) {
	var v bool
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v = _hasAVX2()
	}
	sink = v
}

var sink bool
