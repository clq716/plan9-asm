//go:build plan9_record

package keccakf1600

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: f1600x4AVX2},
}
