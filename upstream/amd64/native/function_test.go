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

// In and Out are the CPUID argument/result records used by the assembly
// (arg_Eax/arg_Ecx at +0/+4, ret_Eax/ret_Ebx/ret_Ecx/ret_Edx at +8..+20).
type In struct {
	Eax uint32
	Ecx uint32
}

type Out struct {
	Eax uint32
	Ebx uint32
	Ecx uint32
	Edx uint32
}

// native executes CPUID with EAX/Ecx from In and returns the four registers.
func TestNative(t *testing.T) {
	o0 := native(In{Eax: 0, Ecx: 0})
	if got, want := vendorString(o0.Ebx, o0.Edx, o0.Ecx), cpuVendor(t); got != want {
		t.Fatalf("native(In{Eax:0}) vendor = %q, want %q (/proc/cpuinfo vendor_id)", got, want)
	}
	if o0.Eax < 1 {
		t.Fatalf("native(In{Eax:0}).Eax = %d, want >= 1 (max leaf)", o0.Eax)
	}
	o1 := native(In{Eax: 1})
	if o1.Edx&(1<<26) == 0 {
		t.Fatalf("native(In{Eax:1}).Edx = %#08x, want SSE2 bit 26 set (mandatory on amd64)", o1.Edx)
	}
	flags := cpuFlags(t)
	for _, c := range []struct {
		bit  uint
		name string
		flag string
	}{
		{1, "PCLMULQDQ", "pclmulqdq"},
		{19, "SSE4.1", "sse4_1"},
		{23, "POPCNT", "popcnt"},
		{25, "AES", "aes"},
		{28, "AVX", "avx"},
	} {
		got := o1.Ecx&(1<<c.bit) != 0
		if want := flags[c.flag]; got != want {
			t.Fatalf("native(In{Eax:1}).Ecx bit %d (%s) = %v, want %v (/proc/cpuinfo %s)", c.bit, c.name, got, want, c.flag)
		}
	}
	o7 := native(In{Eax: 7, Ecx: 0})
	for _, c := range leaf7Bits {
		got := o7.Ebx&(1<<c.bit) != 0
		if want := flags[c.flag]; got != want {
			t.Fatalf("native(In{Eax:7}).Ebx bit %d (%s) = %v, want %v (/proc/cpuinfo %s)", c.bit, c.name, got, want, c.flag)
		}
	}
	// The Ecx field is the CPUID sub-leaf selector and must be passed through:
	// leaf 0 ignores the sub-leaf, so every sub-leaf must give leaf 0.
	for sub := uint32(1); sub <= 3; sub++ {
		if o := native(In{Eax: 0, Ecx: sub}); o != o0 {
			t.Fatalf("native(In{Eax:0,Ecx:%d}) = %+v, want %+v", sub, o, o0)
		}
	}
	// Leaf 1 must differ from leaf 0 (different CPUID leaves).
	if o1 == o0 {
		t.Fatalf("native(In{Eax:1}) = %+v, want a record different from leaf 0 %+v", o1, o0)
	}
}

var nativeSink Out

func BenchmarkNative(b *testing.B) {
	in := In{Eax: 1}
	for i := 0; i < b.N; i++ {
		nativeSink = native(in)
	}
}
