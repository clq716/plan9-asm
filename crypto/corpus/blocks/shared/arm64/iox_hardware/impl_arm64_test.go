package hardware

import (
	"testing"

	"plan9asm/crypto/corpus/blocks/shared/arm64/iox_hardware/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: blocksNEON},
}

// portOther benchmarks golang.org/x/crypto, which handles only groups of 256 bytes.
func portOther(b *testing.B, label string, p []byte) {
	if len(p)%256 == 0 {
		golden.Ref(b, "asm:xcrypto", label, len(p), func(N int) {
			for i := 0; i < N; i++ {
				upstream.XORKeyStream(p, p, new([8]uint32), new([3]uint32), new(uint32))
			}
		})
	}
}
