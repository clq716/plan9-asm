//go:build plan9_record

package hardware

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: hChaChaAVX2},
	{Name: "ssse3", Need: "ssse3", Fn: hChaChaSSSE3},
}
