//go:build plan9_record

package mlkem

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type fieldElement uint16

type nttElement [256]fieldElement

// gammaMulTable is read by the assembly: 2^16 mod q and the factors times 2^16.
var gammaMulTable = func() (t [256]fieldElement) {
	for i, g := range refGammas {
		t[2*i], t[2*i+1] = 1<<16%refQ, fieldElement(g<<16%refQ)
	}
	return t
}()

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: internalNTTMulAccKeyGenAVX2},
}
