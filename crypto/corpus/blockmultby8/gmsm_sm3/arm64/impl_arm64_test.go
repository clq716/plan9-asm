package sm3

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sm3", Need: "asimd sm3", Fn: blockMultBy8}}

// The amd64 loop does not end when blocks is not positive, so this is not
// recorded.
func TestPortNone(t *testing.T) {
	for _, blocks := range []int{0, -1} {
		var dig [8]*[8]uint32
		var p [8]*byte
		for i := range dig {
			iv := refIV
			dig[i], p[i] = &iv, golden.New[byte](i)
		}
		blockMultBy8(&dig[0], &p[0], golden.New[byte](1), blocks)
		for i := range dig {
			if *dig[i] != refIV {
				t.Fatalf("blocks=%d: state %d changed to %08x", blocks, i, *dig[i])
			}
		}
	}
}
