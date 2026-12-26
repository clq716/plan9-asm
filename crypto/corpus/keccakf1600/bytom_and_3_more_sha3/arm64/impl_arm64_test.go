package sha3

import (
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/keccakf1600/bytom_and_3_more_sha3/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: keccakF1600},
}

// portRefs measures the assembly of the Go standard library.
func portRefs(b *testing.B, a *[25]uint64) {
	golden.Ref(b, "asm:std", "state", 200, func(N int) {
		for i := 0; i < N; i++ {
			upstream.KeccakF1600((*[200]byte)(unsafe.Pointer(a)))
		}
	})
}
