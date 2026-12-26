package x448

import (
	"math/big"
	"math/rand"
	"testing"
)

// Elt mirrors github.com/cloudflare/circl/math/fp448.Elt ([56]byte LE).
type Elt [56]byte

// hasBmi2Adx is referenced by include/df1a1dc1904d5615_fp_amd64.h.
var hasBmi2Adx bool

var p448 = func() *big.Int {
	p := new(big.Int).Lsh(big.NewInt(1), 448)
	p.Sub(p, new(big.Int).Lsh(big.NewInt(1), 224))
	return p.Sub(p, big.NewInt(1))
}()

func eltToBig(x *Elt) *big.Int {
	b := make([]byte, 56)
	for i := 0; i < 56; i++ {
		b[55-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func TestMulA24Amd64(t *testing.T) {
	const A24 = 39082
	rng := rand.New(rand.NewSource(2837912))
	for i := 0; i < 128; i++ {
		var x Elt
		rng.Read(x[:])
		for _, bmi := range []bool{false, true} {
			hasBmi2Adx = bmi
			z := x
			mulA24Amd64(&z, &x)
			want := new(big.Int).Mul(eltToBig(&x), big.NewInt(A24))
			want.Mod(want, p448)
			if got := eltToBig(&z); new(big.Int).Mod(got, p448).Cmp(want) != 0 {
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
