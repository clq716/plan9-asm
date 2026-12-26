package chacha20

import (
	"encoding/binary"
	"math/bits"
	"math/rand"
	"testing"
)

const stateSize = 16
const BlockSize = 64
const chachaRounds = 20

var (
	sigma0 = uint32(0x61707865)
	sigma1 = uint32(0x3320646e)
	sigma2 = uint32(0x79622d32)
	sigma3 = uint32(0x6b206574)
)

// refBlocks is the upstream chacha20_ref.go blocksRef core: the state is
// [sigma, key(8 words), 64-bit block counter in x[12]/x[13], nonce x[14]/x[15]]
// (the caller initializes x[0..3] to sigma as ReKey does). Each block XORs the
// keystream into in and advances the 64-bit block counter.
func refBlocks(x *[stateSize]uint32, in, out []byte, nrBlocks int) {
	for n := 0; n < nrBlocks; n++ {
		x0, x1, x2, x3 := x[0], x[1], x[2], x[3]
		x4, x5, x6, x7, x8, x9, x10, x11, x12, x13, x14, x15 := x[4], x[5], x[6], x[7], x[8], x[9], x[10], x[11], x[12], x[13], x[14], x[15]
		for i := chachaRounds; i > 0; i -= 2 {
			// column rounds
			x0 += x4
			x12 ^= x0
			x12 = bits.RotateLeft32(x12, 16)
			x8 += x12
			x4 ^= x8
			x4 = bits.RotateLeft32(x4, 12)
			x0 += x4
			x12 ^= x0
			x12 = bits.RotateLeft32(x12, 8)
			x8 += x12
			x4 ^= x8
			x4 = bits.RotateLeft32(x4, 7)

			x1 += x5
			x13 ^= x1
			x13 = bits.RotateLeft32(x13, 16)
			x9 += x13
			x5 ^= x9
			x5 = bits.RotateLeft32(x5, 12)
			x1 += x5
			x13 ^= x1
			x13 = bits.RotateLeft32(x13, 8)
			x9 += x13
			x5 ^= x9
			x5 = bits.RotateLeft32(x5, 7)

			x2 += x6
			x14 ^= x2
			x14 = bits.RotateLeft32(x14, 16)
			x10 += x14
			x6 ^= x10
			x6 = bits.RotateLeft32(x6, 12)
			x2 += x6
			x14 ^= x2
			x14 = bits.RotateLeft32(x14, 8)
			x10 += x14
			x6 ^= x10
			x6 = bits.RotateLeft32(x6, 7)

			x3 += x7
			x15 ^= x3
			x15 = bits.RotateLeft32(x15, 16)
			x11 += x15
			x7 ^= x11
			x7 = bits.RotateLeft32(x7, 12)
			x3 += x7
			x15 ^= x3
			x15 = bits.RotateLeft32(x15, 8)
			x11 += x15
			x7 ^= x11
			x7 = bits.RotateLeft32(x7, 7)

			// diagonal rounds
			x0 += x5
			x15 ^= x0
			x15 = bits.RotateLeft32(x15, 16)
			x10 += x15
			x5 ^= x10
			x5 = bits.RotateLeft32(x5, 12)
			x0 += x5
			x15 ^= x0
			x15 = bits.RotateLeft32(x15, 8)
			x10 += x15
			x5 ^= x10
			x5 = bits.RotateLeft32(x5, 7)

			x1 += x6
			x12 ^= x1
			x12 = bits.RotateLeft32(x12, 16)
			x11 += x12
			x6 ^= x11
			x6 = bits.RotateLeft32(x6, 12)
			x1 += x6
			x12 ^= x1
			x12 = bits.RotateLeft32(x12, 8)
			x11 += x12
			x6 ^= x11
			x6 = bits.RotateLeft32(x6, 7)

			x2 += x7
			x13 ^= x2
			x13 = bits.RotateLeft32(x13, 16)
			x8 += x13
			x7 ^= x8
			x7 = bits.RotateLeft32(x7, 12)
			x2 += x7
			x13 ^= x2
			x13 = bits.RotateLeft32(x13, 8)
			x8 += x13
			x7 ^= x8
			x7 = bits.RotateLeft32(x7, 7)

			x3 += x4
			x14 ^= x3
			x14 = bits.RotateLeft32(x14, 16)
			x9 += x14
			x4 ^= x9
			x4 = bits.RotateLeft32(x4, 12)
			x3 += x4
			x14 ^= x3
			x14 = bits.RotateLeft32(x14, 8)
			x9 += x14
			x4 ^= x9
			x4 = bits.RotateLeft32(x4, 7)
		}
		words := [16]uint32{
			x0 + x[0], x1 + x[1], x2 + x[2], x3 + x[3],
			x4 + x[4], x5 + x[5], x6 + x[6], x7 + x[7],
			x8 + x[8], x9 + x[9], x10 + x[10], x11 + x[11],
			x12 + x[12], x13 + x[13], x14 + x[14], x15 + x[15],
		}
		base := n * BlockSize
		for i := 0; i < 16; i++ {
			var ks [4]byte
			binary.LittleEndian.PutUint32(ks[:], words[i])
			for k := 0; k < 4; k++ {
				out[base+i*4+k] = in[base+i*4+k] ^ ks[k]
			}
		}
		ctr := uint64(x[12]) | uint64(x[13])<<32
		ctr++
		x[12] = uint32(ctr)
		x[13] = uint32(ctr >> 32)
	}
}

