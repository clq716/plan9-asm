package bls12377

import (
	"math/big"
	"math/rand"
	"testing"
)

// fe mirrors the celo bls12377 field element (6 uint64 limbs, little-endian).
type fe [48]byte

// BLS12-377 modulus limbs, matching the constants in _neg_amd64.s.
var p377 = func() *big.Int {
	limbs := []uint64{
		0x8508c00000000001, 0x170b5d4430000000, 0x1ef3622fba094800,
		0x1a22d9f300f5138f, 0xc63b05c06ca1493b, 0x01ae3a4617c510ea,
	}
	p := new(big.Int)
	for i := len(limbs) - 1; i >= 0; i-- {
		p.Lsh(p, 64)
		p.Or(p, new(big.Int).SetUint64(limbs[i]))
	}
	return p
}()

func feToBig(x *fe) *big.Int {
	b := make([]byte, 48)
	for i := 0; i < 48; i++ {
		b[47-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func TestNeg(t *testing.T) {
	rng := rand.New(rand.NewSource(2837221))
	check := func(v *big.Int, tag string) {
		var a, c fe
		b := v.FillBytes(make([]byte, 48))
		for i := 0; i < 48; i++ {
			a[i] = b[47-i]
		}
		_neg(&c, &a)
		// _neg computes p - a as a raw 6-limb subtraction.
		want := new(big.Int).Sub(p377, v)
		if got := feToBig(&c); got.Cmp(want) != 0 {
			t.Fatalf("%s: got %s want %s", tag, got, want)
		}
	}
	check(big.NewInt(0), "zero")
	check(big.NewInt(1), "one")
	check(new(big.Int).Sub(p377, big.NewInt(1)), "p-1")
	for i := 0; i < 128; i++ {
		b := make([]byte, 48)
		rng.Read(b)
		v := new(big.Int).Mod(new(big.Int).SetBytes(b), p377)
		check(v, "random")
	}
}

func BenchmarkNeg(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	var a, c fe
	b2 := make([]byte, 48)
	rng.Read(b2)
	copy(a[:], b2)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_neg(&c, &a)
	}
}
