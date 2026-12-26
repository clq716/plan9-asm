package field4x64

import (
	"math/big"
	"math/rand"
	"testing"
)

// secp256k1 field prime: 2^256 - 2^32 - 977.
var secpP = func() *big.Int {
	p := new(big.Int).Lsh(big.NewInt(1), 256)
	p.Sub(p, new(big.Int).Lsh(big.NewInt(1), 32))
	return p.Sub(p, big.NewInt(977))
}()

func leToBig(bs []byte) *big.Int {
	for i, j := 0, len(bs)-1; i < j; i, j = i+1, j-1 {
		bs[i], bs[j] = bs[j], bs[i]
	}
	return new(big.Int).SetBytes(bs)
}

func toBig4(x *[4]uint64) *big.Int {
	b := make([]byte, 32)
	for i := 0; i < 4; i++ {
		for k := 0; k < 8; k++ {
			b[i*8+k] = byte(x[i] >> (8 * k))
		}
	}
	return leToBig(b)
}

func TestMulReduceADX(t *testing.T) {
	rng := rand.New(rand.NewSource(2837906))
	for i := 0; i < 256; i++ {
		var a, b [4]uint64
		for j := range a {
			a[j] = rng.Uint64()
			b[j] = rng.Uint64()
		}
		// keep a, b < p
		aBig, bBig := toBig4(&a).Mod(toBig4(&a), secpP), toBig4(&b).Mod(toBig4(&b), secpP)
		var aa, bb [4]uint64
		ab := make([]byte, 32)
		aBig.FillBytes(ab)
		bbB := make([]byte, 32)
		bBig.FillBytes(bbB)
		for i := 0; i < 16; i++ {
			ab[i], ab[31-i] = ab[31-i], ab[i]
			bbB[i], bbB[31-i] = bbB[31-i], bbB[i]
		}
		for j := 0; j < 4; j++ {
			for k := 0; k < 8; k++ {
				aa[j] |= uint64(ab[j*8+k]) << (8 * k)
				bb[j] |= uint64(bbB[j*8+k]) << (8 * k)
			}
		}
		var r [4]uint64
		mulReduceADX(&r, &aa, &bb)
		want := new(big.Int).Mul(aBig, bBig)
		want.Mod(want, secpP)
		if got := toBig4(&r); got.Cmp(want) != 0 {
			t.Fatalf("case %d: got %x want %x", i, got, want)
		}
	}
	// edges: 0, 1, p-1
	em := func(v *big.Int) [4]uint64 {
		var x [4]uint64
		b := make([]byte, 32)
		v.FillBytes(b)
		for i := 0; i < 16; i++ {
			b[i], b[31-i] = b[31-i], b[i]
		}
		for j := 0; j < 4; j++ {
			for k := 0; k < 8; k++ {
				x[j] |= uint64(b[j*8+k]) << (8 * k)
			}
		}
		return x
	}
	for _, v := range []*big.Int{big.NewInt(0), big.NewInt(1), new(big.Int).Sub(secpP, big.NewInt(1)), secpP} {
		a, b := em(v), em(big.NewInt(2))
		var r [4]uint64
		mulReduceADX(&r, &a, &b)
		want := new(big.Int).Mul(v, big.NewInt(2))
		want.Mod(want, secpP)
		if got := toBig4(&r); got.Cmp(want) != 0 {
			t.Fatalf("edge %s: got %x want %x", v, got, want)
		}
	}
}

func BenchmarkMulReduceADX(b *testing.B) {
	var a, bb, r [4]uint64
	for j := range a {
		a[j] = uint64(j + 1)
		bb[j] = ^uint64(j)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulReduceADX(&r, &a, &bb)
	}
}
