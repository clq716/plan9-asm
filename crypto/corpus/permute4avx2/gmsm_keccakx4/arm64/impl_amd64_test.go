//go:build plan9_record

package keccakx4

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: permute4AVX2},
}
