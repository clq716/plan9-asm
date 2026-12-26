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

func refFilterInsert(f []Block, x uint64) {
	refBlockInsert(&f[refIndex(f, x)], uint32(x))
}

func checkFilterInsert(t *testing.T, tag string, f []Block, x uint64) {
	t.Helper()
	for _, avx := range []bool{false, true} {
		hasAVX2 = avx
		got := append([]Block(nil), f...)
		want := append([]Block(nil), f...)
		filterInsert(got, x)
		refFilterInsert(want, x)
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s avx2=%v: block %d = %v, want %v (x=%#x)", tag, avx, i, got[i], want[i], x)
			}
		}
		// Other blocks must be unchanged.
		idx := refIndex(f, x)
		for i := range got {
			if uint64(i) != idx && got[i] != f[i] {
				t.Fatalf("%s: block %d changed, want only block %d", tag, i, idx)
			}
		}
		// Inserting again must be idempotent.
		filterInsert(got, x)
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s avx2=%v: repeat insert changed block %d", tag, avx, i)
			}
		}
	}
	hasAVX2 = true
}

func TestFilterInsert(t *testing.T) {
	requireAVX2(t)
	rng := rand.New(rand.NewSource(0xb101))
	for _, nblocks := range []int{1, 2, 3, 7, 16, 64, 1024} {
		for iter := 0; iter < 8; iter++ {
			f := make([]Block, nblocks)
			if iter%2 == 1 {
				for i := range f {
					for w := range f[i] {
						f[i][w] = Word(rng.Uint32())
					}
				}
			}
			for _, x := range []uint64{0, 1, 0xffffffff, 0x100000000, rng.Uint64(), rng.Uint64(), ^uint64(0)} {
				checkFilterInsert(t, "insert", f, x)
			}
		}
	}
	// All-zeros filter: after inserting x, Check(x) must be true and the
	// bitmap must equal the reference mask.
	f := make([]Block, 8)
	for _, x := range []uint64{0, 0x0102030405060708, 0xffffffffffffffff} {
		g := append([]Block(nil), f...)
		filterInsert(g, x)
		idx := refIndex(f, x)
		wantMask := refMask(uint32(x))
		if g[idx] != wantMask {
			t.Fatalf("x=%#x: block = %v, want mask %v", x, g[idx], wantMask)
		}
		if !refBlockCheck(&g[idx], uint32(x)) {
			t.Fatalf("x=%#x: reference check failed after insert", x)
		}
	}
}

var sinkBlock Block

func BenchmarkFilterInsert(b *testing.B) {
	requireAVX2Bench(b)
	f := make([]Block, 64)
	x := uint64(0x123456789abcdef0)
	b.SetBytes(32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filterInsert(f, x)
	}
	sinkBlock = f[0]
}

func requireAVX2Bench(b *testing.B) {
	b.Helper()
	if !hasAVX2 {
		b.Fatalf("target kernel requires AVX2")
	}
}
