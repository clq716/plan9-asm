//go:build arm64 || plan9_record

package cryptonight

import (
	"math/big"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortSweep compares inputs next to the changes of the result with the integer square root of math/big.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 3000 {
			q := r.Uint64N(3558067407) + 1
			if i%2 == 0 {
				q = 1<<r.IntN(32) + uint64(r.IntN(5))
			}
			// q is reached from in = (q^2 + q*2^34) / 4, rounded up
			v := new(big.Int).SetUint64(q)
			v.Mul(v, new(big.Int).SetUint64(q+1<<34)).Add(v, big.NewInt(int64(r.IntN(9)-4)))
			in := v.Rsh(v, 2).Uint64()
			w := new(big.Int).Lsh(big.NewInt(1), 64)
			w.Add(w, new(big.Int).SetUint64(in)).Lsh(w, 2).Sqrt(w).Sub(w, big.NewInt(1<<33))
			if got := im.Fn(in); got != w.Uint64() {
				t.Fatalf("%s: %#x: got %d want %d", im.Name, in, got, w)
			}
		}
	})
}
