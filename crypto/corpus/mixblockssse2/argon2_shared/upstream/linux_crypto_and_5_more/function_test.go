package argon2

import (
	"math/rand"
	"testing"
)

// block is the 1024-byte Argon2 block: 128 little-endian uint64 words.
type block [128]uint64

// refMix is out = a ^ b ^ c, which mixBlocksSSE2 computes 16 bytes at a time.
func refMix(out, a, b, c *block) {
	for i := range out {
		out[i] = a[i] ^ b[i] ^ c[i]
	}
}

// Frozen vector: the words below are set, every other word is zero.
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
	// a ^ b ^ c of the three maps above.
	frozenMixOut = map[int]uint64{
		0: 0x1010101010101010, 1: 0x2222222222222222,
		32: 0xffffffffffffffff, 64: 0x8080808080808080,
		126: 0xeeeeeeeeeeeeeeee, 127: 0xe2c4a6886a4c2e00,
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

func TestMixBlocksSSE2(t *testing.T) {
	var a, b, c, out block
	fillBlock(&a, frozenA)
	fillBlock(&b, frozenB)
	fillBlock(&c, frozenC)
	for i := range out {
		out[i] = 0xdeadbeefdeadbeef
	}
	mixBlocksSSE2(&out, &a, &b, &c)
	for i := range out {
		if want := frozenMixOut[i]; out[i] != want {
			t.Fatalf("frozen vector: out[%d] = %#x, want %#x", i, out[i], want)
		}
	}

	rng := rand.New(rand.NewSource(21))
	for iter := 0; iter < 50; iter++ {
		var a, b, c, out, want block
		randBlock(rng, &a)
		randBlock(rng, &b)
		randBlock(rng, &c)
		randBlock(rng, &out)
		want = out
		refMix(&want, &a, &b, &c)
		mixBlocksSSE2(&out, &a, &b, &c)
		if out != want {
			for i := range out {
				if out[i] != want[i] {
					t.Fatalf("iter %d: out[%d] = %#x, want %#x", iter, i, out[i], want[i])
				}
			}
		}
	}

	// Each 16-byte chunk is read before it is written, so out may alias any
	// of the three inputs.
	var want block
	fillBlock(&a, frozenA)
	fillBlock(&b, frozenB)
	fillBlock(&c, frozenC)
	refMix(&want, &a, &b, &c)
	for _, alias := range []int{0, 1, 2} {
		var x block
		switch alias {
		case 0:
			x = a
			mixBlocksSSE2(&x, &x, &b, &c)
		case 1:
			x = b
			mixBlocksSSE2(&x, &a, &x, &c)
		case 2:
			x = c
			mixBlocksSSE2(&x, &a, &b, &x)
		}
		if x != want {
			t.Fatalf("alias %d: got %v, want %v", alias, x, want)
		}
	}
}

func BenchmarkMixBlocksSSE2(b *testing.B) {
	rng := rand.New(rand.NewSource(22))
	var x, y, z, out block
	randBlock(rng, &x)
	randBlock(rng, &y)
	randBlock(rng, &z)
	b.SetBytes(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mixBlocksSSE2(&out, &x, &y, &z)
	}
}
