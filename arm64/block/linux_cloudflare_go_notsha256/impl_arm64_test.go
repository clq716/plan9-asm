package notsha256

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha2", Fn: block},
}
