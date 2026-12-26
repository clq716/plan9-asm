package swizzle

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

// haveSSSE3 reads CPUID.1:ECX bit 9 (SSSE3).
func TestHaveSSSE3(t *testing.T) {
	want := cpuFlags(t)["ssse3"]
	if got := haveSSSE3(); got != want {
		t.Fatalf("haveSSSE3() = %v, want %v (CPUID.1:ECX bit 9 vs /proc/cpuinfo ssse3)", got, want)
	}
	for i := 0; i < 3; i++ {
		if got := haveSSSE3(); got != want {
			t.Fatalf("haveSSSE3() call %d = %v, want %v", i, got, want)
		}
	}
}

var ssse3Sink bool

func BenchmarkHaveSSSE3(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ssse3Sink = haveSSSE3()
	}
}
