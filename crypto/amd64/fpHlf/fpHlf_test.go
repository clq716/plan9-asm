package fourq

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// Reference: circl ecc/fourq fp_generic.go fpHlfGeneric (halving in
// Fp = 2^127-1, little-endian 16-byte representation).
type Fp [16]byte

func TestFpHlf(t *testing.T) {
	rng := rand.New(rand.NewSource(2837903))
	for i := 0; i < 512; i++ {
		var a Fp
		// a in [0, 2^127-1): 15 random bytes, top byte small
		rng.Read(a[:15])
		a[15] = byte(rng.Intn(128))
		var c Fp
		fpHlf(&c, &a)
		a0 := binary.LittleEndian.Uint64(a[0:8])
		a1 := binary.LittleEndian.Uint64(a[8:16])
		hlf := a0 & 1
		c0 := (a1 << 63) | (a0 >> 1)
		c1 := (hlf << 62) | (a1 >> 1)
		var want Fp
		binary.LittleEndian.PutUint64(want[0:8], c0)
		binary.LittleEndian.PutUint64(want[8:16], c1)
		if c != want {
			t.Fatalf("case %d: got %x want %x", i, c, want)
		}
		// fixed edges: 0 and 1
		var zero, one Fp
		one[0] = 1
		fpHlf(&c, &zero)
		if c != zero {
			t.Fatal("hlf(0) != 0")
		}
		fpHlf(&c, &one)
		// (1 + p)/2 = 2^126 = c0=0, c1 = 1<<62
		var want126 Fp
		binary.LittleEndian.PutUint64(want126[8:16], 1<<62)
		if c != want126 {
			t.Fatalf("hlf(1) = %x want %x", c, want126)
		}
	}
}

func BenchmarkFpHlf(b *testing.B) {
	var a, c Fp
	a[0] = 5
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fpHlf(&c, &a)
	}
}
