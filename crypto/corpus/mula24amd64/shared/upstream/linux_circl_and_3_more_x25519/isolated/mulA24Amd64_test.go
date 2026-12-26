package x25519

import (
	"math/big"
	"math/rand"
	"testing"
)

// Elt mirrors github.com/cloudflare/circl/math/fp25519.Elt ([32]byte LE).
type Elt [32]byte

// hasBmi2Adx is referenced by include/7c6f87a9147b1583_fp_amd64.h
// (CHECK_BMI2ADX dispatch).
var hasBmi2Adx bool

var p25519 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func eltToBig(x *Elt) *big.Int {
	b := make([]byte, 32)
	for i := 0; i < 32; i++ {
		b[31-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func TestMulA24Amd64(t *testing.T) {
	const A24 = 121666
	rng := rand.New(rand.NewSource(2837911))
	for i := 0; i < 128; i++ {
		var x Elt
		rng.Read(x[:])
		for _, bmi := range []bool{false, true} {
			hasBmi2Adx = bmi
			z := x
			mulA24Amd64(&z, &x)
			want := new(big.Int).Mul(eltToBig(&x), big.NewInt(A24))
			want.Mod(want, p25519)
			if got := eltToBig(&z); new(big.Int).Mod(got, p25519).Cmp(want) != 0 {
				t.Fatalf("case %d bmi=%v: got %s want %s", i, bmi, got, want)
			}
		}
	}
}

func BenchmarkMulA24Amd64(b *testing.B) {
	var x, z Elt
	x[0] = 7
	hasBmi2Adx = true
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mulA24Amd64(&z, &x)
	}
}
