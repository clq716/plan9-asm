package sha1

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha1", Fn: block},
}
