//go:build plan9_record

package ws

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: cipherBlocksAVX2},
	{Name: "sse2", Fn: cipherBlocksSSE2},
}

var portOther portFn
