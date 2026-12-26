package aeshash

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "aesni", Need: "aes sse4_1 ssse3", Fn: Hash128},
}
