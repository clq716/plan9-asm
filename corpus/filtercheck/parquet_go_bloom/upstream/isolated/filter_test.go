//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

import (
	"math/rand"
	"testing"
)

func refMask(x uint32) Block {
	var b Block
	for i := range b {
		b[i] = 1 << ((x * saltVals[i]) >> 27)
	}
	return b
}

func refBlockInsert(b *Block, x uint32) {
	m := refMask(x)
	for i := range b {
		b[i] |= m[i]
	}
}

func refBlockCheck(b *Block, x uint32) bool {
	m := refMask(x)
	for i := range b {
		if b[i]&m[i] != m[i] {
			return false
		}
	}
	return true
}

func refIndex(f []Block, x uint64) uint64 {
	return ((x >> 32) * uint64(len(f))) >> 32
}

func requireAVX2(t *testing.T) {
	t.Helper()
	if !hasAVX2 {
		t.Fatalf("target kernel requires AVX2, but /proc/cpuinfo reports no avx2")
	}
}

func refFilterCheck(f []Block, x uint64) bool {
	return refBlockCheck(&f[refIndex(f, x)], uint32(x))
}

func checkFilterCheck(t *testing.T, tag string, f []Block, x uint64) {
	t.Helper()
	orig := append([]Block(nil), f...)
	for _, avx := range []bool{false, true} {
		hasAVX2 = avx
		got := filterCheck(f, x)
		want := refFilterCheck(f, x)
		if got != want {
			t.Fatalf("%s avx2=%v: filterCheck(x=%#x, len=%d) = %v, want %v", tag, avx, x, len(f), got, want)
		}
		for i := range f {
			if f[i] != orig[i] {
				t.Fatalf("%s: filter mutated at block %d", tag, i)
			}
		}
	}
	hasAVX2 = true
}

func refFilterInsert(f []Block, x uint64) {
	refBlockInsert(&f[refIndex(f, x)], uint32(x))
}

func requireAVX2Bench(b *testing.B) {
	b.Helper()
	if !hasAVX2 {
		b.Fatalf("target kernel requires AVX2")
	}
}

func TestFilterCheck(t *testing.T) {
	requireAVX2(t)
	rng := rand.New(rand.NewSource(0xb100))
	// Constructed masks: all zero, all one, and one-bit-missing cases.
	for _, x := range []uint64{0, 1, 0xffffffff, 0x100000000, 0xdeadbeefcafebabe, ^uint64(0)} {
		f := make([]Block, 4)
		checkFilterCheck(t, "empty-filter", f, x)
		for bi := range f {
			f[bi] = refMask(uint32(x))
		}
		checkFilterCheck(t, "exact-mask", f, x)
		// Clear one bit of each word in turn: check must be false.
		for bi := range f {
			for w := 0; w < 8; w++ {
				g := append([]Block(nil), f...)
				g[bi][w] &^= 1 << (w * 3)
				checkFilterCheck(t, "missing-bit", g, x)
			}
		}
	}
	for _, nblocks := range []int{1, 2, 3, 7, 16, 64, 1024} {
		f := make([]Block, nblocks)
		for i := range f {
			for w := 0; w < 8; w++ {
				f[i][w] = Word(rng.Uint32())
			}
		}
		// Insert a few values per block with the independent reference and
		// verify both hits and non-inserted probes.
		for i := 0; i < 32; i++ {
			x := rng.Uint64()
			refBlockInsert(&f[refIndex(f, x)], uint32(x))
		}
		for i := 0; i < 64; i++ {
			checkFilterCheck(t, "random-probe", f, rng.Uint64())
		}
		for _, x := range []uint64{0, 1, ^uint64(0), 0xffffffff00000000} {
			checkFilterCheck(t, "edge-probe", f, x)
		}
	}
}

var sinkBool bool

func BenchmarkFilterCheck(b *testing.B) {
	requireAVX2Bench(b)
	f := make([]Block, 64)
	for i := range f {
		for w := range f[i] {
			f[i][w] = Word(0xffffffff)
		}
	}
	x := uint64(0x123456789abcdef0)
	b.SetBytes(32)
	b.ResetTimer()
	var ok bool
	for i := 0; i < b.N; i++ {
		ok = filterCheck(f, x)
	}
	sinkBool = ok
}

