package mlkem

import (
	"unsafe"

	"plan9asm/arm64/decodeAndDecompressU11AVX2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: decodeAndDecompressU11NEON},
}

func init() {
	portOther = func(dst []ringElement, c []byte) {
		upstream.DecodeAndDecompressU11NEON(unsafe.Slice((*[256]uint16)(unsafe.Pointer(unsafe.SliceData(dst))), len(dst)), c)
	}
}
