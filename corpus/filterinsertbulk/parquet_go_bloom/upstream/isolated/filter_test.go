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

func refFilterInsertBulk(f []Block, x []uint64) {
	for _, v := range x {
		refFilterInsert(f, v)
	}
}

func checkFilterInsertBulk(t *testing.T, tag string, f []Block, x []uint64) {
	t.Helper()
	xOrig := append([]uint64(nil), x...)
	for _, avx := range []bool{false, true} {
		hasAVX2 = avx
		got := append([]Block(nil), f...)
		want := append([]Block(nil), f...)
		filterInsertBulk(got, x)
		refFilterInsertBulk(want, x)
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s avx2=%v: block %d = %v, want %v (len(x)=%d)", tag, avx, i, got[i], want[i], len(x))
			}
		}
		if len(x) == 0 {
			for i := range got {
				if got[i] != f[i] {
					t.Fatalf("%s: empty bulk changed block %d", tag, i)
				}
			}
		}
		for i := range x {
			if x[i] != xOrig[i] {
				t.Fatalf("%s: x mutated at %d", tag, i)
			}
		}
	}
	hasAVX2 = true
}

func TestFilterInsertBulk(t *testing.T) {
	requireAVX2(t)
	rng := rand.New(rand.NewSource(0xb102))
	for _, nblocks := range []int{1, 2, 3, 16, 64} {
		for _, nx := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 64} {
			for iter := 0; iter < 4; iter++ {
				f := make([]Block, nblocks)
				for i := range f {
					for w := range f[i] {
						f[i][w] = Word(rng.Uint32())
					}
				}
				x := make([]uint64, nx)
				for i := range x {
					x[i] = rng.Uint64()
				}
				checkFilterInsertBulk(t, "bulk", f, x)
			}
		}
	}
	// Edge values: zeros, max, and hashes that map to distinct blocks.
	x := []uint64{0, 1, 0xffffffff, 0x100000000, ^uint64(0), 0x8000000000000000}
	checkFilterInsertBulk(t, "edges", make([]Block, 16), x)
	// Upstream single-key bug case (tail path).
	h := []uint64{0b1000101001000001001001111000000100011011001000011110011100110000}
	f := make([]Block, 1)
	checkFilterInsertBulk(t, "single-tail", f, h)
}

var sinkBulk Block

func BenchmarkFilterInsertBulk(b *testing.B) {
	requireAVX2Bench(b)
	f := make([]Block, 64)
	x := make([]uint64, 16)
	for i := range x {
		x[i] = uint64(i)*0x9e3779b97f4a7c15 + 1
	}
	b.SetBytes(32 * int64(len(x)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filterInsertBulk(f, x)
	}
	sinkBulk = f[0]
}

func requireAVX2Bench(b *testing.B) {
	b.Helper()
	if !hasAVX2 {
		b.Fatalf("target kernel requires AVX2")
	}
}

func refFilterInsert(f []Block, x uint64) {
	refBlockInsert(&f[refIndex(f, x)], uint32(x))
}
