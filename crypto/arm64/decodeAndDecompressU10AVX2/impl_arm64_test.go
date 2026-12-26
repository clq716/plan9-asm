package mlkem

import (
	"unsafe"

	"plan9asm/arm64/decodeAndDecompressU10AVX2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: decodeAndDecompressU10NEON},
}

func init() {
	portOther = func(dst []ringElement, c []byte) {
		upstream.DecodeAndDecompressU10NEON(unsafe.Slice((*[256]uint16)(unsafe.Pointer(unsafe.SliceData(dst))), len(dst)), c)
	}
}
