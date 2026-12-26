//go:build plan9_record

package xor

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse2", Fn: xorBytesSSE2},
}
