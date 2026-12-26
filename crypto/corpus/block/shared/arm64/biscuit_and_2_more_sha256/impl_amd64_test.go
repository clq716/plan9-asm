//go:build plan9_record

package sha256

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { useAVX2 = false }, Fn: block},
	{Name: "avx2", Need: "avx avx2 bmi2", Enable: func() { useAVX2 = true }, Fn: block},
}
