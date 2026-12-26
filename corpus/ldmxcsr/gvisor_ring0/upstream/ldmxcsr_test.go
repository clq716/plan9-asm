package ring0

import (
	"math"
	"testing"
)

// ldmxcsr loads the SSE control/status word. The rounding control bits (13:14)
// are architecturally observable through the bits of 10.0/3.0.
const mxcsrDefault = 0x1f80

//go:noinline
func quotBits(x, y float64) uint64 {
	return math.Float64bits(x / y)
}

func TestLdmxcsr(t *testing.T) {
	v := uint32(mxcsrDefault)
	ldmxcsr(&v)
	defer ldmxcsr(&v) // restore default
	// RC=00 (nearest): mantissa ends ...AAAB
	nearest := quotBits(10.0, 3.0)
	if nearest != 0x400AAAAAAAAAAAAB {
		t.Fatalf("10.0/3.0 bits = %#x, want 0x400AAAAAAAAAAAAB (RC=nearest)", nearest)
	}
	// RC=11 (toward zero): truncated mantissa ...AAAA
	v = mxcsrDefault | 0x6000
	ldmxcsr(&v)
	trunc := quotBits(10.0, 3.0)
	if trunc != 0x400AAAAAAAAAAAAA {
		t.Fatalf("10.0/3.0 bits = %#x, want 0x400AAAAAAAAAAAAA (RC=toward zero)", trunc)
	}
	// restore and confirm
	v = mxcsrDefault
	ldmxcsr(&v)
	if got := quotBits(10.0, 3.0); got != nearest {
		t.Fatalf("restore failed: %#x", got)
	}
}

func BenchmarkLdmxcsr(b *testing.B) {
	v := uint32(mxcsrDefault)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ldmxcsr(&v)
	}
}
