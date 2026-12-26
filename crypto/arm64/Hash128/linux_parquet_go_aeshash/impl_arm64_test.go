package aeshash

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "aes", Fn: Hash128},
}
