//go:build amd64

// Differential test of galMulAVX2Xor / galMulSSSE3Xor: the kernels compute
// mul(coeff, in[i]) with the caller-supplied 16-byte low/high nibble tables
// and XOR the result into out (out[i] ^= mul(coeff, in[i])). Kernel
// contract: len(in) must be a multiple of 32 (upstream callers pad).
package reedsolomon

import (
	"math/rand"
	"testing"
)

// --- GF(2^8) arithmetic with the AES polynomial 0x11b ---
func gfMul(a, b byte) byte {
	var p byte
	for i := 0; i < 8; i++ {
		if b&1 != 0 {
			p ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1d
		}
		b >>= 1
	}
	return p
}

func buildTables(coeff byte) (low, high [16]byte) {
	for i := 0; i < 16; i++ {
		low[i] = gfMul(byte(i), coeff)
		high[i] = gfMul(byte(i)<<4, coeff)
	}
	return
}

func TestGalMulXor(t *testing.T) {
	prng := rand.New(rand.NewSource(62))
	for _, coeff := range []byte{2, 5, 99} {
		low, high := buildTables(coeff)
		for _, n32 := range []int{1, 2, 4} {
			n := 32 * n32
			in := make([]byte, n)
			out := make([]byte, n)
			orig := make([]byte, n)
			for i := range in {
				in[i] = byte(prng.Intn(256))
				orig[i] = byte(prng.Intn(256))
			}
			want := make([]byte, n)
			for i := range in {
				want[i] = orig[i] ^ gfMul(coeff, in[i])
			}
			copy(out, orig)
			galMulAVX2Xor(low[:], high[:], in, out)
			for i := range in {
				if out[i] != want[i] {
					t.Fatalf("AVX2Xor coeff=%d n=%d: out[%d] = %#x, want %#x", coeff, n, i, out[i], want[i])
				}
			}
			copy(out, orig)
			galMulSSSE3Xor(low[:], high[:], in, out)
			for i := range in {
				if out[i] != want[i] {
					t.Fatalf("SSSE3Xor coeff=%d n=%d: out[%d] = %#x, want %#x", coeff, n, i, out[i], want[i])
				}
			}
		}
	}
}

func BenchmarkGalMulAVX2Xor(b *testing.B) {
	low, high := buildTables(2)
	in := make([]byte, 32*64)
	out := make([]byte, 32*64)
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		galMulAVX2Xor(low[:], high[:], in, out)
	}
}

func BenchmarkGalMulSSSE3Xor(b *testing.B) {
	low, high := buildTables(2)
	in := make([]byte, 32*64)
	out := make([]byte, 32*64)
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		galMulSSSE3Xor(low[:], high[:], in, out)
	}
}
