//go:build plan9_record

package vecmath

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx+fma", Need: "avx fma", Fn: squaredDistance64AVX2},
}
