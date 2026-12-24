//go:build amd64

// Differential test of galMulAVX2 / galMulSSSE3 (klauspost reedsolomon):
// out[i] = mul(coeff, in[i]) in GF(2^8) with polynomial 0x11b, where the
// 16-byte low/high tables passed by the caller are built from the same math.
// Kernel contract: len(in) must be a multiple of 32 (upstream callers pad).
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

func refGalMul(out, in []byte, low, high *[16]byte) {
	for i := range in {
		out[i] = low[in[i]&0xf] ^ high[in[i]>>4]
	}
}
func TestGalMul(t *testing.T) {
	prng := rand.New(rand.NewSource(61))
	for _, coeff := range []byte{2, 3, 7, 200} {
		low, high := buildTables(coeff)
		for _, n32 := range []int{1, 2, 8} {
			n := 32 * n32
			in := make([]byte, n)
			for i := range in {
				in[i] = byte(prng.Intn(256))
			}
			out := make([]byte, n)
			galMulAVX2(low[:], high[:], in, out)
			want := make([]byte, n)
			refGalMul(want, in, &low, &high)
			for i := range in {
				if out[i] != want[i] {
					t.Fatalf("coeff=%d n=%d: out[%d] = %#x, want %#x", coeff, n, i, out[i], want[i])
				}
			}
			galMulSSSE3(low[:], high[:], in, out)
			for i := range in {
				if out[i] != want[i] {
					t.Fatalf("SSSE3 coeff=%d n=%d: out[%d] = %#x, want %#x", coeff, n, i, out[i], want[i])
				}
			}
		}
	}
	// Known vector: multiplication by 2 is a left shift with 0x1d feedback.
	low, high := buildTables(2)
	in32 := make([]byte, 32)
	copy(in32, []byte{1, 2, 128})
	out := make([]byte, 32)
	galMulAVX2(low[:], high[:], in32, out)
	for i, v := range []byte{1, 2, 128} {
		want := gfMul(v, 2)
		if out[i] != want {
			t.Fatalf("known: out[%d] = %#x, want %#x", i, out[i], want)
		}
	}
}

func BenchmarkGalMulAVX2(b *testing.B) {
	low, high := buildTables(2)
	in := make([]byte, 32*64)
	out := make([]byte, 32*64)
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		galMulAVX2(low[:], high[:], in, out)
	}
}

func BenchmarkGalMulSSSE3(b *testing.B) {
	low, high := buildTables(2)
	in := make([]byte, 32*64)
	out := make([]byte, 32*64)
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		galMulSSSE3(low[:], high[:], in, out)
	}
}
