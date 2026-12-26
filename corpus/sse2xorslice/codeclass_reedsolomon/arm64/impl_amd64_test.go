//go:build plan9_record

package reedsolomon

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse2", Fn: sSE2XorSlice},
}
