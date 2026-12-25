package xxhash

import (
	"math/rand/v2"

	"plan9asm/arm64/internal/golden"
)

func portBytes(v portKey) []byte { return []byte{v} }

func portFill(rng *rand.Rand, v []portKey, k int) {
	if k == 1 {
		golden.FillEdge(rng, v)
		return
	}
	golden.Fill(rng, v)
}
