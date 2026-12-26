package sha512

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha512", Fn: block},
}
