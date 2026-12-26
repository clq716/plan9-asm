package mlkem

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/ringcompressandencode11avx2/gmsm_mlkem/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: ringCompressAndEncode11NEON},
}

func init() {
	portOther = func(out []byte, f *ringElement) {
		upstream.RingCompressAndEncode11NEON(out, (*[256]uint16)(unsafe.Pointer(f)))
	}
}
