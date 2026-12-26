//go:build plan9_record

package compression

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: fwht64AVX},
}

var portOther portFn
