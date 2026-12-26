//go:build plan9_record

package calc

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: __euclideanDistance32_AVX},
	{Name: "avx+fma", Need: "avx fma", Fn: __euclideanDistance32_AVX_FMA},
	{Name: "avx512", Need: "avx512f avx512dq", Fn: __euclideanDistance32_AVX512},
	{Name: "avx512+fma", Need: "avx512f avx512dq", Fn: __euclideanDistance32_AVX512_FMA},
}
