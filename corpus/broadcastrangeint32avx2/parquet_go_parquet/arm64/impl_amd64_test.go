//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

// The original assembly takes this table from its package.
var range0n8 = [9]int32{0, 1, 2, 3, 4, 5, 6, 7, 8}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: broadcastRangeInt32AVX2},
}
