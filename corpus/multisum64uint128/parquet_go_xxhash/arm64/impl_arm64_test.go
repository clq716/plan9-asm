package xxhash

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar+sve", Need: "asimd sve", Fn: MultiSum64Uint128},
}
