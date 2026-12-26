package xor

import (
	"os"
	"strings"
	"testing"
)

// cpuFlags returns the CPU feature flags the kernel reports in /proc/cpuinfo.
// The kernel derives them from CPUID, so they are an independent reference for
// the CPUID bit tests in this package.
func cpuFlags(t testing.TB) map[string]bool {
	t.Helper()
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	flags := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		i := strings.Index(line, ":")
		if i < 0 {
			continue
		}
		for _, f := range strings.Fields(line[i+1:]) {
			flags[f] = true
		}
		break
	}
	if len(flags) == 0 {
		t.Fatal("no flags line in /proc/cpuinfo")
	}
	return flags
}

// cpuVendor returns the vendor_id the kernel reports in /proc/cpuinfo.
func cpuVendor(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "vendor_id") {
			i := strings.Index(line, ":")
			if i >= 0 {
				return strings.TrimSpace(line[i+1:])
			}
		}
	}
	t.Fatal("no vendor_id line in /proc/cpuinfo")
	return ""
}

// hasSSE2 reads CPUID.1:EDX bit 26. SSE2 is architecturally mandatory on
// amd64, so the expected value is true regardless of the machine.
func TestHasSSE2(t *testing.T) {
	if got := hasSSE2(); !got {
		t.Fatalf("hasSSE2() = %v, want true (SSE2 is mandatory on amd64)", got)
	}
	if want := cpuFlags(t)["sse2"]; hasSSE2() != want {
		t.Fatalf("hasSSE2() = %v, want %v (/proc/cpuinfo sse2)", hasSSE2(), want)
	}
}

var sse2Sink bool

func BenchmarkHasSSE2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sse2Sink = hasSSE2()
	}
}
