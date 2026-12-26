package xxhash

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: MultiSum64Uint8},
}
