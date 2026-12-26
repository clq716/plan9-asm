package mlkem

import (
	"unsafe"

	"plan9asm/crypto/corpus/decodeanddecompressu11avx2/gmsm_mlkem/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: decodeAndDecompressU11NEON},
}

func init() {
	portOther = func(dst []ringElement, c []byte) {
		upstream.DecodeAndDecompressU11NEON(unsafe.Slice((*[256]uint16)(unsafe.Pointer(unsafe.SliceData(dst))), len(dst)), c)
	}
}
