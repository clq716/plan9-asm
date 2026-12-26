package blake2b

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: hashBlocks}}

// The amd64 loop runs past the end of an empty slice, so this is not recorded.
func TestPortEmpty(t *testing.T) {
	h, c := refIV, [2]uint64{1, 2}
	hashBlocks(&h, &c, ^uint64(0), golden.Place[byte](1, 0))
	if h != refIV || c != [2]uint64{1, 2} {
		t.Fatalf("no blocks: h=%016x c=%016x changed", h, c)
	}
}

// The amd64 version compares the new low counter word as a signed number and so
// adds a wrong carry for every block that leaves it at 2^63 or more. This one
// has the 128-bit counter of RFC 7693, also when the carry comes in a later block.
func TestPortLargeCounter(t *testing.T) {
	rng := golden.NewRand(2)
	for _, lo := range []uint64{1<<63 - 129, 1<<63 - 128, 1<<63 - 1, 1 << 63, 1<<63 + 1, 1<<64 - 385, 1<<64 - 384, 1<<64 - 257, 1<<64 - 256, 1<<64 - 129} {
		for i, hi := range []uint64{0, 1, 1<<63 - 1, 1<<64 - 1} {
			h, c := portState(rng, i)
			c[0], c[1] = lo, hi
			blocks := golden.Place[byte](i, 128*4)
			golden.Fill(rng, blocks)
			wh, wc := *h, *c
			refBlocks(&wh, &wc, 0, blocks)
			hashBlocks(h, c, 0, blocks)
			if *h != wh || *c != wc {
				t.Fatalf("counter %016x %016x: got h=%016x c=%016x want h=%016x c=%016x", lo, hi, *h, *c, wh, wc)
			}
		}
	}
}
