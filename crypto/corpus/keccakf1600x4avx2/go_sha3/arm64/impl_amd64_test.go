//go:build plan9_record

package sha3

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: keccakF1600x4AVX2},
}
