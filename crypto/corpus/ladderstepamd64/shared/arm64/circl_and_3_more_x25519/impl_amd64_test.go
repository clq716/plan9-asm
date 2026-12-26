//go:build plan9_record

package x25519

import "plan9asm/crypto/internal/golden"

// Declared in the original's test file.
type Elt [32]byte

var impls = []golden.Impl[portFn]{
	{Name: "legacy", Enable: func() { hasBmi2Adx = false }, Fn: ladderStepAmd64},
	{Name: "adx", Need: "bmi2 adx", Enable: func() { hasBmi2Adx = true }, Fn: ladderStepAmd64},
}
