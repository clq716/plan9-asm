package mlkem

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/ringDecodeAndDecompress4AVX2/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringDecodeAndDecompress4NEON},
}

func init() {
	portOther = func(b *[128]byte, f *ringElement) {
		upstream.RingDecodeAndDecompress4NEON(b, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
