package mlkem

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/ringcompressandencode10avx2/gmsm_mlkem/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringCompressAndEncode10NEON},
}

func init() {
	portOther = func(out []byte, f *ringElement) {
		upstream.RingCompressAndEncode10NEON(out, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
