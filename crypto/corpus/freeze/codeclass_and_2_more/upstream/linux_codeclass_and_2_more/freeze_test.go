//go:build amd64

// Test of freeze(v *[5]uint64): reduces the 5x51-bit little-endian limb
// field element fully into the canonical range [0, 2^255-19). The reference
// reconstructs the value with math/big and reduces modulo 2^255-19.
package curve25519

import (
	"math/big"
	"math/rand"
	"testing"
)

// feValue reassembles a 5x51-bit little-endian limb field element.
func feValue(v *[5]uint64) *big.Int {
	x := new(big.Int)
	for i := 4; i >= 0; i-- {
		x.Lsh(x, 51)
		x.Or(x, new(big.Int).SetUint64(v[i]))
	}
	return x
}

// feSplit splits x mod p into 5x51-bit little-endian limbs.
func feSplit(x *big.Int) [5]uint64 {
	var out [5]uint64
	mask := big.NewInt(1)
	mask.Lsh(mask, 51)
	mask.Sub(mask, big.NewInt(1))
	xb := new(big.Int).Set(x)
	for i := 0; i < 5; i++ {
		out[i] = new(big.Int).And(xb, mask).Uint64()
		xb.Rsh(xb, 51)
	}
	return out
}

var p25519 = func() *big.Int {
	p := big.NewInt(1)
	p.Lsh(p, 255)
	return p.Sub(p, big.NewInt(19))
}()

func TestFreeze(t *testing.T) {
	prng := rand.New(rand.NewSource(52))
	for iter := 0; iter < 32; iter++ {
		// The kernel expects canonical-shape inputs (limbs < 2^51); build
		// random values modulo 2^255-19 and also p+k cases.
		var v [5]uint64
		if iter%2 == 0 {
			x := [5]uint64{}
			for i := range x {
				x[i] = prng.Uint64() >> 13
			}
			v = feSplit(feValue(&x))
		} else {
			// p + k for a small k: canonical limbs whose value exceeds p.
			k := uint64(prng.Intn(1000))
			x := new(big.Int).Add(p25519, big.NewInt(int64(k)))
			v = feSplit(x)
		}
		want := feValue(&v)
		want.Mod(want, p25519)
		wantLimbs := feSplit(want)
		frozen := v
		freeze(&frozen)
		if frozen != wantLimbs {
			t.Fatalf("iter %d: freeze got %v, want %v", iter, frozen, wantLimbs)
		}
		// Freezing an already-canonical value must be idempotent.
		freeze(&frozen)
		if frozen != wantLimbs {
			t.Fatalf("iter %d: freeze not idempotent", iter)
		}
	}
}

func BenchmarkFreeze(b *testing.B) {
	var v [5]uint64
	for i := range v {
		v[i] = ^uint64(0)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		freeze(&v)
	}
}


