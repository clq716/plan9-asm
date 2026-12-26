package zstd

import (
	"unsafe"

	"plan9asm/internal/golden"
	"plan9asm/corpus/sequencedecs_decode_56/huatuo_zstd/arm64/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: sequenceDecs_decode_56}}

func init() {
	portOther = func(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) int {
		return upstream.Decode56(unsafe.Pointer(s), unsafe.Pointer(br), unsafe.Pointer(ctx))
	}
}
