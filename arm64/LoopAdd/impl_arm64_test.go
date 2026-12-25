package main

import (
	"math"
	"math/big"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: LoopAdd},
}

// TestPortHuge uses counts for which the loop of the original would never end.
func TestPortHuge(t *testing.T) {
	rng, mod := golden.NewRand(3), new(big.Int).Lsh(big.NewInt(1), 64)
	for i := 0; i < 2000; i++ {
		cnt, v0, step := int(rng.Uint64()>>1>>rng.IntN(62)), int(rng.Uint64()), int(rng.Uint64())
		if i < 4 {
			cnt = math.MaxInt - i
		}
		n, v, s := big.NewInt(int64(cnt)), big.NewInt(int64(v0)), big.NewInt(int64(step))
		pairs := new(big.Int).Mul(n, new(big.Int).Sub(n, big.NewInt(1)))
		want := new(big.Int).Add(new(big.Int).Mul(n, v), pairs.Mul(pairs.Rsh(pairs, 1), s))
		if got := LoopAdd(cnt, v0, step); uint64(got) != want.Mod(want, mod).Uint64() {
			t.Fatalf("cnt=%d v0=%d step=%d: got %d want %d", cnt, v0, step, uint64(got), want)
		}
	}
}
