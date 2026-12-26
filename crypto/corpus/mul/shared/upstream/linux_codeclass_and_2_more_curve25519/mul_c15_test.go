package curve25519

import (
	"math/big"
	"math/rand"
	"testing"
)

// p = 2^255 - 19
func randBig(rng *rand.Rand, max *big.Int) *big.Int {
	b := make([]byte, 64)
	rng.Read(b)
	v := new(big.Int).SetBytes(b)
	return v.Mod(v, max)
}

var p25519 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func c15LimbsToBig(x *[5]uint64) *big.Int {
	v := big.NewInt(0)
	for i := 4; i >= 0; i-- {
		v.Lsh(v, 51)
		v.Or(v, new(big.Int).SetUint64(x[i]))
	}
	return v
}

func c15BigToLimbs(v *big.Int) [5]uint64 {
	var e [5]uint64
	w := new(big.Int).Mod(v, p25519)
	mask := new(big.Int).SetUint64((1 << 51) - 1)
	for i := 0; i < 5; i++ {
		limb := new(big.Int).And(w, mask)
		e[i] = limb.Uint64()
		w.Rsh(w, 51)
	}
	return e
}

func TestMul(t *testing.T) {
	check := func(aW, bW *big.Int, tag string) {
		a := c15BigToLimbs(aW)
		b := c15BigToLimbs(bW)
		var d [5]uint64
		mul(&d, &a, &b)
		got := c15LimbsToBig(&d)
		// The SUPERCOP-derived mul leaves the result weakly reduced: the
		// value is congruent to a*b mod p but may exceed p (e.g. (p-1)^2
		// yields p+1). Assert the congruence and the < 2p bound.
		want := new(big.Int).Mod(new(big.Int).Mul(aW, bW), p25519)
		if new(big.Int).Mod(got, p25519).Cmp(want) != 0 {
			t.Errorf("%s: mul = %v, want %v (mod p)", tag, got, want)
		}
		twoP := new(big.Int).Lsh(p25519, 1)
		if got.Cmp(twoP) >= 0 {
			t.Errorf("%s: mul = %v not reduced below 2p", tag, got)
		}
	}
	// Known answers.
	check(big.NewInt(1), big.NewInt(1), "1*1")
	check(big.NewInt(2), big.NewInt(3), "2*3")
	check(new(big.Int).Sub(p25519, big.NewInt(1)), new(big.Int).Sub(p25519, big.NewInt(1)), "(p-1)^2")
	check(new(big.Int).Sub(p25519, big.NewInt(1)), big.NewInt(1), "(p-1)*1")
	check(big.NewInt(0), new(big.Int).Sub(p25519, big.NewInt(1)), "0*(p-1)")
	rng := rand.New(rand.NewSource(0xd01a))
	max := new(big.Int).Sub(p25519, big.NewInt(1))
	for i := 0; i < 32; i++ {
		a := randBig(rng, max)
		b := randBig(rng, max)
		check(a, b, "random")
	}
	// Associativity in the field: (a*b)*c == a*(b*c).
	a := randBig(rng, max)
	b := randBig(rng, max)
	c := randBig(rng, max)
	ab := c15BigToLimbs(new(big.Int).Mod(new(big.Int).Mul(a, b), p25519))
	cL := c15BigToLimbs(c)
	var ab1 [5]uint64
	mul(&ab1, &ab, &cL)
	bc := c15BigToLimbs(new(big.Int).Mod(new(big.Int).Mul(b, c), p25519))
	aL := c15BigToLimbs(a)
	var bc1 [5]uint64
	mul(&bc1, &aL, &bc)
	if c15LimbsToBig(&ab1).Cmp(c15LimbsToBig(&bc1)) != 0 {
		t.Error("associativity (a*b)*c != a*(b*c)")
	}
}

func BenchmarkMul(b *testing.B) {
	a := c15BigToLimbs(new(big.Int).SetUint64(0x123456789))
	x := c15BigToLimbs(new(big.Int).SetUint64(0xfedcba987654321))
	var d [5]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mul(&d, &a, &x)
	}
}
