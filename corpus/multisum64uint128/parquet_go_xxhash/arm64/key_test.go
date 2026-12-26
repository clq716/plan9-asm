//go:build arm64 || plan9_record

package xxhash

import (
	"math/rand/v2"

	"plan9asm/internal/golden"
)

func portBytes(v portKey) []byte { return v[:] }

func portFill(rng *rand.Rand, v []portKey, k int) {
	for i := range v {
		golden.Fill(rng, v[i][:])
		if k == 1 { // many zero and 0xff bytes
			for j := range v[i] {
				v[i][j] = byte(int8(v[i][j]) >> 7)
			}
		}
	}
}
