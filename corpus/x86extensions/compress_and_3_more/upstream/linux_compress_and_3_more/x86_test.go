//go:build amd64 && !noasm && gc

// Test of the CPUID probe x86extensions() (bmi1, bmi2). Expectation fixed for
// the verification host: a BMI1/BMI2-capable amd64 CPU (Intel Haswell or
// newer / AMD Excavator or newer), so both flags must be true; the probe is
// also required to be side-effect free and deterministic.
package cpuinfo

import "testing"

func TestX86ExtensionsBMI(t *testing.T) {
	bmi1, bmi2 := x86extensions()
	if !bmi1 {
		t.Errorf("bmi1 = false, want true (verification host is Haswell-class or newer)")
	}
	if !bmi2 {
		t.Errorf("bmi2 = false, want true (verification host is Haswell-class or newer)")
	}
}

func TestX86ExtensionsDeterministic(t *testing.T) {
	b1a, b2a := x86extensions()
	b1b, b2b := x86extensions()
	if b1a != b1b || b2a != b2b {
		t.Errorf("probe not deterministic: (%v,%v) vs (%v,%v)", b1a, b2a, b1b, b2b)
	}
}

func BenchmarkX86Extensions(b *testing.B) {
	for i := 0; i < b.N; i++ {
		x86extensions()
	}
}
