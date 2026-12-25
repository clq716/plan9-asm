package mlkem

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/ringCompressAndEncode4AVX2/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringCompressAndEncode4NEON},
}

func init() {
	portOther = func(out []byte, f *ringElement) {
		upstream.RingCompressAndEncode4NEON(out, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
