package sm3

import (
	"testing"

	"plan9asm/crypto/corpus/blockavx2/shared/arm64/gmsm_sm3/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sm3", Need: "asimd sm3", Fn: block}}

func init() {
	portOther = func(dig *digest, p []byte) { upstream.BlockSM3NI(dig.h[:], p, &refK[0]) }
}

// The amd64 loop runs past the end of a message without a whole block, so this
// is not recorded.
func TestPortShort(t *testing.T) {
	for i, n := range []int{0, 1, 63} {
		d := digest{h: refIV}
		want := d
		block(&d, golden.Place[byte](i, n))
		if d != want {
			t.Fatalf("%d bytes: digest changed to %08x", n, d.h)
		}
	}
}
