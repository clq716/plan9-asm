//go:build plan9_record

package blake2b

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse4", Need: "ssse3 sse4_1", Fn: hashBlocksSSE4},
}
