package highwayhash

import (
	"testing"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/updatesse4/highwayhash/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: updateNEON},
}

func init() { portOther["asm:other"] = upstream.UpdateNEON }

// The amd64 original over-reads messages above 32 bytes that are not a multiple
// of 32 bytes long; the arm64 version ignores the incomplete last block.
func TestPartialBlock(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for n := 0; n < 200; n++ {
			for k := 0; k < 2; k++ {
				msg := golden.Place[byte](k, n)
				golden.Fill(rng, msg)
				st := golden.New[[16]uint64](k)
				golden.Fill(rng, st[:])
				want := *st
				refUpdate(&want, msg[:n&^31])
				im.Fn(st, msg)
				if d := golden.Diff(st[:], want[:]); d != "" {
					t.Fatalf("%s n=%d: %s", im.Name, n, d)
				}
			}
		}
	})
}
