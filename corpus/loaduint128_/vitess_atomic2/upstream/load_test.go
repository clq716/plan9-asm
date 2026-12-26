//go:build amd64 || arm64

// Test of loadUint128_ (vitess atomic2): reads the 128 bits at *pp and
// returns them as (low word as unsafe.Pointer, high word as uint64). The
// amd64 kernel uses LOCK CMPXCHG16B with a zeroed comparand, so it also
// clears the memory; the arm64 kernel uses LDAXP, which leaves it intact.
package atomic2

import (
	"math/rand"
	"testing"
	"unsafe"
)

func TestLoadUint128(t *testing.T) {
	prng := rand.New(rand.NewSource(22))
	for i := 0; i < 64; i++ {
		raw := make([]uint64, 4)
		off := (16 - int(uintptr(unsafe.Pointer(&raw[0]))%16) / 8) % 2
		v := raw[off : off+2 : off+2]
		v[0] = prng.Uint64()
		v[1] = prng.Uint64()
		wantLo, wantHi := v[0], v[1]
		pp := (*unsafe.Pointer)(unsafe.Pointer(&v[0]))
		gotLo, gotHi := loadUint128_(pp)
		if uint64(uintptr(gotLo)) != wantLo || gotHi != wantHi {
			t.Fatalf("iter %d: got (%#x, %#x), want (%#x, %#x)", i, uintptr(gotLo), gotHi, wantLo, wantHi)
		}
		_ = v // note: the CMPXCHG16B kernel only clears the memory when the
		// stored value compares equal to the zeroed comparand; otherwise it
		// leaves it untouched, so no clearing assertion is made here.
	}
}

func BenchmarkLoadUint128(b *testing.B) {
	raw := make([]uint64, 4)
	pp := (*unsafe.Pointer)(unsafe.Pointer(&raw[0]))
	for i := 0; i < b.N; i++ {
		loadUint128_(pp)
	}
}
