//go:build plan9_record

package roaring

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2 popcnt", Fn: _popcntAndSliceAVX2},
	{Name: "avx512", Need: "avx2 avx512f avx512_vpopcntdq popcnt", Fn: popcntAndSliceAVX512},
}
