package vecmath

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx+fma", Need: "avx fma", Fn: squaredDistance64AVX2},
}
