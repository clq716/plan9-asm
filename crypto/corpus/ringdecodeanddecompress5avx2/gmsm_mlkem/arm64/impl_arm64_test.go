package mlkem

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/ringdecodeanddecompress5avx2/gmsm_mlkem/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringDecodeAndDecompress5NEON},
}

func init() {
	portOther = func(b *[160]byte, f *ringElement) {
		upstream.RingDecodeAndDecompress5NEON(b, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
