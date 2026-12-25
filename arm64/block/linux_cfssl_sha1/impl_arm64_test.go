package sha1

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "crypto", Need: "sha1", Fn: block},
}
