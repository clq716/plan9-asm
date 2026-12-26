//go:build plan9_record

package highwayhash

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: initializeAVX2},
	{Name: "sse4", Need: "sse4_1", Fn: initializeSSE4},
}
