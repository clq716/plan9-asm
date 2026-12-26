package argon2

import (
	"math/rand"
	"testing"
)

// block is the 1024-byte Argon2 block: 128 little-endian uint64 words.
type block [128]uint64

// refXor is out ^= a ^ b ^ c, which xorBlocksSSE2 computes 16 bytes at a time.
func refXor(out, a, b, c *block) {
	for i := range out {
		out[i] ^= a[i] ^ b[i] ^ c[i]
	}
}

const frozenOut0 = 0xa5a5a5a5a5a5a5a5

// Frozen vector: the words below are set, every other word of a, b and c is
// zero and every word of out starts as frozenOut0.
var (
	frozenA = map[int]uint64{
		0: 0x1111111111111111, 1: 0x2222222222222222,
		126: 0xeeeeeeeeeeeeeeee, 127: 0xffffffffffffffff,
	}
	frozenB = map[int]uint64{
		0: 0x0101010101010101, 64: 0x8080808080808080,
		127: 0x0f0f0f0f0f0f0f0f,
	}
	frozenC = map[int]uint64{
		32: 0xffffffffffffffff, 127: 0x123456789abcdef0,
	}
	// out0 ^ a ^ b ^ c of the three maps above.
	frozenXorOut = map[int]uint64{
		0: 0xb5b5b5b5b5b5b5b5, 1: 0x8787878787878787,
		32: 0x5a5a5a5a5a5a5a5a, 64: 0x2525252525252525,
		126: 0x4b4b4b4b4b4b4b4b, 127: 0x4761032dcfe98ba5,
	}
)

func fillBlock(dst *block, m map[int]uint64) {
	for i := range dst {
		dst[i] = 0
	}
	for i, v := range m {
		dst[i] = v
	}
}

func randBlock(rng *rand.Rand, dst *block) {
	for i := range dst {
		dst[i] = rng.Uint64()
	}
}

func TestXorBlocksSSE2(t *testing.T) {
	var a, b, c, out block
	fillBlock(&a, frozenA)
	fillBlock(&b, frozenB)
	fillBlock(&c, frozenC)
	for i := range out {
		out[i] = frozenOut0
	}
	xorBlocksSSE2(&out, &a, &b, &c)
	for i := range out {
		want := uint64(frozenOut0)
		if v, ok := frozenXorOut[i]; ok {
			want = v
		}
		if out[i] != want {
			t.Fatalf("frozen vector: out[%d] = %#x, want %#x", i, out[i], want)
		}
	}

	rng := rand.New(rand.NewSource(23))
	for iter := 0; iter < 50; iter++ {
		var a, b, c, out, want block
		randBlock(rng, &a)
		randBlock(rng, &b)
		randBlock(rng, &c)
		randBlock(rng, &out)
		want = out
		refXor(&want, &a, &b, &c)
		xorBlocksSSE2(&out, &a, &b, &c)
		if out != want {
			for i := range out {
				if out[i] != want[i] {
					t.Fatalf("iter %d: out[%d] = %#x, want %#x", iter, i, out[i], want[i])
				}
			}
		}
	}

	// Each 16-byte chunk is read before it is written, so out may alias any
	// of the three inputs; the aliased input then cancels itself out.
	fillBlock(&a, frozenA)
	fillBlock(&b, frozenB)
	fillBlock(&c, frozenC)
	for _, alias := range []int{0, 1, 2} {
		var x, expect block
		switch alias {
		case 0:
			x = a
			xorBlocksSSE2(&x, &x, &b, &c)
			for i := range expect {
				expect[i] = b[i] ^ c[i]
			}
		case 1:
			x = b
			xorBlocksSSE2(&x, &a, &x, &c)
			for i := range expect {
				expect[i] = a[i] ^ c[i]
			}
		case 2:
			x = c
			xorBlocksSSE2(&x, &a, &b, &x)
			for i := range expect {
				expect[i] = a[i] ^ b[i]
			}
		}
		if x != expect {
			t.Fatalf("alias %d: got %v, want %v", alias, x, expect)
		}
	}
}

func BenchmarkXorBlocksSSE2(b *testing.B) {
	rng := rand.New(rand.NewSource(24))
	var x, y, z, out block
	randBlock(rng, &x)
	randBlock(rng, &y)
	randBlock(rng, &z)
	b.SetBytes(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorBlocksSSE2(&out, &x, &y, &z)
	}
}
