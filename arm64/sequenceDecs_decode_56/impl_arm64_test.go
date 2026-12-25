package zstd

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/sequenceDecs_decode_56/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: sequenceDecs_decode_56}}

func init() {
	portOther = func(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) int {
		return upstream.Decode56(unsafe.Pointer(s), unsafe.Pointer(br), unsafe.Pointer(ctx))
	}
}
