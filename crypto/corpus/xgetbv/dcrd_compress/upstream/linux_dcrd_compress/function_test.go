package compress

import (
	"os"
	"strings"
	"testing"
)

// cpuFlags returns the CPU feature flags the kernel reports in /proc/cpuinfo.
// The kernel derives them from CPUID (and XCR0), so they are an independent
// reference for the XGETBV state bits checked here.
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

// xgetbv executes XGETBV with ECX=0 and returns the low 32 bits of XCR0.
func TestXgetbv(t *testing.T) {
	eax := xgetbv()
	if eax&0x3 != 0x3 {
		t.Fatalf("XCR0 low = %#x, want bits 0 (x87) and 1 (SSE) set", eax)
	}
	flags := cpuFlags(t)
	if got, want := eax&(1<<2) != 0, flags["avx"]; got != want {
		t.Fatalf("XCR0 bit 2 (AVX state) = %v, want %v (/proc/cpuinfo avx)", got, want)
	}
	for _, bit := range []uint{5, 6, 7} {
		if got, want := eax&(1<<bit) != 0, flags["avx512f"]; got != want {
			t.Fatalf("XCR0 bit %d (AVX-512 state) = %v, want %v (/proc/cpuinfo avx512f)", bit, got, want)
		}
	}
	for i := 0; i < 3; i++ {
		if e2 := xgetbv(); e2 != eax {
			t.Fatalf("xgetbv() call %d = %#x, want %#x", i, e2, eax)
		}
	}
}

var xcr0Sink uint32

func BenchmarkXgetbv(b *testing.B) {
	for i := 0; i < b.N; i++ {
		xcr0Sink = xgetbv()
	}
}
