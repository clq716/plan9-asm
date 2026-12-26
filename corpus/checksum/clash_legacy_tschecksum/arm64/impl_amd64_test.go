//go:build plan9_record

package tschecksum

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: checksumAMD64},
	{Name: "avx2+bmi2", Need: "avx2 bmi2", Fn: checksumAVX2},
	{Name: "sse2", Fn: checksumSSE2},
}
