package runtime

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Need: "atomics", Fn: And64},
}
