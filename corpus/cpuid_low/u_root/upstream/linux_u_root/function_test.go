package cpuid

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// cpuinfoField returns the first value of key in /proc/cpuinfo, which the kernel
// derives from the very CPUID leaves cpuid_low reads.
func cpuinfoField(t *testing.T, key string) string {
	t.Helper()
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	t.Fatalf("/proc/cpuinfo has no %q field", key)
	return ""
}

func cpuinfoInt(t *testing.T, key string) int {
	t.Helper()
	v := cpuinfoField(t, key)
	n, err := strconv.Atoi(v)
	if err != nil {
		t.Fatalf("/proc/cpuinfo %s = %q: %v", key, v, err)
	}
	return n
}

// vendorString assembles the 12 vendor bytes CPUID leaf 0 returns in
// EBX, EDX, ECX (in that order).
func vendorString(ebx, edx, ecx uint32) string {
	b := make([]byte, 0, 12)
	for _, reg := range []uint32{ebx, edx, ecx} {
		b = append(b, byte(reg), byte(reg>>8), byte(reg>>16), byte(reg>>24))
	}
	return string(b)
}

func TestCPUIDLowLeaf0Vendor(t *testing.T) {
	eax, ebx, ecx, edx := cpuid_low(0, 0)
	if eax == 0 {
		t.Fatal("leaf 0 reported a maximum leaf of 0")
	}
	vendor := vendorString(ebx, edx, ecx)
	switch vendor {
	case "GenuineIntel", "AuthenticAMD", "CentaurHauls", "HygonGenuine":
	default:
		t.Fatalf("leaf 0 vendor = %q, want a known x86 vendor string", vendor)
	}
	if want := cpuinfoField(t, "vendor_id"); vendor != want {
		t.Fatalf("leaf 0 vendor = %q, want %q from /proc/cpuinfo", vendor, want)
	}
	// The leaf is read-only state: a second call must agree with the first.
	eax2, ebx2, ecx2, edx2 := cpuid_low(0, 0)
	if eax2 != eax || ebx2 != ebx || ecx2 != ecx || edx2 != edx {
		t.Fatalf("second leaf 0 call = (%d, %d, %d, %d), want (%d, %d, %d, %d)",
			eax2, ebx2, ecx2, edx2, eax, ebx, ecx, edx)
	}
}

// Leaf 1 EAX encodes stepping, model and family; the kernel publishes the
// decoded values in /proc/cpuinfo, which gives an independent expectation.
func TestCPUIDLowLeaf1MatchesCPUInfo(t *testing.T) {
	eax, _, _, _ := cpuid_low(1, 0)

	stepping := eax & 0xf
	baseFamily := (eax >> 8) & 0xf
	baseModel := (eax >> 4) & 0xf
	extFamily := (eax >> 20) & 0xff
	extModel := (eax >> 16) & 0xf

	family := baseFamily
	if baseFamily == 0xf {
		family = baseFamily + extFamily
	}
	model := baseModel
	if baseFamily == 6 || baseFamily == 0xf {
		model = baseModel + (extModel << 4)
	}

	if got, want := int(stepping), cpuinfoInt(t, "stepping"); got != want {
		t.Fatalf("stepping = %d, want %d from /proc/cpuinfo", got, want)
	}
	if got, want := int(family), cpuinfoInt(t, "cpu family"); got != want {
		t.Fatalf("family = %d, want %d from /proc/cpuinfo", got, want)
	}
	if got, want := int(model), cpuinfoInt(t, "model"); got != want {
		t.Fatalf("model = %d, want %d from /proc/cpuinfo", got, want)
	}
}

func TestCPUIDLowExtendedLeaves(t *testing.T) {
	maxLeaf, _, _, _ := cpuid_low(0, 0)
	if maxLeaf < 1 {
		t.Fatalf("maximum basic leaf = %d, want at least 1", maxLeaf)
	}
	maxExt, _, _, _ := cpuid_low(0x80000000, 0)
	if maxExt < 0x80000004 {
		t.Fatalf("maximum extended leaf = %#x, want at least 0x80000004 for the brand string", maxExt)
	}
	// Leaves 0x80000002..4 hold the 48 byte processor brand string.
	var brand [48]byte
	for i, leaf := range []uint32{0x80000002, 0x80000003, 0x80000004} {
		eax, ebx, ecx, edx := cpuid_low(leaf, 0)
		for j, reg := range []uint32{eax, ebx, ecx, edx} {
			for k := 0; k < 4; k++ {
				brand[i*16+j*4+k] = byte(reg >> (8 * k))
			}
		}
	}
	if strings.TrimSpace(string(brand[:])) == "" {
		t.Fatal("processor brand string is empty")
	}
}

func BenchmarkCPUIDLow(b *testing.B) {
	var sink uint32
	for i := 0; i < b.N; i++ {
		sink, _, _, _ = cpuid_low(0, 0)
	}
	if sink == 0 {
		b.Fatal("leaf 0 maximum leaf = 0")
	}
}
