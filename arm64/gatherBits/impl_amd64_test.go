package sparse

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: gatherBitsAVX2},
	{Name: "default", Fn: gatherBitsDefault},
}
