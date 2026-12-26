package notsha256

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha2", Fn: block},
}
