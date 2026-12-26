package keccakf1600

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "sha3", Fn: f1600x4NEON},
}

// The amd64 version faults on a state that is not aligned to 32 bytes, so these
// calls are not recorded.
func TestPortUnaligned(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for i := 0; i < 16; i++ {
			s := (*[100]uint64)(golden.Off[uint64](8*(i%8), 100))
			golden.Fill(rng, s[:])
			want := *s
			refPermute4(&want, func(a *[25]uint64) { refPermute(a, refRC[:]) })
			im.Fn(&s[0], &refRC, false)
			if d := golden.Diff(s[:], want[:]); d != "" {
				t.Fatalf("%s offset %d: %s", im.Name, 8*(i%8), d)
			}
		}
	})
}
