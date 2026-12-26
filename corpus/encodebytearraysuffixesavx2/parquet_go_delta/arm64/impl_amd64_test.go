//go:build plan9_record

package delta

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: encodeByteArraySuffixesAVX2},
}
