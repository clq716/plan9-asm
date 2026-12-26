//go:build plan9_record

package highwayhash

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse4", Need: "ssse3 sse4_1", Fn: finalizeSSE4},
}
