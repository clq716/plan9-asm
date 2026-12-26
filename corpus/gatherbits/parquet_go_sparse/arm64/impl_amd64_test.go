//go:build plan9_record

package sparse

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: gatherBitsAVX2},
	{Name: "default", Fn: gatherBitsDefault},
}