// draftTC1 is the first 128 keystream bytes of the IETF draft TC1 vector
// (all-zero key and nonce, counter 0), copied from upstream chacha20_test.go.
var draftTC1 = []byte{
	0x76, 0xb8, 0xe0, 0xad, 0xa0, 0xf1, 0x3d, 0x90,
	0x40, 0x5d, 0x6a, 0xe5, 0x53, 0x86, 0xbd, 0x28,
	0xbd, 0xd2, 0x19, 0xb8, 0xa0, 0x8d, 0xed, 0x1a,
	0xa8, 0x36, 0xef, 0xcc, 0x8b, 0x77, 0x0d, 0xc7,
	0xda, 0x41, 0x59, 0x7c, 0x51, 0x57, 0x48, 0x8d,
	0x77, 0x24, 0xe0, 0x3f, 0xb8, 0xd8, 0x4a, 0x37,
	0x6a, 0x43, 0xb8, 0xf4, 0x15, 0x18, 0xa1, 0x1c,
	0xc3, 0x87, 0xb6, 0x69, 0xb2, 0xee, 0x65, 0x86,
	0x9f, 0x07, 0xe7, 0xbe, 0x55, 0x51, 0x38, 0x7a,
	0x98, 0xba, 0x97, 0x7c, 0x73, 0x2d, 0x08, 0x0d,
	0xcb, 0x0f, 0x29, 0xa0, 0x48, 0xe3, 0x65, 0x69,
	0x12, 0xc6, 0x53, 0x3e, 0x32, 0xee, 0x7a, 0xed,
	0x29, 0xb7, 0x21, 0x76, 0x9c, 0xe6, 0x4e, 0x43,
	0xd5, 0x71, 0x33, 0xb0, 0x74, 0xd8, 0x39, 0xd5,
	0x31, 0xed, 0x1f, 0x28, 0x51, 0x0a, 0xfb, 0x45,
	0xac, 0xe1, 0x0a, 0x1f, 0x4b, 0x79, 0x4d, 0x6f,
}

// makeState builds a ChaCha20 state the way upstream Cipher.ReKey does:
// sigma constants in x[0..3], key in x[4..11], 64-bit counter in x[12..13],
// and the 8-byte nonce in x[14..15].
func makeState(rng *rand.Rand) [stateSize]uint32 {
	var x [stateSize]uint32
	x[0], x[1], x[2], x[3] = sigma0, sigma1, sigma2, sigma3
	for i := 4; i < 12; i++ {
		x[i] = rng.Uint32()
	}
	ctr := rng.Uint64()
	x[12], x[13] = uint32(ctr), uint32(ctr>>32)
	x[14], x[15] = rng.Uint32(), rng.Uint32()
	return x
}

