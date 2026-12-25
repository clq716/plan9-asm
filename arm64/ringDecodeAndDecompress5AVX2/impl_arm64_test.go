package mlkem

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/ringDecodeAndDecompress5AVX2/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringDecodeAndDecompress5NEON},
}

func init() {
	portOther = func(b *[160]byte, f *ringElement) {
		upstream.RingDecodeAndDecompress5NEON(b, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
