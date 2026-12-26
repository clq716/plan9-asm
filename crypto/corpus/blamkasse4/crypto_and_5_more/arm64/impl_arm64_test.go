package argon2

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "sha3", Fn: blamkaNEON},
}
