//go:build plan9_record

package mlkem

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: ringDecodeAndDecompress4AVX2},
}
