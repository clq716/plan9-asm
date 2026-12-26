package sha3

import (
	"math/bits"
	"math/rand"
	"testing"
)

// reference Keccak-f[1600] (state: 25 words, word w = x + 5*y at bytes 8w..),
// implemented directly from the specification.
var keccakRC = [24]uint64{
	0x0000000000000001, 0x0000000000008082, 0x800000000000808A, 0x8000000080008000,
	0x000000000000808B, 0x0000000080000001, 0x8000000080008081, 0x8000000000008009,
	0x000000000000008A, 0x0000000000000088, 0x0000000080008009, 0x000000008000000A,
	0x000000008000808B, 0x800000000000008B, 0x8000000000008089, 0x8000000000008003,
	0x8000000000008002, 0x8000000000000080, 0x000000000000800A, 0x800000008000000A,
	0x8000000080008081, 0x8000000000008080, 0x0000000080000001, 0x8000000080008008,
}

var keccakRotR = [5][5]int{
	{0, 36, 3, 41, 18},
	{1, 44, 10, 45, 2},
	{62, 6, 43, 15, 61},
	{28, 55, 25, 21, 56},
	{27, 20, 39, 8, 14},
}

func refKeccakF1600(a *[25]uint64) {
	var A [5][5]uint64
	for x := 0; x < 5; x++ {
		for y := 0; y < 5; y++ {
			A[x][y] = a[x+5*y]
		}
	}
	for round := 0; round < 24; round++ {
		var C, D [5]uint64
		var B [5][5]uint64
		for x := 0; x < 5; x++ {
			C[x] = A[x][0] ^ A[x][1] ^ A[x][2] ^ A[x][3] ^ A[x][4]
		}
		for x := 0; x < 5; x++ {
			D[x] = C[(x+4)%5] ^ bits.RotateLeft64(C[(x+1)%5], 1)
		}
		for x := 0; x < 5; x++ {
			for y := 0; y < 5; y++ {
				A[x][y] ^= D[x]
			}
		}
		for x := 0; x < 5; x++ {
			for y := 0; y < 5; y++ {
				B[y][(2*x+3*y)%5] = bits.RotateLeft64(A[x][y], keccakRotR[x][y])
			}
		}
		for x := 0; x < 5; x++ {
			for y := 0; y < 5; y++ {
				A[x][y] = B[x][y] ^ (^B[(x+1)%5][y] & B[(x+2)%5][y])
			}
		}
		A[0][0] ^= keccakRC[round]
	}
	for x := 0; x < 5; x++ {
		for y := 0; y < 5; y++ {
			a[x+5*y] = A[x][y]
		}
	}
}

type state200 = [200]byte

func toWords(s *state200) [25]uint64 {
	var w [25]uint64
	for i := range w {
		for k := 0; k < 8; k++ {
			w[i] |= uint64(s[i*8+k]) << (8 * uint(k))
		}
	}
	return w
}

func putWords(s *state200, w *[25]uint64) {
	for i := range w {
		for k := 0; k < 8; k++ {
			s[i*8+k] = byte(w[i] >> (8 * uint(k)))
		}
	}
}

func TestKeccakF1600x4AVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(472))
	for iter := 0; iter < 20; iter++ {
		var s0, s1, s2, s3 state200
		bufs := []*state200{&s0, &s1, &s2, &s3}
		for _, b := range bufs {
			rng.Read(b[:])
		}
		origs := [4]state200{s0, s1, s2, s3}
		ptrs := []*state200{&s0, &s1, &s2, &s3}
		if iter%2 == 0 {
			ptrs[2] = &s0 // duplicate pointer, like upstream keccakF1600Multi
		}
		keccakF1600x4AVX2(ptrs[0], ptrs[1], ptrs[2], ptrs[3])
		for li, b := range ptrs {
			oi := li
			if ptrs[li] == &s0 {
				oi = 0
			}
			w := toWords(&origs[oi])
			refKeccakF1600(&w)
			var want state200
			putWords(&want, &w)
			for i := 0; i < 200; i++ {
				if b[i] != want[i] {
					t.Fatalf("iter %d lane %d byte %d: got %#x want %#x (got[:32]=%x want[:32]=%x)", iter, li, i, b[i], want[i], b[:32], want[:32])
				}
			}
		}
	}
}

func BenchmarkKeccakF1600x4AVX2(b *testing.B) {
	var s0, s1, s2, s3 state200
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		keccakF1600x4AVX2(&s0, &s1, &s2, &s3)
	}
}
