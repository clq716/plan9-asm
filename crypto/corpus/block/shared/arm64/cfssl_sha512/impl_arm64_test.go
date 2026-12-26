package sha512

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha512", Fn: block},
}
