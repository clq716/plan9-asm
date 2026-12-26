//go:build plan9_record

package sha256

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { useSHA, useAVX2 = false, false }, Fn: block},
	{Name: "avx2", Need: "avx avx2 bmi2", Enable: func() { useSHA, useAVX2 = false, true }, Fn: block},
	{Name: "shani", Need: "sha_ni ssse3 sse4_1", Enable: func() { useSHA = true }, Fn: block},
}
