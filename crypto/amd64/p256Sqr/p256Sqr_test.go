package elliptic

// Montgomery reference for P-256 (p = 2^256 - 2^224 + 2^192 + 2^96 - 1).
// p256Sqr computes a*a*R^-1 mod p with R = 2^256, verified here
// against math/big.

import (
	"math/big"
	"testing"
)

var pMod = func() *big.Int {
	p := new(big.Int).Lsh(big.NewInt(1), 256)
	p.Sub(p, new(big.Int).Lsh(big.NewInt(1), 224))
	p.Add(p, new(big.Int).Lsh(big.NewInt(1), 192))
	p.Add(p, new(big.Int).Lsh(big.NewInt(1), 96))
	p.Sub(p, big.NewInt(1))
	return p
}()

var rInv = new(big.Int).ModInverse(new(big.Int).Mod(new(big.Int).Lsh(big.NewInt(1), 256), pMod), pMod)

func wordsToBig(w []uint64) *big.Int {
	x := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		x.Lsh(x, 64)
		x.Or(x, new(big.Int).SetUint64(w[i]))
	}
	return x
}

func bigToWords(x *big.Int) [4]uint64 {
	var w [4]uint64
	xb := new(big.Int).Set(x)
	mask := new(big.Int).SetUint64(^uint64(0))
	for i := 0; i < 4; i++ {
		w[i] = new(big.Int).And(xb, mask).Uint64()
		xb.Rsh(xb, 64)
	}
	return w
}

// montRef computes a*b*R^-1 mod p with a,b < p.
func montRef(a, b []uint64) [4]uint64 {
	res := new(big.Int).Mul(wordsToBig(a), wordsToBig(b))
	res.Mul(res, rInv)
	res.Mod(res, pMod)
	return bigToWords(res)
}

// lcgValue generates deterministic pseudo-random 4-word values (reproducible).
func lcgValue(seed *uint64) [4]uint64 {
	var w [4]uint64
	for i := range w {
		*seed = *seed*6364136223846793005 + 1442695040888963407
		w[i] = *seed >> 16
	}
	return w
}

func norm(w [4]uint64) [4]uint64 { return bigToWords(new(big.Int).Mod(wordsToBig(w[:]), pMod)) }

func toSlice(w [4]uint64) []uint64 { return w[:] }

func TestP256SqrVectors(t *testing.T) {
	seed := uint64(0xc0ffee)
	for i := 0; i < 16; i++ {
		a := norm(lcgValue(&seed))
		want := montRef(toSlice(a), toSlice(a))
		var got [4]uint64
		p256Sqr(got[:], toSlice(a))
		if got != want {
			t.Fatalf("case %d: p256Sqr = %#x, want %#x", i, got, want)
		}
	}
}

func TestP256SqrDouble(t *testing.T) {
	// sqr applied twice must be deterministic and equal montRef(a, a) then
	// montRef(s1, s1).
	seed := uint64(99)
	a := norm(lcgValue(&seed))
	var s1 [4]uint64
	p256Sqr(s1[:], toSlice(a))
	var s2, s2want [4]uint64
	p256Sqr(s2[:], s1[:])
	s2want = montRef(s1[:], s1[:])
	if s2 != s2want {
		t.Fatalf("p256Sqr(sqr(x)) = %#x, want %#x", s2, s2want)
	}
}

func BenchmarkP256Sqr(b *testing.B) {
	seed := uint64(13)
	a := toSlice(lcgValue(&seed))
	var res [4]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256Sqr(res[:], a)
	}
}
