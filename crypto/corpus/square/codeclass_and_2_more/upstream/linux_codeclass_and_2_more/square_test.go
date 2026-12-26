//go:build amd64

// Test of square(dst, v *[5]uint64): field squaring of the 5x51-bit
// little-endian limb element modulo 2^255-19. The reference reconstructs the
// value with math/big and reduces modulo 2^255-19.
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



func TestSquare(t *testing.T) {
	prng := rand.New(rand.NewSource(53))
	for iter := 0; iter < 32; iter++ {
		var v [5]uint64
		for i := range v {
			// keep limbs within 51 bits so the value is canonical
			v[i] = prng.Uint64() >> 13
		}
		want := feValue(&v)
		want.Mul(want, want)
		want.Mod(want, p25519)
		wantLimbs := feSplit(want)
		var got [5]uint64
		square(&got, &v)
		if got != wantLimbs {
			t.Fatalf("iter %d: square got %v, want %v", iter, got, wantLimbs)
		}
	}
}

func BenchmarkSquare(b *testing.B) {
	var v, o [5]uint64
	for i := range v {
		v[i] = uint64(i) * 12345
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		square(&o, &v)
	}
}
