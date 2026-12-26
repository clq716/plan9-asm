//go:build plan9_record

package calc

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: __inverseFastFourierTransform_AVX},
	{Name: "avx512", Need: "avx512f avx512dq", Fn: __inverseFastFourierTransform_AVX512},
	{Name: "avx+fma", Need: "avx fma", Fn: __inverseFastFourierTransform_AVX_FMA},
}
