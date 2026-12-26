// Adapted from Consensys-inc-archive/quorum/src/crypto/bls12381/fp_test.go.
package bls12381

import (
	"encoding/binary"
	"math/big"
	"math/rand"
	"testing"
)

type fe [6]uint64

var modulus = fe{0xb9feffffffffaaab, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624, 0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a}

func unpack(x *big.Int) (out fe) {
	var buf [48]byte
	x.FillBytes(buf[:])
	for i := range out {
		out[i] = binary.BigEndian.Uint64(buf[40-i*8:])
	}
	return
}
func prime() *big.Int {
	var buf [48]byte
	for i, w := range modulus {
		binary.BigEndian.PutUint64(buf[40-i*8:], w)
	}
	return new(big.Int).SetBytes(buf[:])
}

// Restore the upstream whole-integer check on deterministic operands.
// The lazy operations retain all 384 bits and do not reduce modulo p.
func Check(t *testing.T) {
	t.Helper()
	p := prime()
	rng := rand.New(rand.NewSource(1))
	operands := []*big.Int{big.NewInt(0), big.NewInt(1), new(big.Int).Sub(p, big.NewInt(1)), new(big.Int).Lsh(big.NewInt(1), 128)}
	for n := 0; n < 10; n++ {
		operands = append(operands, new(big.Int).Rand(rng, p))
	}
	for _, a := range operands {
		for _, b := range operands {
			x := unpack(a)
			y := unpack(b)
			got := x
			laddAssign(&got, &y)
			want := new(big.Int).Add(a, b)
			want.Mod(want, new(big.Int).Lsh(big.NewInt(1), 384))
			if got != unpack(want) {
				t.Fatalf("input %x, %x, got %x, want %x", x, y, got, unpack(want))
			}
		}
	}
}
func Measure(b *testing.B) {
	x := fe{0x12345678, 0x3456789, 42, 19, 3, 6}
	y := fe{0x582, 239, 14, 54, 8, 1}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got := x
		laddAssign(&got, &y)
	}
}
