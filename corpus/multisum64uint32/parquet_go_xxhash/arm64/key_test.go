//go:build arm64 || plan9_record

package xxhash

import (
	"encoding/binary"
	"math/rand/v2"

	"plan9asm/internal/golden"
)

func portBytes(v portKey) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

func portFill(rng *rand.Rand, v []portKey, k int) {
	if k == 1 {
		golden.FillEdge(rng, v)
		return
	}
	golden.Fill(rng, v)
}
