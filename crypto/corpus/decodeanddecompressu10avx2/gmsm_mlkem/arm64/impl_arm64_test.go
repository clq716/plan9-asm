package mlkem

import (
	"unsafe"

	"plan9asm/crypto/corpus/decodeanddecompressu10avx2/gmsm_mlkem/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: decodeAndDecompressU10NEON},
}

func init() {
	portOther = func(dst []ringElement, c []byte) {
		upstream.DecodeAndDecompressU10NEON(unsafe.Slice((*[256]uint16)(unsafe.Pointer(unsafe.SliceData(dst))), len(dst)), c)
	}
}
