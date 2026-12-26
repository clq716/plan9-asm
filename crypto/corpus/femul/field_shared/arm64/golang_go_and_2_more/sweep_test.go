//go:build arm64 || plan9_record

package field

import (
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// p = 2^255 - 19
var portSweepP, _ = new(big.Int).SetString("7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffed", 16)

// portSweepLimbs returns five limbs up to top: 0, 1, top, 2^k, 2^k-1, the limbs of p and their neighbours, random ones.
func portSweepLimbs(r *rand.Rand, top uint64) (x [5]uint64) {
	same := r.IntN(8) == 0
	for i := range x {
		k := uint(r.IntN(64))
		special := []uint64{0, 1, 18, 19, top, top, top - 1, 1 << k, 1<<k - 1, 1<<51 - 20, 1<<51 - 19, 1<<51 - 18, 1<<51 - 1, 1 << 51, r.Uint64(), r.Uint64() >> k}
		if x[i] = special[r.IntN(len(special))]; x[i] > top {
			x[i] %= top + 1
		}
		if same {
			x[i] = x[0]
		}
	}
	return x
}

func portSweepBig(x [5]uint64) *big.Int {
	v := new(big.Int)
	for i := 4; i >= 0; i-- {
		v.Add(v.Lsh(v, 51), new(big.Int).SetUint64(x[i]))
	}
	return v
}

// TestPortSweep compares products of limbs up to 2^54-1 with math/big modulo p and the exact limbs with the reference.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 3000 {
			vx := portSweepLimbs(r, 1<<54-1)
			vy := portSweepLimbs(r, 1<<54-1)
			x, y, z := golden.New[Element](i), golden.New[Element](i+1), golden.New[Element](i)
			*x, *y = portOf(vx), portOf(vy)
			im.Fn(z, x, y)
			got, ref := portTo(z), refReduce(refProduct(&vx, &vy))
			d := new(big.Int).Mul(portSweepBig(vx), portSweepBig(vy))
			if d.Sub(d, portSweepBig(got)).Mod(d, portSweepP).Sign() != 0 || got != ref {
				t.Fatalf("%s: x=%x y=%x: got %x, reference %x", im.Name, vx, vy, got, ref)
			}
		}
	})
}
