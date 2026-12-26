//go:build plan9_record

package aeshash

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "aesni", Need: "aes sse4_1 ssse3", Fn: Hash128},
}
