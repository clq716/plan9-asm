//go:build plan9_record

package roaring

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx512vbmi2", Need: "avx2 bmi1 bmi2 avx512f avx512bw avx512vl avx512dq avx512_vbmi2 popcnt", Fn: fillLeastSignificant16bitsVectorUnchecked}}
