//go:build arm64 || plan9_record

package base58

import (
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

// portSweepEdge returns a number of n bytes at the limits: groups of five digits that are 0, 58^5-1, next to
// them or random, sums of a few powers of two, powers of 58, and what remains to 2^(8n).
func portSweepEdge(r *rand.Rand, n int) *big.Int {
	v, full := new(big.Int), new(big.Int).Lsh(big.NewInt(1), uint(8*n))
	switch r.IntN(5) {
	case 0:
		v.Sub(full, big.NewInt(1)).Sub(v, portSweepEdge(r, n))
	case 1:
		for range 1 + r.IntN(4) {
			k := uint(r.IntN(8*n + 1))
			if r.IntN(2) == 0 {
				k &^= 31
			}
			v.Add(v, new(big.Int).Lsh(big.NewInt(int64(r.IntN(2)*2-1)), k))
		}
	case 2:
		v.Exp(big.NewInt(58), big.NewInt(r.Int64N(int64(n)*11/8+1)), nil)
		v.Mul(v, big.NewInt(1+r.Int64N(58))).Add(v, big.NewInt(r.Int64N(5)-2))
	default:
		const group = 58 * 58 * 58 * 58 * 58
		for v.Cmp(full) < 0 {
			d := []int64{0, group - 1, r.Int64N(100), group - 1 - r.Int64N(100), r.Int64N(group), r.Int64N(group)}[r.IntN(6)]
			v.Mul(v, big.NewInt(group)).Add(v, big.NewInt(d+1))
		}
	}
	return v.Mod(v, full)
}

// TestPortSweep compares numbers at the limits with the definition.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 3000 {
			src, dst := golden.New[[64]byte](i), golden.New[[96]byte](i+1)
			portSweepEdge(r, 64).FillBytes(src[:])
			want := refEncode(src[:])
			if n := im.Fn(src, dst); n != len(want) || string(dst[:n]) != want {
				t.Fatalf("%s: %x: got %d %q want %q", im.Name, *src, n, dst[:min(uint(n), 96)], want)
			}
		}
	})
}
