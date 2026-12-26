package sha256

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha2", Fn: block},
}

// TestPortPartial covers lengths that are not whole blocks. Not recorded: the AVX2
// code reads and compresses memory behind p for them.
func TestPortPartial(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for n := 0; n < 260; n++ {
			p := golden.Place[byte](n, n)
			golden.Fill(rng, p)
			var d Digest
			golden.Fill(rng, d.h[:])
			want := d
			refBlock(&want.h, p)
			im.Fn(&d, p)
			if d != want {
				t.Fatalf("%s n=%d: got %+v want %+v", im.Name, n, d, want)
			}
		}
	})
}
