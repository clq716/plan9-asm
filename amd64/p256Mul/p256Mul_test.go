package elliptic

// Montgomery reference for P-256 (p = 2^256 - 2^224 + 2^192 + 2^96 - 1).
// p256Mul/p256Sqr compute a*b*R^-1 mod p with R = 2^256, verified here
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


func TestP256MulFixed(t *testing.T) {
	// montMul(1,1) = R^-1 mod p
	one := [4]uint64{1, 0, 0, 0}
	want := montRef(toSlice(one), toSlice(one))
	// hard known vector: montMul(1,1) = R^-1 mod p
	wantFixed := [4]uint64{0x0000000300000000, 0x00000001fffffffe, 0xfffffffd00000002, 0xfffffffe00000003}
	if want != wantFixed {
		t.Fatalf("montRef(1,1) = %#x, want fixed %#x", want, wantFixed)
	}
	var got [4]uint64
	p256Mul(got[:], toSlice(one), toSlice(one))
	if got != wantFixed {
		t.Fatalf("p256Mul(1,1) = %#x, want %#x", got, wantFixed)
	}
}

func TestP256MulVectors(t *testing.T) {
	seed := uint64(0xdeadbeef)
	for i := 0; i < 16; i++ {
		a := norm(lcgValue(&seed))
		b := norm(lcgValue(&seed))
		want := montRef(toSlice(a), toSlice(b))
		var got [4]uint64
		p256Mul(got[:], toSlice(a), toSlice(b))
		if got != want {
			t.Fatalf("case %d: p256Mul = %#x, want %#x", i, got, want)
		}
	}
}

func TestP256MulIdentity(t *testing.T) {
	// montMul(x, R mod p) = x, where R = 2^256
	seed := uint64(42)
	x := norm(lcgValue(&seed))
	rModP := bigToWords(new(big.Int).Mod(new(big.Int).Lsh(big.NewInt(1), 256), pMod))
	var got [4]uint64
	p256Mul(got[:], toSlice(x), toSlice(rModP))
	if got != x {
		t.Fatalf("p256Mul(x, R) = %#x, want x = %#x", got, x)
	}
}

func BenchmarkP256Mul(b *testing.B) {
	seed := uint64(7)
	a := toSlice(lcgValue(&seed))
	bb := toSlice(lcgValue(&seed))
	var res [4]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256Mul(res[:], a, bb)
	}
}