func TestBlocksAmd64SSE2(t *testing.T) {
	// Known-answer vector TC1, 2 blocks.
	var x [stateSize]uint32
	x[0], x[1], x[2], x[3] = sigma0, sigma1, sigma2, sigma3
	in := make([]byte, 128)
	out := make([]byte, 128+8)
	for i := range out {
		out[i] = 0xCC
	}
	blocksAmd64SSE2(&x[0], &in[0], &out[0], 2)
	if string(out[:128]) != string(draftTC1) {
		t.Fatalf("TC1 stream mismatch:\n got %x\nwant %x", out[:128], draftTC1)
	}
	for i := 128; i < len(out); i++ {
		if out[i] != 0xCC {
			t.Fatalf("TC1: wrote past 2 blocks at byte %d", i)
		}
	}
	if x[12] != 2 || x[13] != 0 || x[14] != 0 || x[15] != 0 {
		t.Fatalf("TC1 state after 2 blocks: ctr=%d:%d nonce=%d:%d", x[13], x[12], x[15], x[14])
	}
	if x[0] != sigma0 || x[1] != sigma1 || x[2] != sigma2 || x[3] != sigma3 {
		t.Fatalf("TC1: sigma words modified")
	}

	rng := rand.New(rand.NewSource(491))
	for _, nrBlocks := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 16} {
		for iter := 0; iter < 8; iter++ {
			st := makeState(rng)
			in := make([]byte, 64*nrBlocks)
			rng.Read(in)
			out := make([]byte, 64*nrBlocks+8)
			for i := range out {
				out[i] = 0xCC
			}
			xAsm := st
			if nrBlocks > 0 {
				blocksAmd64SSE2(&xAsm[0], &in[0], &out[0], uint(nrBlocks))
			}
			refOut := make([]byte, 64*nrBlocks+8)
			for i := range refOut {
				refOut[i] = 0xCC
			}
			xRef := st
			refBlocks(&xRef, in, refOut, nrBlocks)
			if xAsm != xRef {
				t.Fatalf("nrBlocks=%d iter=%d: state mismatch: got %v want %v", nrBlocks, iter, xAsm, xRef)
			}
			for i := 0; i < 64*nrBlocks; i++ {
				if out[i] != refOut[i] {
					t.Fatalf("nrBlocks=%d iter=%d byte %d: got %#x want %#x", nrBlocks, iter, i, out[i], refOut[i])
				}
			}
			for i := 64 * nrBlocks; i < len(out); i++ {
				if out[i] != 0xCC {
					t.Fatalf("nrBlocks=%d iter=%d: wrote past output at byte %d", nrBlocks, iter, i)
				}
			}
			// In-place XOR (in == out) must produce the same result.
			if nrBlocks > 0 {
				ip := make([]byte, 64*nrBlocks+8)
				copy(ip, in)
				for i := 64 * nrBlocks; i < len(ip); i++ {
					ip[i] = 0xCC
				}
				xIP := st
				blocksAmd64SSE2(&xIP[0], &ip[0], &ip[0], uint(nrBlocks))
				if xIP != xRef {
					t.Fatalf("nrBlocks=%d iter=%d in-place: state mismatch", nrBlocks, iter)
				}
				for i := 0; i < 64*nrBlocks; i++ {
					if ip[i] != refOut[i] {
						t.Fatalf("nrBlocks=%d iter=%d in-place byte %d: got %#x want %#x", nrBlocks, iter, i, ip[i], refOut[i])
					}
				}
				for i := 64 * nrBlocks; i < len(ip); i++ {
					if ip[i] != 0xCC {
						t.Fatalf("nrBlocks=%d iter=%d in-place: wrote past output at byte %d", nrBlocks, iter, i)
					}
				}
			}
		}
	}
}

func BenchmarkBlocksAmd64SSE2(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	x := makeState(rng)
	startCtr := uint64(x[12]) | uint64(x[13])<<32
	const nrBlocks = 64
	in := make([]byte, 64*nrBlocks)
	out := make([]byte, 64*nrBlocks)
	rng.Read(in)
	b.SetBytes(64 * nrBlocks)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blocksAmd64SSE2(&x[0], &in[0], &out[0], nrBlocks)
	}
	b.StopTimer()
	wantCtr := startCtr + uint64(nrBlocks)*uint64(b.N)
	gotCtr := uint64(x[12]) | uint64(x[13])<<32
	if gotCtr != wantCtr {
		b.Fatalf("counter after benchmark = %d, want %d", gotCtr, wantCtr)
	}
}
