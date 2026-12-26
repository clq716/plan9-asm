package mlkem

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/ringdecodeanddecompress4avx2/gmsm_mlkem/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringDecodeAndDecompress4NEON},
}

func init() {
	portOther = func(b *[128]byte, f *ringElement) {
		upstream.RingDecodeAndDecompress4NEON(b, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
