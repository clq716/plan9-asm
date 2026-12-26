package aes

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "aes", Fn: aesEncBlock},
}
