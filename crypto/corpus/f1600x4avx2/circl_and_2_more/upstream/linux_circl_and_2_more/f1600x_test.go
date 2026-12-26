package keccakf1600

import (
	"math/bits"
	"math/rand"
	"testing"
	"unsafe"
)

// Standard Keccak-f[1600] round constants (upstream sha3.RC).
var rcTable = [24]uint64{
	0x0000000000000001, 0x0000000000008082, 0x800000000000808A, 0x8000000080008000,
	0x000000000000808B, 0x0000000080000001, 0x8000000080008081, 0x8000000000008009,
	0x000000000000008A, 0x0000000000000088, 0x0000000080008009, 0x000000008000000A,
	0x000000008000808B, 0x800000000000008B, 0x8000000000008089, 0x8000000000008003,
	0x8000000000008002, 0x8000000000000080, 0x000000000000800A, 0x800000008000000A,
	0x8000000080008081, 0x8000000000008080, 0x0000000080000001, 0x8000000080008008,
}

var rotR = [5][5]int{
	{0, 36, 3, 41, 18},
	{1, 44, 10, 45, 2},
	{62, 6, 43, 15, 61},
	{28, 55, 25, 21, 56},
	{27, 20, 39, 8, 14},
}

// refKeccakF1600 applies rounds Keccak-f rounds starting at round constant
// index startRound. Regular = (0, 24); turbo is the 12-round Keccak-p[1600,12]
// variant = last 12 rounds (startRound 12), matching the asm's rc+0x60 and
// 3 loop iterations.
func refKeccakF1600(a *[25]uint64, startRound, rounds int) {
	var A [5][5]uint64
	for x := 0; x < 5; x++ {
		for y := 0; y < 5; y++ {
			A[x][y] = a[x+5*y]
		}
	}
	for round := 0; round < rounds; round++ {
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
				B[y][(2*x+3*y)%5] = bits.RotateLeft64(A[x][y], rotR[x][y])
			}
		}
		for x := 0; x < 5; x++ {
			for y := 0; y < 5; y++ {
				A[x][y] = B[x][y] ^ (^B[(x+1)%5][y] & B[(x+2)%5][y])
			}
		}
		A[0][0] ^= rcTable[startRound+round]
	}
	for x := 0; x < 5; x++ {
		for y := 0; y < 5; y++ {
			a[x+5*y] = A[x][y]
		}
	}
}

// refPermuteX4 permutes the 4 interleaved lanes (state[4*j+i] is lane i word j).
func refPermuteX4(state []uint64, turbo bool) {
	start, rounds := 0, 24
	if turbo {
		start, rounds = 12, 12
	}
	var buf [25]uint64
	for i := 0; i < 4; i++ {
		for j := 0; j < 25; j++ {
			buf[j] = state[4*j+i]
		}
		refKeccakF1600(&buf, start, rounds)
		for j := 0; j < 25; j++ {
			state[4*j+i] = buf[j]
		}
	}
}

// upstream permutationOfZeroes: Keccak-f[1600] of the all-zero state.
var permutationOfZeroes = [25]uint64{
	0xF1258F7940E1DDE7, 0x84D5CCF933C0478A, 0xD598261EA65AA9EE,
	0xBD1547306F80494D, 0x8B284E056253D057, 0xFF97A42D7F8E6FD4,
	0x90FEE5A0A44647C4, 0x8C5BDA0CD6192E76, 0xAD30A6F71B19059C,
	0x30935AB7D08FFC64, 0xEB5AA93F2317D635, 0xA9A6E6260D712103,
	0x81A57C16DBCF555F, 0x43B831CD0347C826, 0x01F22F1A11A5569F,
	0x05E5635A21D9AE61, 0x64BEFEF28CC970F2, 0x613670957BC46611,
	0xB87C5A554FD00ECB, 0x8C3EE88A1CCF32C8, 0x940C7922AE3A2614,
	0x1841F924A2C509E4, 0x16F53526E70465C2, 0x75F644E97F30A13B,
	0xEAF1FF7B5CECA249,
}

// stateX4 mirrors upstream StateX4: 100 interleaved uint64s preceded by up to
// 3 words of headroom so the first word is 32-byte aligned (VMOVDQA requires
// it). The caller checks the real address before entering the kernel.
type stateX4 struct {
	a      [104]uint64
	offset int
}

func (s *stateX4) initialize() []uint64 {
	base := uintptr(unsafe.Pointer(&s.a[0]))
	rem := int(base&31) >> 3
	if rem != 0 {
		s.offset = 4 - rem
	}
	a := s.a[s.offset : s.offset+100]
	if uintptr(unsafe.Pointer(&a[0]))%32 != 0 {
		panic("stateX4: not 32-byte aligned")
	}
	return a
}

func TestF1600x4AVX2(t *testing.T) {
	// Upstream known-answer vector for the regular 24-round permutation: all
	// four interleaved lanes of the zero state become permutationOfZeroes.
	var s stateX4
	a := s.initialize()
	if uintptr(unsafe.Pointer(&a[0]))%32 != 0 {
		t.Fatalf("state not 32-byte aligned: %p", &a[0])
	}
	rc := rcTable
	f1600x4AVX2(&a[0], &rc, false)
	for j := 0; j < 25; j++ {
		for i := 0; i < 4; i++ {
			if a[4*j+i] != permutationOfZeroes[j] {
				t.Fatalf("zero vector regular: lane %d word %d = %#x want %#x", i, j, a[4*j+i], permutationOfZeroes[j])
			}
		}
	}
	if rc != rcTable {
		t.Fatalf("round constant table modified by regular call")
	}

	// Regular and turbo paths against the scalar reference over random states.
	rng := rand.New(rand.NewSource(507))
	for _, tc := range []struct {
		turbo bool
		start int
		round int
	}{{false, 0, 24}, {true, 12, 12}} {
		for iter := 0; iter < 32; iter++ {
			var st stateX4
			got := st.initialize()
			want := make([]uint64, 100)
			for i := range got {
				v := rng.Uint64()
				got[i] = v
				want[i] = v
			}
			rc := rcTable
			f1600x4AVX2(&got[0], &rc, tc.turbo)
			refPermuteX4(want, tc.turbo)
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("turbo=%v iter=%d word %d: got %#x want %#x", tc.turbo, iter, i, got[i], want[i])
				}
			}
			if rc != rcTable {
				t.Fatalf("turbo=%v iter=%d: round constant table modified", tc.turbo, iter)
			}
		}
	}
}

func benchF1600x4(b *testing.B, turbo bool) {
	var st stateX4
	a := st.initialize()
	if uintptr(unsafe.Pointer(&a[0]))%32 != 0 {
		b.Fatalf("state not 32-byte aligned: %p", &a[0])
	}
	rc := rcTable
	b.SetBytes(1600)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f1600x4AVX2(&a[0], &rc, turbo)
	}
	b.StopTimer()
	if rc != rcTable {
		b.Fatalf("round constant table modified")
	}
}

func BenchmarkF1600x4AVX2(b *testing.B)      { benchF1600x4(b, false) }
func BenchmarkF1600x4AVX2Turbo(b *testing.B) { benchF1600x4(b, true) }
