package csidh

import (
	"math/big"
	"math/rand"
	"testing"
)

// hasBMI2 is referenced by mul512Amd64_amd64.s (CHECK_BMI2 in the upstream
// fp511 package). Set for each case to cover both code paths.
var hasBMI2 bool

type fp [8]uint64

func limbsBytes(x *fp) []byte {
	bs := make([]byte, 64)
	for j := range x {
		for k := 0; k < 8; k++ {
			bs[j*8+k] = byte(x[j] >> (8 * k))
		}
	}
	return bs
}

func leToBig(bs []byte) *big.Int {
	for i, j := 0, len(bs)-1; i < j; i, j = i+1, j-1 {
		bs[i], bs[j] = bs[j], bs[i]
	}
	return new(big.Int).SetBytes(bs)
}

func TestMul512Amd64(t *testing.T) {
	rng := rand.New(rand.NewSource(2837902))
	for i := 0; i < 256; i++ {
		var b fp
		for j := range b {
			b[j] = rng.Uint64()
		}
		c := rng.Uint64()
		for _, bmi := range []bool{false, true} {
			hasBMI2 = bmi
			var r fp
			mul512Amd64(&r, &b, c)
			// reference: 512x64 schoolbook multiply (mul512Generic), 512-bit result
			bBig := leToBig(limbsBytes(&b))
			want := new(big.Int).Mul(bBig, new(big.Int).SetUint64(c))
			var two512 big.Int
			two512.Lsh(big.NewInt(1), 512)
			want.Mod(want, &two512)
			got := leToBig(limbsBytes(&r))
			if got.Cmp(want) != 0 {
				t.Fatalf("case %d bmi=%v: got %x want %x", i, bmi, got, want)
			}
		}
	}
}

func BenchmarkMul512Amd64(b *testing.B) {
	var r, m fp
	for i := range m {
		m[i] = uint64(i)
	}
	hasBMI2 = true
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mul512Amd64(&r, &m, uint64(i+1))
	}
}
