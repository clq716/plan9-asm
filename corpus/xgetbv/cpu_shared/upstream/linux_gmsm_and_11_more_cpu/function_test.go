package cpu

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

// xgetbv executes XGETBV with ECX=0, i.e. it reads XCR0.
func TestXgetbv(t *testing.T) {
	eax, edx := xgetbv()
	xcr0 := uint64(edx)<<32 | uint64(eax)
	if xcr0&0x3 != 0x3 {
		t.Fatalf("XCR0 = %#x, want bits 0 (x87) and 1 (SSE) set", xcr0)
	}
	flags := cpuFlags(t)
	if got, want := xcr0&(1<<2) != 0, flags["avx"]; got != want {
		t.Fatalf("XCR0 bit 2 (AVX state) = %v, want %v (/proc/cpuinfo avx)", got, want)
	}
	for _, bit := range []uint{5, 6, 7} {
		if got, want := xcr0&(1<<bit) != 0, flags["avx512f"]; got != want {
			t.Fatalf("XCR0 bit %d (AVX-512 state) = %v, want %v (/proc/cpuinfo avx512f)", bit, got, want)
		}
	}
	if edx != 0 {
		t.Fatalf("xgetbv() edx = %#x, want 0 (no XCR0 bits above bit 31 on this CPU)", edx)
	}
	for i := 0; i < 3; i++ {
		if e2, d2 := xgetbv(); e2 != eax || d2 != edx {
			t.Fatalf("xgetbv() call %d = (%#x,%#x), want (%#x,%#x)", i, e2, d2, eax, edx)
		}
	}
}

var xcr0Sink uint64

func BenchmarkXgetbv(b *testing.B) {
	for i := 0; i < b.N; i++ {
		eax, edx := xgetbv()
		xcr0Sink = uint64(edx)<<32 | uint64(eax)
	}
}
