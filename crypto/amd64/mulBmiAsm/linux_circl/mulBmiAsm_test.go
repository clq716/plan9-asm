package csidh

import (
	"math/big"
	"math/rand"
	"testing"
)

// fp is the csidh field element (8 little-endian 64-bit limbs) referenced by
// the assembly signature.
type fp [8]uint64

// p and pNegInv mirror the Go symbols the assembly loads (·p, ·pNegInv);
// values from upstream consts.go.
var p = fp{
	0x1B81B90533C6C87B, 0xC2721BF457ACA835,
	0x516730CC1F0B4F25, 0xA7AAC6C567F35507,
	0x5AFBFCC69322C9CD, 0xB42D083AEDC88C42,
	0xFC8AB0D15E3E4C4A, 0x65B48E8F740F89BF,
}

var pNegInv = fp{0x66c1301f632e294d}

var pBig = func() *big.Int {
	v := big.NewInt(0)
	for i := 7; i >= 0; i-- {
		v.Lsh(v, 64)
		v.Or(v, new(big.Int).SetUint64(p[i]))
	}
	return v
}()

func fpToBig(x *fp) *big.Int {
	v := big.NewInt(0)
	for i := 7; i >= 0; i-- {
		v.Lsh(v, 64)
		v.Or(v, new(big.Int).SetUint64(x[i]))
	}
	return v
}

func bigToFp(v *big.Int) fp {
	var e fp
	m := new(big.Int).Mod(v, pBig)
	for i := 0; i < 8; i++ {
		w := new(big.Int).And(m, new(big.Int).SetUint64(^uint64(0)))
		e[i] = w.Uint64()
		m.Rsh(m, 64)
	}
	return e
}

// toMont returns x*R mod p with R = 2^512.
func toMont(x *big.Int) fp {
	r := new(big.Int).Lsh(big.NewInt(1), 512)
	return bigToFp(new(big.Int).Mod(new(big.Int).Mul(x, r), pBig))
}

func randBig(rng *rand.Rand, max *big.Int) *big.Int {
	b := make([]byte, 64)
	rng.Read(b)
	v := new(big.Int).SetBytes(b)
	return v.Mod(v, max)
}

func TestMulBmiAsm(t *testing.T) {
	// mulBmiAsm is Montgomery multiplication: with inputs x = x0*R, y = y0*R
	// it returns res = x*y*R^-1 mod p = (x0*y0)*R mod p, i.e. the product in
	// Montgomery form.  The result is reduced below 2p (upstream mulRdcAmd64
	// subtracts p at most once after calling it).
	twoP := new(big.Int).Lsh(pBig, 1)
	check := func(xv, yv *big.Int, tag string) {
		x := toMont(xv)
		y := toMont(yv)
		var res fp
		mulBmiAsm(&res, &x, &y)
		got := fpToBig(&res)
		if got.Cmp(twoP) >= 0 {
			t.Errorf("%s result %v not reduced below 2p", tag, got)
		}
		r512 := new(big.Int).Lsh(big.NewInt(1), 512)
		want := new(big.Int).Mod(new(big.Int).Mul(xv, yv), pBig)
		want = new(big.Int).Mod(new(big.Int).Mul(want, r512), pBig) // Montgomery form
		if got2 := new(big.Int).Mod(got, pBig); got2.Cmp(want) != 0 {
			t.Errorf("%s mul = %v, want %v", tag, got2, want)
		}
	}
	edges := []*big.Int{
		big.NewInt(0), big.NewInt(1), big.NewInt(2),
		new(big.Int).Sub(pBig, big.NewInt(1)),
	}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y, "edge")
		}
	}
	rng := rand.New(rand.NewSource(0xc05d))
	max := new(big.Int).Sub(pBig, big.NewInt(1))
	for i := 0; i < 64; i++ {
		x := randBig(rng, max)
		y := randBig(rng, max)
		check(x, y, "random")
	}
}

func BenchmarkMulBmiAsm(b *testing.B) {
	x := toMont(big.NewInt(0x123456789abcdef))
	y := toMont(big.NewInt(0xfedcba987654321))
	var res fp
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulBmiAsm(&res, &x, &y)
	}
}
