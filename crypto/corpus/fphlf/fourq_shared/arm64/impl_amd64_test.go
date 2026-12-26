//go:build plan9_record

package fourq

import "plan9asm/crypto/internal/golden"

// The original declares this in its test file.
type Fp [16]byte

var impls = []golden.Impl[portFn]{{Name: "amd64", Fn: fpHlf}}
