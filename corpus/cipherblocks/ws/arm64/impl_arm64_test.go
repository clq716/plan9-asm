package ws

import (
	"bytes"
	"testing"

	"plan9asm/corpus/cipherblocks/ws/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: cipherBlocksNEON}}

// portOther is the arm64 kernel of gobwas/ws.
var portOther portFn = upstream.CipherBlocks

// TestPortPartial covers lengths that run past the slice on amd64: the last
// incomplete block stays as it is.
func TestPortPartial(t *testing.T) {
	rng := golden.NewRand(2)
	for n := 0; n < 300; n++ {
		p := golden.Place[byte](n/2, n)
		golden.Fill(rng, p)
		want := bytes.Clone(p)
		refCipherBytes(want[:n&^15], 0x12345678)
		cipherBlocksNEON(p, 0x12345678)
		if d := golden.Diff(p, want); d != "" {
			t.Fatalf("n=%d: %s", n, d)
		}
	}
}
