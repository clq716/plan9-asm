package guard

import "plan9asm/arm64/internal/golden"

// step is the granularity of k.
var impls = []golden.Impl[portImpl]{
	{Name: "avx2", Need: "avx2", Fn: portImpl{dot4avx2, 32}},
	{Name: "sse2", Fn: portImpl{dot4sse, 16}},
}
