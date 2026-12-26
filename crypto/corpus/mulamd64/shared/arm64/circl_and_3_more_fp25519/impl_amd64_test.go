//go:build plan9_record

package fp25519

import "plan9asm/crypto/internal/golden"

// The original declares these two in its test file.
type Elt [32]byte

var hasBmi2Adx bool

var impls = []golden.Impl[portFn]{
	{Name: "legacy", Enable: func() { hasBmi2Adx = false }, Fn: mulAmd64},
	{Name: "adx", Need: "bmi2 adx", Enable: func() { hasBmi2Adx = true }, Fn: mulAmd64},
}
