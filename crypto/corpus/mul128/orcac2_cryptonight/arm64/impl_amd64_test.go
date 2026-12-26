//go:build plan9_record

package cryptonight

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: mul128},
}
