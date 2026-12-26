//go:build plan9_record

package mldsa

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: useHintPolyGamma88AVX2},
}

var portOther portFn
