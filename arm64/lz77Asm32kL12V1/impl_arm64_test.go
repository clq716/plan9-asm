package deflate

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/lz77Asm32kL12V1/upstream"
)

// portOther is the existing arm64 kernel. It chooses other matches, so only its
// speed is compared.
func init() {
	portOther = func(ctx *level1context, input []byte, processed, offset int, tokens []token, maxToken int) int {
		n, _ := upstream.Lz77(unsafe.Pointer(ctx), input, processed, offset, unsafe.Slice((*uint32)(unsafe.SliceData(tokens)), cap(tokens))[:len(tokens)], maxToken)
		return n
	}
}

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve crc32", Fn: lz77Asm32kL12V1},
}
