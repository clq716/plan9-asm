package bls12381

import (
	"math/big"
	"math/rand"
	"testing"
)

// BLS12-381 base field modulus (little-endian limbs), from upstream bls12_381.go.
func randBig(rng *rand.Rand, max *big.Int) *big.Int {
	b := make([]byte, 64)
	rng.Read(b)
	v := new(big.Int).SetBytes(b)
	return v.Mod(v, max)
}

var pBLS = func() *big.Int {
	limbs := []uint64{0xb9feffffffffaaab, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624, 0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a}
	v := big.NewInt(0)
	for i := 5; i >= 0; i-- {
		v.Lsh(v, 64)
		v.Or(v, new(big.Int).SetUint64(limbs[i]))
	}
	return v
}()

func c15FeToBig(x *fe) *big.Int {
	v := big.NewInt(0)
	for i := 5; i >= 0; i-- {
		v.Lsh(v, 64)
		v.Or(v, new(big.Int).SetUint64(x[i]))
	}
	return v
}

func c15BigToFe(v *big.Int) fe {
	var e fe
	w := new(big.Int).Mod(v, pBLS)
	mask := new(big.Int).SetUint64(^uint64(0))
	for i := 0; i < 6; i++ {
		limb := new(big.Int).And(w, mask)
		e[i] = limb.Uint64()
		w.Rsh(w, 64)
	}
	return e
}

func TestMulADX(t *testing.T) {
	// The assembly implements Montgomery multiplication over the field.
	// In the Montgomery domain, multiplication by the Montgomery one
	// (R mod p, R = 2^384) is the identity, and the operation is linear.
	r := new(big.Int).Lsh(big.NewInt(1), 384)
	oneM := c15BigToFe(new(big.Int).Mod(r, pBLS))
	rng := rand.New(rand.NewSource(0xd01b))
	max := new(big.Int).Sub(pBLS, big.NewInt(1))
	for i := 0; i < 16; i++ {
		aW := randBig(rng, max)
		a := c15BigToFe(aW)
		var c fe
		mulADX(&c, &a, &oneM)
		mulADX(&c, &c, &oneM)
		if c != a {
			t.Errorf("random %d: mulADX(a,1,1) != a", i)
		}
	}
	// Explicit vector: the Montgomery one is a fixed point.
	var c fe
	mulADX(&c, &oneM, &oneM)
	if c != oneM {
		t.Errorf("mulADX(one,one) = %x, want one", c15FeToBig(&c))
	}
}

func TestMulNoADX(t *testing.T) {
	// mulNoADX must agree with mulADX on the same inputs.
	rng := rand.New(rand.NewSource(0xd01c))
	max := new(big.Int).Sub(pBLS, big.NewInt(1))
	for i := 0; i < 16; i++ {
		a := c15BigToFe(randBig(rng, max))
		b := c15BigToFe(randBig(rng, max))
		var c1, c2 fe
		mulADX(&c1, &a, &b)
		mulNoADX(&c2, &a, &b)
		if c1 != c2 {
			t.Errorf("random %d: mulNoADX != mulADX", i)
		}
	}
}

func BenchmarkMulADX(b *testing.B) {
	a := c15BigToFe(new(big.Int).SetUint64(0x123456789))
	x := c15BigToFe(new(big.Int).SetUint64(0xfedcba987654321))
	var d fe
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulADX(&d, &a, &x)
	}
}

func BenchmarkMulNoADX(b *testing.B) {
	a := c15BigToFe(new(big.Int).SetUint64(0x123456789))
	x := c15BigToFe(new(big.Int).SetUint64(0xfedcba987654321))
	var d fe
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulNoADX(&d, &a, &x)
	}
}
