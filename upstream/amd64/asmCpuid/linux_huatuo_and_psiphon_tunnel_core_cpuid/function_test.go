package cpuid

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

// le32 returns v as 4 little-endian bytes.
func le32(v uint32) []byte { return []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)} }

// vendorString assembles the CPUID leaf 0 vendor string (EBX, EDX, ECX).
func vendorString(ebx, edx, ecx uint32) string {
	return string(append(append(le32(ebx), le32(edx)...), le32(ecx)...))
}

// leaf7Bits maps CPUID.(EAX=7,ECX=0):EBX bits to /proc/cpuinfo flag names.
var leaf7Bits = []struct {
	bit  uint
	name string
	flag string
}{
	{0, "FSGSBASE", "fsgsbase"},
	{3, "BMI1", "bmi1"},
	{5, "AVX2", "avx2"},
	{7, "SMEP", "smep"},
	{8, "BMI2", "bmi2"},
	{9, "ERMS", "erms"},
	{10, "INVPCID", "invpcid"},
	{16, "AVX512F", "avx512f"},
	{18, "RDSEED", "rdseed"},
	{19, "ADX", "adx"},
	{20, "SMAP", "smap"},
	{23, "CLFLUSHOPT", "clflushopt"},
	{29, "SHA", "sha_ni"},
}

// asmCpuid executes CPUID with EAX=op and returns EAX/EBX/ECX/EDX.
func TestAsmCpuid(t *testing.T) {
	eax, ebx, ecx, edx := asmCpuid(0)
	if got, want := vendorString(ebx, edx, ecx), cpuVendor(t); got != want {
		t.Fatalf("asmCpuid(0) vendor = %q, want %q (/proc/cpuinfo vendor_id)", got, want)
	}
	if eax < 1 {
		t.Fatalf("asmCpuid(0) max leaf = %d, want >= 1", eax)
	}
	_, _, ecx1, edx1 := asmCpuid(1)
	if edx1&(1<<26) == 0 {
		t.Fatalf("asmCpuid(1) EDX = %#08x, want SSE2 bit 26 set (mandatory on amd64)", edx1)
	}
	flags := cpuFlags(t)
	for _, c := range []struct {
		bit  uint
		name string
		flag string
	}{
		{1, "PCLMULQDQ", "pclmulqdq"},
		{9, "SSSE3", "ssse3"},
		{19, "SSE4.1", "sse4_1"},
		{23, "POPCNT", "popcnt"},
		{25, "AES", "aes"},
		{28, "AVX", "avx"},
	} {
		got := ecx1&(1<<c.bit) != 0
		if want := flags[c.flag]; got != want {
			t.Fatalf("asmCpuid(1) ECX bit %d (%s) = %v, want %v (/proc/cpuinfo %s)", c.bit, c.name, got, want, c.flag)
		}
	}
	// repeated calls must be stable.
	for i := 0; i < 3; i++ {
		if e2, b2, c2, d2 := asmCpuid(0); e2 != eax || b2 != ebx || c2 != ecx || d2 != edx {
			t.Fatalf("asmCpuid(0) call %d = (%#x,%#x,%#x,%#x), want (%#x,%#x,%#x,%#x)", i, e2, b2, c2, d2, eax, ebx, ecx, edx)
		}
	}
}

var cpuidSink uint32

func BenchmarkAsmCpuid(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _, _, cpuidSink = asmCpuid(0)
	}
}
