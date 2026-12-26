package big

import (
	"math/bits"
	"math/rand"
	"testing"
)

type Word = uint64

// the corpus asm references this runtime capability flag
var hasADX = true

func refAddMulVVWW(z, x, y []Word, m, a Word) (c Word) {
	for i := 0; i < len(x); i++ {
		hi, lo := bits.Mul64(y[i], m)
		lo3, c2 := bits.Add64(lo, a, 0)
		hi += c2
		lo4, c3 := bits.Add64(x[i], lo3, 0)
		hi += c3
		z[i] = lo4
		a = hi
	}
	return a
}

func TestAddMulVVWW(t *testing.T) {
	rng := rand.New(rand.NewSource(620))
	for iter := 0; iter < 200; iter++ {
		n := 1 + rng.Intn(16)
		x := make([]Word, n)
		y := make([]Word, n)
		z := make([]Word, n+1)
		zRef := make([]Word, n+1)
		for i := range x {
			x[i] = rng.Uint64()
			y[i] = rng.Uint64()
		}
		m := rng.Uint64()
		a := rng.Uint64()
		gotC := addMulVVWW(z[:n], x, y, m, a)
		refC := refAddMulVVWW(zRef[:n], x, y, m, a)
		if gotC != refC {
			t.Fatalf("iter %d: carry=%#x want %#x", iter, gotC, refC)
		}
		for i := 0; i < n; i++ {
			if z[i] != zRef[i] {
				t.Fatalf("iter %d: z[%d]=%#x want %#x", iter, i, z[i], zRef[i])
			}
		}
	}
}

func BenchmarkAddMulVVWW(b *testing.B) {
	n := 64
	x := make([]Word, n)
	y := make([]Word, n)
	z := make([]Word, n)
	rng := rand.New(rand.NewSource(621))
	for i := range x {
		x[i] = rng.Uint64()
		y[i] = rng.Uint64()
	}
	b.SetBytes(int64(n * 8))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addMulVVWW(z[:n], x, y, 0xdeadbeef, 1)
	}
}
