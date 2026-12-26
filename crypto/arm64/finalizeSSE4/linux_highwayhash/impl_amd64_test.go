package highwayhash

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse4", Need: "ssse3 sse4_1", Fn: finalizeSSE4},
}
